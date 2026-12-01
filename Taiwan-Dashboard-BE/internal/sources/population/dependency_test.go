// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package population

import (
	"context"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParseDependency(t *testing.T) {
	b, err := os.ReadFile("testdata/dependency.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, warnings, err := ParseDependency(b)
	if err != nil || len(warnings) != 0 || len(rows) != 46 {
		t.Fatalf("rows=%d warnings=%v err=%v", len(rows), warnings, err)
	}
	oct := time.Date(2026, 10, 1, 0, 0, 0, 0, pipeline.Taipei)
	found := false
	for _, r := range rows {
		if r.Month.Year() != 2026 || (r.Month.Month() != 9 && r.Month.Month() != 10) {
			t.Fatalf("yearly row kept: %+v", r)
		}
		if r.County == "區域別總計" && r.Month.Equal(oct) {
			found = r.Dependency == 47 && r.Child == 16.44 && r.Elderly == 30.56 && r.Aging == 185.87
		}
	}
	if !found {
		t.Error("no national row for 2026-10")
	}
	if _, _, err := ParseDependency([]byte("\"比率\",\"扶養比\"\n")); err == nil {
		t.Error("changed header must fail")
	}
}

func TestDependencyRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/micst/webMain.aspx": "testdata/dependency.csv"})
	ctx := context.Background()
	env := srv.Env(db, time.Date(2026, 12, 2, 10, 0, 0, 0, pipeline.Taipei))
	p := &DependencyPipeline{URL: srv.URL + "/micst/webMain.aspx?funid=c0110202"}
	res, err := p.Run(ctx, env)
	if err != nil || res.RowsInserted != 46 || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2026, 10, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if res, err := p.Run(ctx, env); err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.dependency_month WHERE area = 'TW'`); n != 2 {
		t.Errorf("national rows %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(DISTINCT area) FROM data.dependency_month WHERE month = '2026-10-01'`); n != 23 {
		t.Errorf("areas %d", n)
	}
}
