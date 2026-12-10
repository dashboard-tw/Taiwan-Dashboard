// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"
)

func TestStartLaterDoesNotBlockOtherJobs(t *testing.T) {
	release := make(chan struct{})
	slowStarted := make(chan struct{}, 1)
	fastRan := make(chan struct{}, 1)
	w := &Worker{
		Now:    time.Now,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Jobs: []Job{
			{Name: "slow", Schedule: Schedule{Every: time.Hour}, RunAtStart: true, StartLater: true,
				Run: func(ctx context.Context) error {
					slowStarted <- struct{}{}
					select {
					case <-release:
					case <-ctx.Done():
					}
					return nil
				}},
			{Name: "fast", Schedule: Schedule{Every: time.Hour}, RunAtStart: true,
				Run: func(context.Context) error {
					fastRan <- struct{}{}
					return nil
				}},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		w.Start(ctx)
		close(done)
	}()
	for _, ch := range []chan struct{}{fastRan, slowStarted} {
		select {
		case <-ch:
		case <-time.After(2 * time.Second):
			t.Fatal("job did not run at start")
		}
	}
	close(release)
	cancel()
	<-done
}

type longPipeline struct{ timeout time.Duration }

func (longPipeline) Dataset() Dataset                         { return Dataset{ID: "long"} }
func (longPipeline) Run(context.Context, Env) (Result, error) { return Result{}, nil }
func (p longPipeline) RunTimeout() time.Duration              { return p.timeout }

func TestLongPipelinesStartLater(t *testing.T) {
	if !startLater(longPipeline{2 * time.Hour}) {
		t.Fatal("跑兩小時的資料集應該在背景補跑")
	}
	if startLater(longPipeline{5 * time.Minute}) {
		t.Fatal("一般資料集不該在背景補跑")
	}
}
