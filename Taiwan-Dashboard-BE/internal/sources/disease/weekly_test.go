// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package disease

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParseWeekly(t *testing.T) {
	weekly, ages, err := ParseWeekly(read(t, "testdata/flu_severe.csv"))
	if err != nil || len(weekly) != 13 || len(ages) != 6 {
		t.Fatalf("flu %d weekly, %d ages, %v", len(weekly), len(ages), err)
	}
	if w := weekly[0]; w.Year != 2009 || w.Week != 39 || w.County != "高雄縣(舊)" || w.Cases != 1 {
		t.Errorf("first %+v", w)
	}
	total := 0
	for _, w := range weekly {
		total += w.Cases
	}
	if total != 19 {
		t.Errorf("flu total %d", total)
	}
	if a := ages[len(ages)-1]; a.Year != 2026 || a.AgeGroup != "70+" || a.AgeMin != 70 || a.Cases != 9 {
		t.Errorf("last age %+v", a)
	}
	weekly, ages, err = ParseWeekly(read(t, "testdata/tb.csv"))
	if err != nil || len(weekly) != 6 || len(ages) != 7 {
		t.Fatalf("tb %d weekly, %d ages, %v", len(weekly), len(ages), err)
	}
	for _, c := range []struct {
		year, week int
		want       string
	}{{2025, 1, "2024-12-29"}, {2025, 53, "2025-12-28"}, {2026, 1, "2026-01-04"}, {2026, 47, "2026-11-22"}} {
		if got := EpiWeekStart(c.year, c.week).Format(time.DateOnly); got != c.want {
			t.Errorf("week %d of %d starts %s", c.week, c.year, got)
		}
	}
	if _, _, err := ParseWeekly([]byte("年,週\n2025,1\n")); err == nil {
		t.Error("expected an error for missing columns")
	}
}

func TestWeeklyRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/flu.csv": "testdata/flu_severe.csv", "/ev.csv": "testdata/ev_severe.csv", "/tb.csv": "testdata/tb.csv"})
	env := srv.Env(db, time.Date(2026, 12, 2, 9, 0, 0, 0, pipeline.Taipei))
	p := &WeeklyPipeline{URLs: map[string]string{
		"flu_severe": srv.URL + "/flu.csv", "ev_severe": srv.URL + "/ev.csv", "tb": srv.URL + "/tb.csv"}}
	for i := 0; i < 2; i++ {
		res, err := p.Run(context.Background(), env)
		if err != nil || res.RowsInserted != 51 || len(res.Warnings) != 0 {
			t.Fatalf("run %d: %+v, %v", i, res, err)
		}
		if got := res.LastObservedAt.Format(time.DateOnly); got != "2026-11-28" {
			t.Errorf("observed %s", got)
		}
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(cases) FROM data.cdc_weekly_county WHERE disease = 'flu_severe'`); n != 19 {
		t.Errorf("flu cases = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(cases) FROM data.cdc_weekly_county WHERE disease = 'flu_severe' AND county_code = '64000'`); n != 1 {
		t.Errorf("old Kaohsiung County cases = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(cases) FROM data.cdc_weekly_county WHERE disease = 'ev_severe' AND county_code = '67000'`); n != 1 {
		t.Errorf("old Tainan City cases = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(cases) FROM data.cdc_age_year WHERE disease = 'tb'`); n != 14 {
		t.Errorf("tb age cases = %d", n)
	}

	srv.Fail("/tb.csv", http.StatusNotFound)
	res, err := p.Run(context.Background(), env)
	if err != nil || len(res.Warnings) != 1 {
		t.Fatalf("partial run %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.cdc_weekly_county WHERE disease = 'tb'`); n != 6 {
		t.Errorf("tb rows kept = %d", n)
	}
}

func TestWeeklySkipsUnchanged(t *testing.T) {
	db := testdb.New(t)
	body := read(t, "testdata/ev_severe.csv")
	modified := time.Date(2026, 11, 30, 23, 41, 0, 0, time.UTC)
	var gets atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			gets.Add(1)
		}
		http.ServeContent(w, r, "ev.csv", modified, bytes.NewReader(body))
	}))
	defer srv.Close()
	env := pipeline.Env{
		DB:     db,
		Fetch:  &pipeline.Fetcher{Client: srv.Client(), UserAgent: "test", MaxBytes: 10 << 20},
		Now:    func() time.Time { return time.Date(2026, 12, 2, 9, 0, 0, 0, pipeline.Taipei) },
		Logger: slog.New(slog.DiscardHandler),
	}
	p := &WeeklyPipeline{URLs: map[string]string{"ev_severe": srv.URL + "/ev.csv"}}
	if res, err := p.Run(context.Background(), env); err != nil || res.RowsInserted != 19 {
		t.Fatalf("first run %+v, %v", res, err)
	}
	if res, err := p.Run(context.Background(), env); err != nil || res.RowsInserted != 0 {
		t.Fatalf("second run %+v, %v", res, err)
	}
	if n := gets.Load(); n != 1 {
		t.Errorf("downloads = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.cdc_weekly_county`); n != 11 {
		t.Errorf("rows = %d", n)
	}
}
