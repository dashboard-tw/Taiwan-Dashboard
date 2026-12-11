// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Job struct {
	Name       string
	Schedule   Schedule
	RunAtStart bool
	// StartLater 的工作在背景補跑啟動時那一次，不擋其他工作
	StartLater bool
	Run        func(ctx context.Context) error
	LastRun    func(ctx context.Context) (time.Time, error)
}

func PipelineJob(r *Runner, p Pipeline, s Schedule) Job {
	return Job{
		Name:       p.Dataset().ID,
		Schedule:   s,
		RunAtStart: true,
		StartLater: startLater(p),
		Run: func(ctx context.Context) error {
			if held, err := Processing(ctx, r.DB, p.Dataset().ID); err != nil || held {
				return err
			}
			if _, err := r.Run(ctx, p); err != nil && !errors.Is(err, ErrAlreadyRunning) {
				return ErrRunFailed
			}
			return nil
		},
		LastRun: func(ctx context.Context) (time.Time, error) {
			var t sql.NullTime
			err := r.DB.QueryRowContext(ctx, `
				SELECT max(started_at) FROM app.pipeline_run
				 WHERE dataset_id = $1 AND status IN ('success', 'partial')`, p.Dataset().ID).Scan(&t)
			return t.Time, err
		},
	}
}

// 會跑很久的資料集也在背景補跑，不擋住其他資料集
func startLater(p Pipeline) bool {
	if l, ok := p.(interface{ StartLater() bool }); ok && l.StartLater() {
		return true
	}
	t, ok := p.(interface{ RunTimeout() time.Duration })
	return ok && t.RunTimeout() > 10*time.Minute
}

// Processing 表示資料集暫停抓取，前端顯示「資料來源處理中」
func Processing(ctx context.Context, db *sql.DB, id string) (bool, error) {
	var held bool
	err := db.QueryRowContext(ctx, `SELECT status = 'processing' FROM app.dataset WHERE id = $1`, id).Scan(&held)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return held, err
}

// SetProcessing 設定資料集是否暫停抓取。恢復時狀態改回 ok，下次排程會依結果更新
func SetProcessing(ctx context.Context, db *sql.DB, ids []string, on bool) (int64, error) {
	q := `UPDATE app.dataset SET status = 'processing', updated_at = now() WHERE id = ANY($1) AND status <> 'processing'`
	if !on {
		q = `UPDATE app.dataset SET status = 'ok', updated_at = now() WHERE id = ANY($1) AND status = 'processing'`
	}
	var n int64
	err := db.QueryRowContext(ctx, `WITH u AS (`+q+` RETURNING id)
		SELECT count(*) FROM u, LATERAL (SELECT pg_notify($2, u.id)) n`, pgtype.FlatArray[string](ids), DatasetChannel).Scan(&n)
	return n, err
}

// ErrRunFailed 表示管線這次失敗，錯誤已經記在 pipeline_run
var ErrRunFailed = errors.New("pipeline run failed")

// 連續失敗幾次後開始拉長間隔，最長等到 backoffCap 或原本的間隔
const (
	backoffAfter = 3
	backoffCap   = time.Hour
)

func backoff(every time.Duration, streak int) time.Duration {
	if streak < backoffAfter {
		return 0
	}
	limit := max(backoffCap, every)
	d := every
	for i := backoffAfter - 1; i < streak && d < limit; i++ {
		d *= 2
	}
	return min(d, limit)
}

var retryDelays = []time.Duration{time.Hour, 3 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour}

// 超過一天一次的工作失敗後，不等下一個排程，依 retryDelays 重試
func retryDelay(streak int) time.Duration {
	return retryDelays[min(streak, len(retryDelays))-1]
}

// nextRun 是下一次要跑的排程時間。連續失敗時跳過太近的時段
func nextRun(s Schedule, now, lastAttempt time.Time, streak int) time.Time {
	next := s.Next(now)
	if s.Every > 24*time.Hour {
		if streak > 0 {
			if retry := lastAttempt.Add(retryDelay(streak)); retry.Before(next) {
				return retry
			}
		}
		return next
	}
	if d := backoff(s.Every, streak); d > 0 {
		for next.Before(lastAttempt.Add(d)) {
			next = s.Next(next)
		}
	}
	return next
}

type Worker struct {
	Jobs   []Job
	Now    func() time.Time
	Logger *slog.Logger
}

// Start 讓每個工作立刻照排程跑。啟動時要補的工作在背景依序補，不擋住排程
func (w *Worker) Start(ctx context.Context) {
	var wg sync.WaitGroup
	results := make(map[string]chan bool, len(w.Jobs))
	var queue []Job
	for _, j := range w.Jobs {
		ch := make(chan bool, 1)
		results[j.Name] = ch
		if j.RunAtStart && !j.StartLater {
			queue = append(queue, j)
		}
		wg.Add(1)
		go func(j Job) {
			defer wg.Done()
			if j.RunAtStart && j.StartLater && !w.ranSinceLastSlot(ctx, j) {
				ch <- w.runOnce(ctx, j)
			}
			w.loop(ctx, j, ch)
		}(j)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, j := range queue {
			if ctx.Err() != nil {
				return
			}
			if w.ranSinceLastSlot(ctx, j) {
				continue
			}
			failed := w.runOnce(ctx, j)
			select {
			case results[j.Name] <- failed:
			default:
			}
		}
		w.Logger.Info("startup catch-up finished", "jobs", len(queue))
	}()
	wg.Wait()
}

// loop 照排程跑工作。started 收到啟動補跑的結果，失敗時跟排程失敗一樣提早重試
func (w *Worker) loop(ctx context.Context, j Job, started <-chan bool) {
	streak := 0
	last := w.Now()
	for {
		next := nextRun(j.Schedule, w.Now(), last, streak)
		if streak == backoffAfter {
			w.Logger.Warn("job keeps failing, retrying less often", "job", j.Name, "next", next)
		}
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case failed := <-started:
			timer.Stop()
			if failed {
				streak++
			} else {
				streak = 0
			}
			last = w.Now()
		case <-timer.C:
			if w.runOnce(ctx, j) {
				streak++
			} else {
				streak = 0
			}
			last = w.Now()
		}
	}
}

// 上一個排程時間之後已經成功跑過，重啟時就不必再抓一次
func (w *Worker) ranSinceLastSlot(ctx context.Context, j Job) bool {
	if j.LastRun == nil {
		return false
	}
	last, err := j.LastRun(ctx)
	if err != nil || last.IsZero() {
		return false
	}
	now := w.Now()
	prev := j.Schedule.Next(now).Add(-j.Schedule.Every)
	return !last.Before(prev) || now.Sub(last) < j.Schedule.Every
}

// runOnce 回傳這次是否失敗
func (w *Worker) runOnce(ctx context.Context, j Job) (failed bool) {
	defer func() {
		if p := recover(); p != nil {
			w.Logger.Error("job panicked", "job", j.Name, "panic", p)
			failed = true
		}
	}()
	err := j.Run(ctx)
	if err == nil || errors.Is(err, ErrAlreadyRunning) || ctx.Err() != nil {
		return false
	}
	if !errors.Is(err, ErrRunFailed) {
		w.Logger.Error("job failed", "job", j.Name, "error", err)
	}
	return true
}
