// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package moenvstat

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

var testNow = time.Date(2026, 12, 2, 12, 0, 0, 0, pipeline.Taipei)

func readRecords(t *testing.T, file string) []map[string]string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	recs, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	return recs
}

func TestParsePeriod(t *testing.T) {
	for s, want := range map[string]Period{
		"115年 8月": {2026, 8}, "114年": {2025, 0}, "110年12月": {2021, 12}, " 99年 1月 ": {2010, 1},
	} {
		if p, ok := ParsePeriod(s); !ok || p != want {
			t.Errorf("%q = %+v, %v", s, p, ok)
		}
	}
	for _, s := range []string{"", "總計", "115年 13月", "2025年"} {
		if p, ok := ParsePeriod(s); ok {
			t.Errorf("%q = %+v", s, p)
		}
	}
	if p := (Period{2026, 0}); p.Kind() != "year" || p.End().Format(time.DateOnly) != "2026-12-31" {
		t.Errorf("year %s %s", p.Kind(), p.End())
	}
	if p := (Period{2026, 2}); p.Kind() != "month" || p.End().Format(time.DateOnly) != "2026-02-28" {
		t.Errorf("month %s %s", p.Kind(), p.End())
	}
}

func TestDecode(t *testing.T) {
	recs, err := Decode([]byte(`{"records":[{"item1":"114年","value1":12}]}`))
	if err != nil || len(recs) != 1 || recs[0]["value1"] != "12" {
		t.Errorf("records %+v, %v", recs, err)
	}
	if recs, err := Decode([]byte("查無資料")); err != nil || len(recs) != 0 {
		t.Errorf("empty %+v, %v", recs, err)
	}
	if _, err := Decode([]byte("<html>")); err == nil {
		t.Error("html should fail")
	}
}

func TestParseRecycling(t *testing.T) {
	list, warnings := ParseRecycling(readRecords(t, "testdata/recycling.json"))
	if len(list) != 11 || len(warnings) != 0 {
		t.Fatalf("list %d, warnings %v", len(list), warnings)
	}
	years := 0
	for _, r := range list {
		if r.Month == 0 {
			years++
		}
		sum := 0.0
		for _, v := range r.Parts {
			sum += *v
		}
		if d := r.Total - sum; d > 2 || d < -2 {
			t.Errorf("%+v parts add up to %v", r, sum)
		}
	}
	if years != 4 {
		t.Errorf("year rows = %d", years)
	}
	bad, w := ParseRecycling([]map[string]string{{"item1": "114年", "item2": "新北市", "value1": "-1"}, {"item1": "總", "item2": "x", "value1": "1"}})
	if len(bad) != 0 || len(w) != 2 {
		t.Errorf("bad rows %+v %v", bad, w)
	}
}

func TestParseAQIDays(t *testing.T) {
	list, warnings := ParseAQIDays(readRecords(t, "testdata/aqi_days.json"))
	if len(list) != 17 || len(warnings) != 0 {
		t.Fatalf("list %d, warnings %v", len(list), warnings)
	}
	for _, r := range list {
		sum := 0.0
		for _, v := range r.Levels[:6] {
			sum += *v
		}
		if sum != r.StationDays || *r.Levels[6] < 0 || *r.Levels[6] > 100 {
			t.Errorf("%+v", r)
		}
	}
}

