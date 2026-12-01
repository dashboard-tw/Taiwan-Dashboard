// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package moenvcase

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
	"dashboard.tw/backend/internal/sources/moenvstat"
	"dashboard.tw/backend/internal/testdb"
)

var testNow = time.Date(2026, 12, 2, 12, 0, 0, 0, pipeline.Taipei)

func readRecords(t *testing.T, file string) []map[string]string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	recs, err := moenvstat.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	return recs
}

func sum(v []*float64) float64 {
	s := 0.0
	for _, x := range v {
		if x != nil {
			s += *x
		}
	}
	return s
}

func TestParseComplaints(t *testing.T) {
	list, warnings := ParseComplaints(readRecords(t, "testdata/complaint.json"))
	if len(list) != 29 || len(warnings) != 0 {
		t.Fatalf("list %d, warnings %v", len(list), warnings)
	}
	years := 0
	for _, r := range list {
		if len(r.Values) != len(ComplaintColumns) {
			t.Fatalf("%+v", r)
		}
		if r.Month == 0 {
			years++
		}
		total := *r.Values[0]
		if s := sum(r.Values[1:7]); s != total {
			t.Errorf("%s %d/%d reasons add up to %v, total %v", r.County, r.Year, r.Month, s, total)
		}
		if s := sum(r.Values[7:]); s != total {
			t.Errorf("%s %d/%d targets add up to %v, total %v", r.County, r.Year, r.Month, s, total)
		}
	}
	if years != 3 {
		t.Errorf("year rows = %d", years)
	}
	bad, w := ParseComplaints([]map[string]string{
		{"item1": "113年 1月", "item2": "新北市", "value1": "-3"},
		{"item1": "113年 1月", "item2": "新北市", "value1": ""},
		{"item1": "總計", "item2": "新北市", "value1": "1"},
		{"item1": "113年 1月", "item2": "", "value1": "1"},
	})
	if len(bad) != 0 || len(w) != 4 {
		t.Errorf("bad rows %+v %v", bad, w)
	}
}

func TestParseFines(t *testing.T) {
	for _, file := range []string{"testdata/fine_count.json", "testdata/fine_amount.json"} {
		list, warnings := ParseFines(readRecords(t, file))
		if len(list) != 29 || len(warnings) != 0 {
			t.Fatalf("%s: list %d, warnings %v", file, len(list), warnings)
		}
		for _, r := range list {
			if len(r.Values) != 1+len(FineCategories) {
				t.Fatalf("%+v", r)
			}
			if d := *r.Values[0] - sum(r.Values[1:]); d > 2 || d < -2 {
				t.Errorf("%s %s %d/%d parts differ from total by %v", file, r.County, r.Year, r.Month, d)
			}
		}
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/complaint": "testdata/complaint.json",
		"/count":     "testdata/fine_count.json",
		"/amount":    "testdata/fine_amount.json",
	})
	env := srv.Env(db, testNow)
	ctx := context.Background()

	cases := []struct {
		p    pipeline.Pipeline
		rows int
	}{
		{&ComplaintPipeline{URL: srv.URL + "/complaint", APIKey: "test"}, 28},
		{&FineCountPipeline{URL: srv.URL + "/count", APIKey: "test"}, 28 * len(FineCategories)},
		{&FineAmountPipeline{URL: srv.URL + "/amount", APIKey: "test"}, 28 * len(FineCategories)},
	}
	for _, c := range cases {
		res, err := c.p.Run(ctx, env)
		if err != nil || res.RowsInserted != c.rows || len(res.Warnings) != 0 || res.LastObservedAt.IsZero() {
			t.Fatalf("%s: %+v, %v", c.p.Dataset().ID, res, err)
		}
		if got := res.LastObservedAt.Format(time.DateOnly); got != "2024-10-31" {
			t.Errorf("%s observed %s", c.p.Dataset().ID, got)
		}
		if res, err := c.p.Run(ctx, env); err != nil || res.RowsInserted != 0 {
			t.Errorf("%s second run %+v, %v", c.p.Dataset().ID, res, err)
		}
	}

	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.pollution_complaint`); n != 28 {
		t.Errorf("complaint rows = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.pollution_complaint WHERE period_type = 'year' AND period = '2023-01-01'`); n != 3 {
		t.Errorf("complaint 2023 rows = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.pollution_complaint
		WHERE total <> air + odor + noise + water + waste + other_reason`); n != 0 {
		t.Errorf("complaint rows that do not add up = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.env_fine WHERE fine_count IS NULL OR fine_amount_k IS NULL`); n != 0 {
		t.Errorf("fine rows missing a value = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(fine_count)::int FROM data.env_fine
		WHERE period_type = 'month' AND period = '2024-10-01' AND county_code = '65000'`); n != 6400 {
		t.Errorf("新北市 2024-10 fines = %d", n)
	}

	for _, p := range []pipeline.Pipeline{&ComplaintPipeline{URL: srv.URL + "/complaint"}, &FineCountPipeline{URL: srv.URL + "/count"}, &FineAmountPipeline{URL: srv.URL + "/amount"}} {
		if _, err := p.Run(ctx, env); !errors.Is(err, pipeline.ErrNotConfigured) {
			t.Errorf("%s without a key: %v", p.Dataset().ID, err)
		}
	}
}

func TestPaging(t *testing.T) {
	old := pageSize
	pageSize = 10
	t.Cleanup(func() { pageSize = old })

	var all []json.RawMessage
	b, err := os.ReadFile("testdata/complaint.json")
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
		json.NewEncoder(w).Encode(all[min(off, len(all)):min(off+lim, len(all))])
	}))
	t.Cleanup(srv.Close)
	env := pipeline.Env{
		Fetch:  &pipeline.Fetcher{Client: srv.Client(), UserAgent: "test", MaxBytes: 1 << 20},
		Now:    func() time.Time { return testNow },
		Logger: slog.New(slog.DiscardHandler),
	}
	recs, err := fetchAll(context.Background(), env, srv.URL, "k")
	if err != nil || len(recs) != len(all) || calls != 3 {
		t.Errorf("records %d of %d in %d calls, %v", len(recs), len(all), calls, err)
	}
}
