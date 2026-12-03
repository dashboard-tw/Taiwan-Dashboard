// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

func TestRequestRunGoesThroughWorker(t *testing.T) {
	r := newRunner(t)
	ctx := context.Background()
	p := &fakePipeline{res: pipeline.Result{RowsFetched: 3, RowsInserted: 2, Warnings: []string{"少一筆"}}}
	if err := r.RegisterDatasets(ctx, []pipeline.Pipeline{p}); err != nil {
		t.Fatal(err)
	}
	ms := 20 * time.Millisecond

	if _, err := pipeline.RequestRun(ctx, r.DB, "fake", ms, 100*ms, time.Minute); !errors.Is(err, pipeline.ErrNoWorker) {
		t.Fatalf("without a worker: err = %v, want ErrNoWorker", err)
	}

	wctx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		pipeline.ServeRequests(wctx, r, map[string]pipeline.Pipeline{"fake": p}, ms, 2)
	}()
	defer func() { stop(); <-done }()

	res, err := pipeline.RequestRun(ctx, r.DB, "fake", ms, time.Minute, time.Minute)
	if err != nil || res.RowsInserted != 2 || len(res.Warnings) != 1 {
		t.Fatalf("run = %+v, %v", res, err)
	}
	if _, err := pipeline.SetProcessing(ctx, r.DB, []string{"fake"}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := pipeline.RequestRun(ctx, r.DB, "fake", ms, time.Minute, time.Minute); !errors.Is(err, pipeline.ErrProcessing) {
		t.Errorf("held dataset: err = %v, want ErrProcessing", err)
	}
	if _, err := pipeline.RequestRun(ctx, r.DB, "nope", ms, time.Minute, time.Minute); err == nil {
		t.Error("unknown dataset ran")
	}
}
