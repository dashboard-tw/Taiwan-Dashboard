// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package energy

import (
	"context"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseCrude(t *testing.T) {
	list, warnings, err := ParseCrude(read(t, "testdata/crude.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v", warnings)
	}
	if len(list) != 60 {
		t.Fatalf("%d prices, want 60", len(list))
	}
	if c := list[0]; c.Benchmark != "wti" || c.USD != 82.77 || !c.Day.Equal(time.Date(2026, 11, 30, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("first %+v", c)
	}
	last := list[len(list)-3]
	if last.Benchmark != "wti" || last.USD != -37.03 {
		t.Errorf("negative WTI %+v", last)
	}
	for _, c := range list {
		if c.Day.Equal(time.Date(2026, 11, 26, 0, 0, 0, 0, pipeline.Taipei)) && c.Benchmark == "wti" {
			t.Errorf("N/A should be skipped: %+v", c)
		}
	}
}

func TestParseCrudeBadHeader(t *testing.T) {
	if _, _, err := ParseCrude([]byte("日期,西德州\n20261130,1\n")); err == nil {
		t.Error("want an error for missing columns")
	}
}

func TestParseConsumption(t *testing.T) {
	list, warnings, err := ParseConsumption(read(t, "testdata/consumption.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v", warnings)
	}
	if len(list) != 6*14 {
		t.Fatalf("%d rows, want 84", len(list))
	}
	if c := list[1]; c.Breakdown != "sector" || c.Item != "industry" || c.KToe < 2045.9 || c.KToe > 2046 ||
		!c.Month.Equal(time.Date(2007, 1, 1, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("second %+v", c)
	}
}

func TestCrudeRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/crude.csv": "testdata/crude.csv"})
	env := srv.Env(db, time.Date(2026, 12, 2, 9, 52, 0, 0, pipeline.Taipei))
	p := &CrudePipeline{URL: srv.URL + "/crude.csv"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 60 || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2026, 11, 30, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.crude_oil_price WHERE day = '2026-11-26'`); n != 2 {
		t.Errorf("2026-11-26 rows = %d", n)
	}
	if res, err := p.Run(context.Background(), env); err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}
}

func TestConsumptionRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/c.csv": "testdata/consumption.csv"})
	env := srv.Env(db, time.Date(2026, 12, 7, 9, 28, 0, 0, pipeline.Taipei))
	p := &ConsumptionPipeline{URL: srv.URL + "/c.csv"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 84 || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT round(sum(ktoe)) FROM data.energy_consumption_month WHERE month = '2026-09-01' AND breakdown = 'sector'`); n != 5910 {
		t.Errorf("2026-09 sector total = %d", n)
	}
}
