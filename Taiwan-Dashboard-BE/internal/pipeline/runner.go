// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

const DatasetChannel = "dataset_updated"

var ErrAlreadyRunning = errors.New("pipeline already running")

var ErrProcessing = errors.New("資料來源處理中，暫停抓取")

// ErrTooSoon 表示這個來源剛抓過，還不能再抓
var ErrTooSoon = errors.New("這個來源剛抓過，暫時不能再抓")

// Gap 是同一個資料集兩次抓取之間至少要隔多久
type Gap struct {
	AfterSuccess time.Duration
	AfterAttempt time.Duration
}

// Spaced 是來源要求降低頻率的 pipeline。排程、重試、手動抓取都受限制
type Spaced interface {
	MinGap() Gap
}

// NHIGap 是健保署資料的間隔。健保署會封鎖抓取太頻繁的 IP
var NHIGap = Gap{AfterSuccess: 6 * 24 * time.Hour, AfterAttempt: 6 * time.Hour}

type Runner struct {
	DB       *sql.DB
	Fetch    *Fetcher
	Now      func() time.Time
	Logger   *slog.Logger
	Timeout  time.Duration // per run
	OnFinish func(ctx context.Context, d Dataset, runErr error)
	// IgnoreGap 只給命令列手動抓單一資料集用
	IgnoreGap bool
}

func (r *Runner) RegisterDatasets(ctx context.Context, pipelines []Pipeline) error {
	for _, p := range pipelines {
		d := p.Dataset()
		_, err := r.DB.ExecContext(ctx, `
			INSERT INTO app.dataset (id, name, source_agency, source_url, license, update_freq, stale_after)
			VALUES ($1, $2, $3, $4, $5, $6::interval, $7::interval)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				source_agency = EXCLUDED.source_agency,
				source_url = EXCLUDED.source_url,
				license = EXCLUDED.license,
				update_freq = EXCLUDED.update_freq,
				stale_after = EXCLUDED.stale_after,
				updated_at = now()`,
			d.ID, d.Name, d.SourceAgency, d.SourceURL, cmp.Or(d.License, License),
			intervalString(d.UpdateFreq), intervalString(d.StaleAfter))
		if err != nil {
			return fmt.Errorf("register dataset %s: %w", d.ID, err)
		}
	}
	return nil
}

// Gated 是需要和其他 pipeline 輪流跑的 pipeline
type Gated interface {
	Gate(ctx context.Context) (release func(), err error)
}

func (r *Runner) Run(ctx context.Context, p Pipeline) (Result, error) {
	d := p.Dataset()
	log := r.Logger.With("dataset", d.ID)

	if held, err := Processing(ctx, r.DB, d.ID); err != nil {
		return Result{}, err
	} else if held {
		return Result{}, ErrProcessing
	}

	// 要排隊的 pipeline 先排隊，輪到了才拿資料庫連線
	if g, ok := p.(Gated); ok {
		release, err := g.Gate(ctx)
		if err != nil {
			return Result{}, err
		}
		defer release()
	}

	conn, err := r.DB.Conn(ctx)
	if err != nil {
		return Result{}, err
	}
	defer conn.Close()

	var locked bool
	if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(hashtext($1))`, "pipeline:"+d.ID).Scan(&locked); err != nil {
		return Result{}, fmt.Errorf("acquire lock: %w", err)
	}
	if !locked {
		log.Warn("略過，其他程序正在抓")
		return Result{}, ErrAlreadyRunning
	}
	defer func() {
		_, _ = conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock(hashtext($1))`, "pipeline:"+d.ID)
	}()

	if sp, ok := p.(Spaced); ok && !r.IgnoreGap {
		if err := r.checkGap(ctx, d.ID, sp.MinGap()); err != nil {
			if errors.Is(err, ErrTooSoon) {
				log.Warn("略過，剛抓過")
			}
			return Result{}, err
		}
	}

	var runID int64
	if err := r.DB.QueryRowContext(ctx,
		`INSERT INTO app.pipeline_run (dataset_id) VALUES ($1) RETURNING id`, d.ID).Scan(&runID); err != nil {
		return Result{}, fmt.Errorf("record run start: %w", err)
	}

	timeout := r.Timeout
	if t, ok := p.(interface{ RunTimeout() time.Duration }); ok && t.RunTimeout() > timeout {
		timeout = t.RunTimeout() // 受來源限速、需要較久的 pipeline
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	started := r.Now()
	res, runErr := p.Run(runCtx, Env{DB: r.DB, Fetch: r.Fetch, Now: r.Now, Logger: log})
	elapsed := r.Now().Sub(started).Round(time.Millisecond)

	saveCtx, saveCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer saveCancel()
	if err := r.finish(saveCtx, d, runID, res, runErr); err != nil {
		return res, errors.Join(runErr, fmt.Errorf("record run result: %w", err))
	}
	if r.OnFinish != nil {
		r.OnFinish(saveCtx, d, runErr)
	}

	if runErr != nil {
		log.Error("失敗     "+Elapsed(elapsed), "error", runErr)
		return res, runErr
	}
	log.Info(Summary(res, elapsed, r.Now()))
	return res, nil
}

