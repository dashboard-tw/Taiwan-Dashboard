// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// ErrNoWorker 表示 worker 沒有在時限內接手請求
var ErrNoWorker = errors.New("worker 沒有回應，請確認 worker 正在執行")

var requestCodes = map[string]error{
	"already_running": ErrAlreadyRunning,
	"processing":      ErrProcessing,
	"too_soon":        ErrTooSoon,
	"not_configured":  ErrNotConfigured,
}

// RequestRun 請 worker 抓一次資料，等到完成才回傳
func RequestRun(ctx context.Context, db *sql.DB, id string, poll, pickup, limit time.Duration) (Result, error) {
	var reqID int64
	if err := db.QueryRowContext(ctx, `INSERT INTO app.run_request (dataset_id) VALUES ($1) RETURNING id`, id).Scan(&reqID); err != nil {
		return Result{}, err
	}
	start := time.Now()
	t := time.NewTicker(poll)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return Result{}, ctx.Err()
		case <-t.C:
		}
		var status, code, errText string
		var warnings []byte
		var observed sql.NullTime
		var res Result
		err := db.QueryRowContext(ctx, `
			SELECT status, code, error, rows_fetched, rows_inserted, warnings, last_observed_at
			  FROM app.run_request WHERE id = $1`, reqID).
			Scan(&status, &code, &errText, &res.RowsFetched, &res.RowsInserted, &warnings, &observed)
		if err != nil {
			return Result{}, err
		}
		switch status {
		case "pending":
			if time.Since(start) > pickup {
				if _, err := db.ExecContext(ctx, `
					UPDATE app.run_request SET status = 'failed', error = $2, finished_at = now()
					 WHERE id = $1 AND status = 'pending'`, reqID, ErrNoWorker.Error()); err != nil {
					return Result{}, err
				}
				return Result{}, ErrNoWorker
			}
			continue
		case "running":
			if time.Since(start) > limit {
				return Result{}, context.DeadlineExceeded
			}
			continue
		}
		_ = json.Unmarshal(warnings, &res.Warnings)
		if observed.Valid {
			res.LastObservedAt = observed.Time
		}
		if status == "done" {
			return res, nil
		}
		if e, ok := requestCodes[code]; ok {
			return res, e
		}
		return res, errors.New(errText)
	}
}

// ServeRequests 讓 worker 執行網站送來的抓取請求
func ServeRequests(ctx context.Context, r *Runner, pipelines map[string]Pipeline, poll time.Duration, parallel int) {
	if _, err := r.DB.ExecContext(ctx, `
		UPDATE app.run_request SET status = 'failed', error = '程式重新啟動時中斷', finished_at = now()
		 WHERE status = 'running'`); err != nil {
		slog.Error("release run requests", "error", err)
	}
	purge := func() {
		if _, err := r.DB.ExecContext(ctx, `DELETE FROM app.run_request WHERE requested_at < now() - interval '7 days'`); err != nil && ctx.Err() == nil {
			slog.Error("purge run requests", "error", err)
		}
	}
	purge()
	lastPurge := time.Now()
	sem := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	defer wg.Wait()
	t := time.NewTicker(poll)
	defer t.Stop()
	for {
		for {
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			var id int64
			var dataset string
			err := r.DB.QueryRowContext(ctx, `
				UPDATE app.run_request SET status = 'running', started_at = now()
				 WHERE id = (SELECT id FROM app.run_request WHERE status = 'pending'
				              ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 1)
				RETURNING id, dataset_id`).Scan(&id, &dataset)
			if err != nil {
				<-sem
				if !errors.Is(err, sql.ErrNoRows) && ctx.Err() == nil {
					slog.Error("claim run request", "error", err)
				}
				break
			}
			wg.Add(1)
			go func() {
				defer func() { <-sem; wg.Done() }()
				finishRequest(context.WithoutCancel(ctx), r, pipelines, id, dataset)
			}()
		}
		if time.Since(lastPurge) > time.Hour {
			purge()
			lastPurge = time.Now()
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func finishRequest(ctx context.Context, r *Runner, pipelines map[string]Pipeline, id int64, dataset string) {
	var res Result
	var err error
	if p, ok := pipelines[dataset]; ok {
		res, err = r.Run(ctx, p)
	} else {
		err = errors.New("找不到這個資料集")
	}
	status, code, errText := "done", "", ""
	if err != nil {
		status, errText = "failed", Truncate(err.Error(), 1000)
		for c, e := range requestCodes {
			if errors.Is(err, e) {
				code = c
			}
		}
	}
	warnings := res.Warnings
	if warnings == nil {
		warnings = []string{}
	}
	w, _ := json.Marshal(warnings)
	var observed *time.Time
	if !res.LastObservedAt.IsZero() {
		observed = &res.LastObservedAt
	}
	if _, err := r.DB.ExecContext(ctx, `
		UPDATE app.run_request
		   SET status = $2, code = $3, error = $4, rows_fetched = $5, rows_inserted = $6,
		       warnings = $7::jsonb, last_observed_at = $8, finished_at = now()
		 WHERE id = $1`, id, status, code, errText, res.RowsFetched, res.RowsInserted, string(w), observed); err != nil {
		slog.Error("finish run request", "error", err)
	}
}
