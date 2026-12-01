// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package enforcement

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/dui.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Parse(b)
	if err != nil || len(rows) != 48 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	oct := time.Date(2026, 10, 1, 0, 0, 0, 0, pipeline.Taipei)
	var national, matsu int
	for _, r := range rows {
		if r.Month.Day() != 1 || r.Month.Year() < 2025 {
			t.Fatalf("unexpected row %+v", r)
		}
		if r.Month.Equal(oct) && r.National {
			national = r.Cases
		}
		if r.Agency == "連江縣" && r.Cases < 0 {
			t.Errorf("連江縣 %+v", r)
		}
		if r.Agency == "連江縣" {
			matsu++
		}
	}
	if national != 4947 || matsu != 16 {
		t.Errorf("national=%d matsu=%d", national, matsu)
	}
}

func TestParseVehicleColumn(t *testing.T) {
	b, err := os.ReadFile("testdata/speed.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Parse(b)
	if err != nil || len(rows) != 6 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	for _, r := range rows {
		if r.Agency == "連江縣" && r.Month.Month() == time.October && r.Cases != 0 {
			t.Errorf("dash should be zero: %+v", r)
		}
	}
	if _, err := Parse([]byte("\"年\",\"縣市\",\"件數\"\n")); err == nil {
		t.Error("a changed header must fail")
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	routes := map[string]string{}
	for _, it := range DefaultItems {
		switch {
		case it.FunID == "q06030101":
			routes["/"+it.FunID] = "testdata/dui.csv"
		case it.Name == "其他":
			routes["/"+it.FunID] = "testdata/other.csv"
		default:
			routes["/"+it.FunID] = "testdata/speed.csv"
		}
	}
	srv := pipelinetest.NewServer(t, routes)
	env := srv.Env(db, time.Date(2026, 12, 2, 9, 0, 0, 0, pipeline.Taipei))
	p := &Pipeline{URL: srv.URL + "/{funid}?ymf={from}&ymt={to}"}
	ctx := context.Background()
	res, err := p.Run(ctx, env)
	// 酒駕 16 個月 × 3，其他 8 項各 2 個月 × 3
	if err != nil || res.RowsInserted != 48+8*6 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2026, 10, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT cases FROM data.traffic_enforcement_national WHERE month = '2026-10-01' AND item = '酒後駕車'`); n != 4947 {
		t.Errorf("national dui = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(DISTINCT county_code) FROM data.traffic_enforcement_month`); n != 2 {
		t.Errorf("counties = %d", n)
	}
	res, err = p.Run(ctx, env)
	if err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}

	srv.Fail("/q06020401", http.StatusInternalServerError)
	if _, err := p.Run(ctx, env); err == nil {
		t.Error("a failed table should fail the run")
	}
}
