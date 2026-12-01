// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline_test

import (
	"context"
	"testing"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/testdb"
)

func TestProcessing(t *testing.T) {
	database := testdb.New(t)
	testdb.RegisterDatasets(t, database)
	ctx := context.Background()
	if held, err := pipeline.Processing(ctx, database, "aqi_obs"); err != nil || held {
		t.Fatalf("before = %v, %v", held, err)
	}
	n, err := pipeline.SetProcessing(ctx, database, []string{"aqi_obs", "no_such"}, true)
	if err != nil || n != 1 {
		t.Fatalf("SetProcessing on = %d, %v", n, err)
	}
	if held, _ := pipeline.Processing(ctx, database, "aqi_obs"); !held {
		t.Error("aqi_obs is not processing")
	}
	if _, err := pipeline.MarkStale(ctx, database); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := database.QueryRow(`SELECT status FROM app.dataset WHERE id = 'aqi_obs'`).Scan(&status); err != nil || status != "processing" {
		t.Errorf("after MarkStale status = %q, %v", status, err)
	}
	if n, err := pipeline.SetProcessing(ctx, database, []string{"aqi_obs"}, false); err != nil || n != 1 {
		t.Fatalf("SetProcessing off = %d, %v", n, err)
	}
	if held, _ := pipeline.Processing(ctx, database, "aqi_obs"); held {
		t.Error("aqi_obs is still processing")
	}
	if held, err := pipeline.Processing(ctx, database, "no_such"); err != nil || held {
		t.Errorf("unknown dataset = %v, %v", held, err)
	}
}
