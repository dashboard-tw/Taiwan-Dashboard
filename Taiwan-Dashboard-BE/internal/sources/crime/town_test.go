// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package crime

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParseTown(t *testing.T) {
	b, err := os.ReadFile("testdata/town_11507.csv")
	if err != nil {
		t.Fatal(err)
	}
	counties := pipeline.NewCounties(map[string][]string{"63000": {"臺北市"}, "65000": {"新北市"}})
	q3 := time.Date(2026, 7, 1, 0, 0, 0, 0, pipeline.Taipei)
	q, err := ParseTown(bytes.NewReader(pipeline.StripBOM(b)), q3, counties)
	if err != nil {
		t.Fatal(err)
	}
	want := map[TownKey]int{
		{"63000", "中正區", "住宅竊盜"}: 2,
		{"63000", "中正區", "毒品"}:   1,
		{"63000", "中正區", "強盜"}:   1,
		{"65000", "板橋區", "機車竊盜"}: 1,
		{"65000", "", "機車竊盜"}:    1,
		{"65000", "板橋區", "組織犯罪"}: 1,
	}
	if len(q.Cases) != len(want) || len(q.Unknown) != 0 {
		t.Errorf("cases %v unknown %v", q.Cases, q.Unknown)
	}
	for k, n := range want {
		if q.Cases[k] != n {
			t.Errorf("%v = %d, want %d", k, q.Cases[k], n)
		}
	}
	if _, err := ParseTown(strings.NewReader("type,oc_county\n"), q3, counties); err == nil {
		t.Error("missing columns must fail")
	}
}

func TestTownRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/q2/download": "testdata/town_11507.csv",
		"/q3/download": "testdata/town_11507.csv",
	})
	b, err := os.ReadFile("testdata/town_dataset.json")
	if err != nil {
		t.Fatal(err)
	}
	meta := filepath.Join(t.TempDir(), "dataset.json")
	if err := os.WriteFile(meta, []byte(strings.ReplaceAll(string(b), "https://opdadm.moi.gov.tw", srv.URL)), 0o600); err != nil {
		t.Fatal(err)
	}
	srv.Set("/dataset/14200", meta)
	env := srv.Env(db, time.Date(2026, 12, 9, 3, 0, 0, 0, pipeline.Taipei))
	p := &TownPipeline{Base: srv.URL + "/dataset/", Refresh: 1}
	ctx := context.Background()

	res, err := p.Run(ctx, env)
	if err != nil {
		t.Fatalf("run %+v, %v", res, err)
	}
	if res.RowsFetched != 14 || res.RowsInserted != 12 || len(res.Warnings) != 0 {
		t.Errorf("fetched %d inserted %d warnings %v", res.RowsFetched, res.RowsInserted, res.Warnings)
	}
	if got := res.LastObservedAt.Format(time.DateOnly); got != "2026-09-30" {
		t.Errorf("observed %s", got)
	}
	if n := pipelinetest.Count(t, db, `SELECT cases FROM data.crime_town WHERE quarter = '2026-07-01' AND town_code = '63000050' AND crime = '住宅竊盜'`); n != 2 {
		t.Errorf("中正區住宅竊盜 %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.crime_town WHERE town = '' AND town_code IS NULL`); n != 2 {
		t.Errorf("rows without town %d", n)
	}

	srv.Fail("/q2/download", 500)
	if res, err = p.Run(ctx, env); err != nil || res.RowsFetched != 7 {
		t.Fatalf("older quarters must not be fetched again %+v, %v", res, err)
	}
}
