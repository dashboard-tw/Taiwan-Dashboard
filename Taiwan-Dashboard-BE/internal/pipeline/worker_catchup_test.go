// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func quietWorker(jobs ...Job) *Worker {
	return &Worker{Now: time.Now, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Jobs: jobs}
}

func runWorker(t *testing.T, w *Worker) context.CancelFunc {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		w.Start(ctx)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("worker did not stop")
		}
	})
	return cancel
}

func TestCatchUpDoesNotBlockSchedule(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	var ticks atomic.Int32
	runWorker(t, quietWorker(
		Job{Name: "stuck catch-up", Schedule: Schedule{Every: time.Hour}, RunAtStart: true,
			Run: func(ctx context.Context) error {
				select {
				case <-release:
				case <-ctx.Done():
				}
				return nil
			}},
		Job{Name: "every 100ms", Schedule: Schedule{Every: 100 * time.Millisecond},
			Run: func(context.Context) error {
				ticks.Add(1)
				return nil
			}},
	))
	time.Sleep(700 * time.Millisecond)
	if n := ticks.Load(); n < 3 {
		t.Fatalf("scheduled job ran %d times while catch-up was stuck", n)
	}
}

func TestCatchUpRunsOneAtATime(t *testing.T) {
	var running, peak atomic.Int32
	var mu sync.Mutex
	var order []string
	job := func(name string) Job {
		return Job{Name: name, Schedule: Schedule{Every: time.Hour}, RunAtStart: true,
			Run: func(context.Context) error {
				if n := running.Add(1); n > peak.Load() {
					peak.Store(n)
				}
				time.Sleep(30 * time.Millisecond)
				running.Add(-1)
				mu.Lock()
				order = append(order, name)
				mu.Unlock()
				return nil
			}}
	}
	runWorker(t, quietWorker(job("a"), job("b"), job("c"), job("d")))
	deadline := time.Now().Add(3 * time.Second)
	for {
		mu.Lock()
		n := len(order)
		mu.Unlock()
		if n == 4 || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(order) != 4 {
		t.Fatalf("catch-up ran %v", order)
	}
	if peak.Load() != 1 {
		t.Errorf("catch-up ran %d jobs at once", peak.Load())
	}
	if order[0] != "a" || order[3] != "d" {
		t.Errorf("catch-up order = %v", order)
	}
}

func TestCatchUpSkipsJobsAlreadyRun(t *testing.T) {
	var ran atomic.Int32
	runWorker(t, quietWorker(Job{Name: "fresh", Schedule: Schedule{Every: time.Hour}, RunAtStart: true,
		LastRun: func(context.Context) (time.Time, error) { return time.Now(), nil },
		Run: func(context.Context) error {
			ran.Add(1)
			return nil
		}}))
	time.Sleep(200 * time.Millisecond)
	if ran.Load() != 0 {
		t.Errorf("a job that already ran this slot was run again")
	}
}

func TestFailedCatchUpRetriesSoon(t *testing.T) {
	saved := retryDelays
	retryDelays = []time.Duration{50 * time.Millisecond}
	defer func() { retryDelays = saved }()

	var runs atomic.Int32
	runWorker(t, quietWorker(Job{Name: "monthly", Schedule: Schedule{Every: 30 * 24 * time.Hour}, RunAtStart: true,
		Run: func(context.Context) error {
			if runs.Add(1) == 1 {
				return errors.New("source down")
			}
			return nil
		}}))
	deadline := time.Now().Add(2 * time.Second)
	for runs.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runs.Load(); n != 2 {
		t.Fatalf("monthly job ran %d times after a failed catch-up, want a quick retry", n)
	}
}