func (r *Runner) checkGap(ctx context.Context, id string, g Gap) error {
	var success, attempt sql.NullTime
	err := r.DB.QueryRowContext(ctx, `
		SELECT max(started_at) FILTER (WHERE status IN ('success', 'partial')), max(started_at)
		  FROM app.pipeline_run WHERE dataset_id = $1`, id).Scan(&success, &attempt)
	if err != nil {
		return fmt.Errorf("check last run: %w", err)
	}
	now := r.Now()
	if success.Valid && now.Sub(success.Time) < g.AfterSuccess {
		return ErrTooSoon
	}
	if attempt.Valid && now.Sub(attempt.Time) < g.AfterAttempt {
		return ErrTooSoon
	}
	return nil
}

func (r *Runner) finish(ctx context.Context, d Dataset, runID int64, res Result, runErr error) error {
	warnings := res.Warnings
	if warnings == nil {
		warnings = []string{}
	}
	warningsJSON, err := json.Marshal(warnings)
	if err != nil {
		return err
	}

	status := "success"
	var errText *string
	switch {
	case runErr != nil:
		status = "failed"
		s := Truncate(runErr.Error(), 1000)
		errText = &s
	case len(warnings) > 0:
		status = "partial"
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		UPDATE app.pipeline_run
		   SET finished_at = now(), status = $2, rows_fetched = $3, rows_inserted = $4,
		       warnings = $5::jsonb, error = $6
		 WHERE id = $1`,
		runID, status, res.RowsFetched, res.RowsInserted, string(warningsJSON), errText); err != nil {
		return err
	}

	if runErr != nil {
		_, err = tx.ExecContext(ctx, `
			UPDATE app.dataset SET status = 'error', last_error = $2, updated_at = now() WHERE id = $1`,
			d.ID, *errText)
	} else {
		var observed *time.Time
		if !res.LastObservedAt.IsZero() {
			observed = &res.LastObservedAt
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE app.dataset
			   SET last_ingested_at = now(),
			       last_observed_at = GREATEST(last_observed_at, $2),
			       last_error = NULL,
			       status = CASE
			           WHEN GREATEST(last_observed_at, $2) IS NULL THEN 'pending'
			           WHEN GREATEST(last_observed_at, $2) < now() - stale_after THEN 'stale'
			           ELSE 'ok' END,
			       updated_at = now()
			 WHERE id = $1`,
			d.ID, observed)
		if err == nil && res.RowsInserted > 0 {
			_, err = tx.ExecContext(ctx, `SELECT pg_notify($1, $2)`, DatasetChannel, d.ID)
		}
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func MarkStale(ctx context.Context, db *sql.DB) (int64, error) {
	res, err := db.ExecContext(ctx, `
		UPDATE app.dataset
		   SET status = 'stale', updated_at = now()
		 WHERE status = 'ok' AND last_observed_at < now() - stale_after`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// SyncSatelliteObserved 把 SpaceFlyover 的抓取時間寫進衛星資料集
func SyncSatelliteObserved(ctx context.Context, db *sql.DB) error {
	var ok bool
	if err := db.QueryRowContext(ctx, `SELECT to_regclass('data.fetch_state') IS NOT NULL`).Scan(&ok); err != nil || !ok {
		return err
	}
	_, err := db.ExecContext(ctx, `
		WITH u AS (
			UPDATE app.dataset d
			   SET last_observed_at = f.last_success, last_ingested_at = f.last_success, last_error = NULL,
			       status = 'ok', updated_at = now()
			  FROM data.fetch_state f
			 WHERE f.job = d.id
			   AND d.id IN ('satellite_gp', 'satellite_cat')
			   AND f.last_success IS NOT NULL
			   AND (d.last_observed_at IS DISTINCT FROM f.last_success OR d.last_ingested_at IS DISTINCT FROM f.last_success
			        OR d.status <> 'ok' OR d.last_error IS NOT NULL)
			RETURNING d.id)
		SELECT pg_notify($1, id) FROM u`, DatasetChannel)
	return err
}

const OrphanAfter = 10 * time.Minute

func ReleaseOrphanRuns(ctx context.Context, db *sql.DB) (int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, dataset_id FROM app.pipeline_run
		 WHERE status = 'running' AND started_at < now() - $1::interval`, intervalString(OrphanAfter))
	if err != nil {
		return 0, err
	}
	type run struct {
		id      int64
		dataset string
	}
	var runs []run
	for rows.Next() {
		var r run
		if err := rows.Scan(&r.id, &r.dataset); err != nil {
			rows.Close()
			return 0, err
		}
		runs = append(runs, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(runs) == 0 {
		return 0, err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	released := 0
	for _, r := range runs {
		var locked bool
		if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(hashtext($1))`, "pipeline:"+r.dataset).Scan(&locked); err != nil {
			return released, err
		}
		if !locked {
			continue
		}
		_, err := conn.ExecContext(ctx, `
			UPDATE app.pipeline_run SET status = 'failed', finished_at = now(), error = '程式重新啟動時中斷'
			 WHERE id = $1 AND status = 'running'`, r.id)
		_, _ = conn.ExecContext(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtext($1))`, "pipeline:"+r.dataset)
		if err != nil {
			return released, err
		}
		released++
	}
	return released, nil
}

func intervalString(d time.Duration) string {
	return fmt.Sprintf("%d seconds", int64(d/time.Second))
}