func TestParseTrophic(t *testing.T) {
	list, warnings := ParseTrophic(readRecords(t, "testdata/reservoir_trophic.json"))
	if len(list) != 12 || len(warnings) != 0 {
		t.Fatalf("list %d, warnings %v", len(list), warnings)
	}
	names := map[string]bool{}
	for _, r := range list {
		names[r.Reservoir] = true
		if r.CTSI <= 0 || r.ChlA == nil || r.TP == nil || r.SD == nil {
			t.Errorf("%+v", r)
		}
	}
	if !names["新山"] || !names["日月潭"] || names["新　山"] {
		t.Errorf("names %v", names)
	}
	if _, w := ParseTrophic([]map[string]string{{"item1": "114年 3月", "item2": "新山", "value1": "40"}}); len(w) != 1 {
		t.Errorf("monthly row should be rejected: %v", w)
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/recycling": "testdata/recycling.json",
		"/aqi":       "testdata/aqi_days.json",
		"/trophic":   "testdata/reservoir_trophic.json",
	})
	env := srv.Env(db, testNow)
	ctx := context.Background()

	cases := []struct {
		p     pipeline.Pipeline
		rows  int
		table string
	}{
		{&RecyclingPipeline{URL: srv.URL + "/recycling", APIKey: "test"}, 11, "data.recycling_county"},
		{&AQIDaysPipeline{URL: srv.URL + "/aqi", APIKey: "test"}, 13, "data.aqi_county_days"},
		{&TrophicPipeline{URL: srv.URL + "/trophic", APIKey: "test"}, 12, "data.reservoir_trophic"},
	}
	for _, c := range cases {
		res, err := c.p.Run(ctx, env)
		if err != nil || res.RowsInserted != c.rows || len(res.Warnings) != 0 || res.LastObservedAt.IsZero() {
			t.Fatalf("%s: %+v, %v", c.p.Dataset().ID, res, err)
		}
		if n := pipelinetest.Count(t, db, `SELECT count(*) FROM `+c.table); n != c.rows {
			t.Errorf("%s rows = %d", c.table, n)
		}
		if res, err := c.p.Run(ctx, env); err != nil || res.RowsInserted != 0 {
			t.Errorf("%s second run %+v, %v", c.table, res, err)
		}
	}

	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.recycling_county WHERE period_type = 'year' AND period = '2025-01-01'`); n != 4 {
		t.Errorf("recycling 2025 rows = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.aqi_county_days WHERE period_type = 'month' AND period = '2026-08-01'`); n != 3 {
		t.Errorf("aqi 2026-08 rows = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.reservoir_trophic WHERE reservoir = '新山' AND year = 2025`); n != 1 {
		t.Errorf("trophic 新山 2025 rows = %d", n)
	}

	for _, p := range []pipeline.Pipeline{&RecyclingPipeline{URL: srv.URL + "/recycling"}, &AQIDaysPipeline{URL: srv.URL + "/aqi"}, &TrophicPipeline{URL: srv.URL + "/trophic"}} {
		if _, err := p.Run(ctx, env); !errors.Is(err, pipeline.ErrNotConfigured) {
			t.Errorf("%s without a key: %v", p.Dataset().ID, err)
		}
	}
}

func TestPaging(t *testing.T) {
	old := pageSize
	pageSize = 4
	t.Cleanup(func() { pageSize = old })

	var all []json.RawMessage
	b, err := os.ReadFile("testdata/reservoir_trophic.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &all); err != nil {
		t.Fatal(err)
	}
	calls := 0
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		q := r.URL.Query()
		if q.Get("api_key") != "k" || q.Get("format") != "JSON" {
			http.Error(w, "bad query", http.StatusBadRequest)
			return
		}
		off, _ := strconv.Atoi(q.Get("offset"))
		lim, _ := strconv.Atoi(q.Get("limit"))
		page := all[min(off, len(all)):min(off+lim, len(all))]
		if len(page) == 0 {
			w.Write([]byte("查無資料"))
			return
		}
		json.NewEncoder(w).Encode(page)
	}))
	t.Cleanup(srv.Close)
	env := pipeline.Env{
		Fetch:  &pipeline.Fetcher{Client: srv.Client(), UserAgent: "test", MaxBytes: 1 << 20},
		Now:    func() time.Time { return testNow },
		Logger: slog.New(slog.DiscardHandler),
	}
	recs, err := fetchAll(context.Background(), env, srv.URL, "k")
	if err != nil || len(recs) != len(all) || calls != 4 {
		t.Errorf("records %d of %d in %d calls, %v", len(recs), len(all), calls, err)
	}
}
