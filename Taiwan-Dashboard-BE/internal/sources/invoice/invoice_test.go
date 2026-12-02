// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package invoice

import (
	"context"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParsePeriod(t *testing.T) {
	p, ok := ParsePeriod("20250506")
	if !ok || !p.Equal(time.Date(2025, 5, 1, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("20250506 = %v %v", p, ok)
	}
	for _, s := range []string{"", "202505", "20250607", "20251213", "abcd0102"} {
		if _, ok := ParsePeriod(s); ok {
			t.Errorf("%q should not parse", s)
		}
	}
}

func TestParseCounty(t *testing.T) {
	b, err := os.ReadFile("testdata/county.csv")
	if err != nil {
		t.Fatal(err)
	}
	counties := pipeline.NewCounties(map[string][]string{
		"63000": {"臺北市"}, "65000": {"新北市"}, "68000": {"桃園市"}, "66000": {"臺中市"}, "67000": {"臺南市"},
		"64000": {"高雄市"}, "10017": {"基隆市"}, "10004": {"新竹縣"}, "10018": {"新竹市"}, "10013": {"屏東縣"},
		"10007": {"彰化縣"}, "10010": {"嘉義縣"},
	})
	rows, unknown, err := ParseCounty(b, counties)
	if err != nil {
		t.Fatal(err)
	}
	if len(unknown) != 1 || unknown[0] != "苗栗縣" {
		t.Errorf("unknown = %v", unknown)
	}
	got := map[string]int{}
	for _, r := range rows {
		if r.Period.Month() == 7 && r.County == "63000" {
			got[r.PrizeCode] = r.Invoices
		}
	}
	if got["A"] != 5 || got["0"] != 6 || got["1"] != 12 || got["6"] != 861534 {
		t.Errorf("Taipei 2026/07-08 = %v", got)
	}
}

func TestParseIndustry(t *testing.T) {
	b, err := os.ReadFile("testdata/industry.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseIndustry(b)
	if err != nil || len(rows) != 36 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	if r := rows[6]; r.IndustryCode != "47" || r.IndustryName != "零售業" || r.PrizeCode != "A" || r.Invoices != 10 || r.Period.Month() != 7 {
		t.Errorf("row %+v", r)
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/county": "testdata/county.csv", "/industry": "testdata/industry.csv"})
	env := srv.Env(db, time.Date(2026, 12, 2, 22, 7, 0, 0, pipeline.Taipei))
	ctx := context.Background()

	cp := &CountyPipeline{URL: srv.URL + "/county"}
	res, err := cp.Run(ctx, env)
	if err != nil || res.RowsInserted == 0 || len(res.Warnings) != 0 {
		t.Fatalf("county run %+v, %v", res, err)
	}
	if want := time.Date(2026, 8, 31, 0, 0, 0, 0, pipeline.Taipei); !res.LastObservedAt.Equal(want) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(invoices) FROM data.invoice_prize_county WHERE county_code = '63000' AND prize_code = 'A' AND period = '2026-07-01'`); n != 5 {
		t.Errorf("Taipei special prizes = %d", n)
	}
	res, err = cp.Run(ctx, env)
	if err != nil || res.RowsInserted != 0 {
		t.Errorf("second county run %+v, %v", res, err)
	}

	ip := &IndustryPipeline{URL: srv.URL + "/industry"}
	res, err = ip.Run(ctx, env)
	if err != nil || res.RowsInserted != 36 {
		t.Fatalf("industry run %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(invoices) FROM data.invoice_prize_industry WHERE industry_name = '零售業' AND prize_code IN ('A', '0', '1')`); n != 92 {
		t.Errorf("retail big prizes = %d", n)
	}
}
