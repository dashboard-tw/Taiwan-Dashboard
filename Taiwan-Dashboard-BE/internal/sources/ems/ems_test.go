// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package ems

import (
	"context"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/ems.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	// 2 個月 × 5 個區域 × 25 欄
	if len(rows) != 250 {
		t.Fatalf("rows = %d", len(rows))
	}
	sep := time.Date(2026, 9, 1, 0, 0, 0, 0, pipeline.Taipei)
	got := map[string]int{}
	for _, r := range rows {
		if r.Region == "區域別總計" {
			t.Fatalf("unexpected row %+v", r)
		}
		if r.Region == "新北市" && r.Month.Equal(sep) {
			got[r.Kind+"/"+r.Item] = r.Value
		}
	}
	if got["service/救護出勤次數"] <= 0 || got["service/創傷類急救人數"] <= 0 {
		t.Errorf("service %v", got)
	}
	if got["nontrauma/到院前心肺功能停止"] <= 0 || got["trauma/到院前心肺功能停止"] <= 0 {
		t.Errorf("cardiac arrest columns %v", got)
	}
	if len(got) != 25 {
		t.Errorf("items = %d", len(got))
	}
}

func TestParseBadHeader(t *testing.T) {
	if _, err := Parse([]byte("\"消防緊急救護服務\",\"甲\"\n")); err == nil {
		t.Error("want error")
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/ems": "testdata/ems.csv"})
	env := srv.Env(db, time.Date(2026, 12, 2, 10, 0, 0, 0, pipeline.Taipei))
	p := &Pipeline{URL: srv.URL + "/ems?x=1"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 200 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings %v", res.Warnings)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(DISTINCT county_code) FROM data.ems_month`); n != 4 {
		t.Errorf("counties = %d", n)
	}
	res, err = p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}
}
