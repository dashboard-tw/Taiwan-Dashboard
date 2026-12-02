// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package drinkwater

import (
	"context"
	"errors"
	"os"
	"reflect"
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

func TestParseROCDate(t *testing.T) {
	if d, ok := ParseROCDate("1150521"); !ok || d.Format(time.DateOnly) != "2026-05-21" {
		t.Errorf("1150521 = %v, %v", d, ok)
	}
	if d, ok := ParseROCDate("991231"); !ok || d.Format(time.DateOnly) != "2010-12-31" {
		t.Errorf("991231 = %v, %v", d, ok)
	}
	for _, s := range []string{"", "1151301", "1150230", "abc1234", "11505"} {
		if d, ok := ParseROCDate(s); ok {
			t.Errorf("%q = %v", s, d)
		}
	}
}

func TestSplitItems(t *testing.T) {
	for s, want := range map[string][]string{
		"":                      nil,
		"大腸桿菌群":                 {"大腸桿菌群"},
		"大腸桿菌群、濁度":              {"大腸桿菌群", "濁度"},
		"鉛,1,1,1-三氯乙烷,2,4-地,氨氮": {"鉛", "1,1,1-三氯乙烷", "2,4-地", "氨氮"},
	} {
		if got := SplitItems(s); !reflect.DeepEqual(got, want) {
			t.Errorf("%q = %q", s, got)
		}
	}
}

func TestParseTap(t *testing.T) {
	list, warnings := ParseTap(readRecords(t, "testdata/tap.json"))
	if len(list) != 13 || len(warnings) != 0 {
		t.Fatalf("list %d, warnings %v", len(list), warnings)
	}
	years := 0
	for _, r := range list {
		if r.Period.Month == 0 {
			years++
		}
		if r.Failed > r.Tested {
			t.Errorf("%+v", r)
		}
	}
	if years != 9 {
		t.Errorf("year rows = %d", years)
	}
	bad, w := ParseTap([]map[string]string{
		{"item1": "114年", "item2": "新北市", "value1": "3", "value2": "5"},
		{"item1": "114年", "item2": "新北市", "value1": "-1", "value2": "0"},
		{"item1": "總", "item2": "新北市", "value1": "1", "value2": "0"},
	})
	if len(bad) != 0 || len(w) != 3 {
		t.Errorf("bad rows %+v %v", bad, w)
	}
}

func TestParsePackaged(t *testing.T) {
	list, warnings := ParsePackaged(readRecords(t, "testdata/packaged.json"))
	if len(list) != 22 || len(warnings) != 0 {
		t.Fatalf("list %d, warnings %v", len(list), warnings)
	}
	failed := 0
	for _, s := range list {
		if s.Failed {
			failed++
			if len(s.Items) != 1 {
				t.Errorf("%+v", s)
			}
		}
	}
	if failed != 12 {
		t.Errorf("failed = %d", failed)
	}
	_, w := ParsePackaged([]map[string]string{{"county": "宜蘭縣", "test_date": "1150521", "result": "待驗"}})
	if len(w) != 1 {
		t.Errorf("unknown result should warn: %v", w)
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/tap":      "testdata/tap.json",
		"/packaged": "testdata/packaged.json",
	})
	env := srv.Env(db, testNow)
	ctx := context.Background()

	cases := []struct {
		p    pipeline.Pipeline
		rows int
	}{
		{&TapPipeline{URL: srv.URL + "/tap", APIKey: "test"}, 13},
		{&PackagedPipeline{URL: srv.URL + "/packaged", APIKey: "test"}, 25},
	}
	for _, c := range cases {
		res, err := c.p.Run(ctx, env)
		if err != nil || res.RowsInserted != c.rows || len(res.Warnings) != 0 || res.LastObservedAt.IsZero() {
			t.Fatalf("%s: %+v, %v", c.p.Dataset().ID, res, err)
		}
		if res, err := c.p.Run(ctx, env); err != nil || res.RowsInserted != 0 {
			t.Errorf("%s second run %+v, %v", c.p.Dataset().ID, res, err)
		}
	}

	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.drinking_water_test WHERE source = 'tap' AND period_type = 'year'`); n != 9 {
		t.Errorf("tap year rows = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT failed FROM data.drinking_water_test WHERE source = 'tap' AND period_type = 'year' AND period = '2024-01-01' AND county_code = '64000'`); n != 9 {
		t.Errorf("kaohsiung 2024 failed = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.drinking_water_test WHERE source = 'packaged'`); n != 15 {
		t.Errorf("packaged test rows = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(failed) FROM data.drinking_water_test WHERE source = 'packaged'`); n != 12 {
		t.Errorf("packaged failed = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(failed) FROM data.drinking_water_failed_item WHERE item = '大腸桿菌群'`); n != 11 {
		t.Errorf("coliform = %d", n)
	}

	for _, p := range []pipeline.Pipeline{&TapPipeline{URL: srv.URL + "/tap"}, &PackagedPipeline{URL: srv.URL + "/packaged"}} {
		if _, err := p.Run(ctx, env); !errors.Is(err, pipeline.ErrNotConfigured) {
			t.Errorf("%s without a key: %v", p.Dataset().ID, err)
		}
	}
}
