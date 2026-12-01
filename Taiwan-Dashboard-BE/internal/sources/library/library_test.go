// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package library

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/2025.json")
	if err != nil {
		t.Fatal(err)
	}
	counties := pipeline.NewCounties(map[string][]string{"63000": {"臺北市"}, "65000": {"新北市"}, "09007": {"連江縣"}})
	rows, warnings, err := Parse(b, 2025, counties)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || len(warnings) != 19 {
		t.Fatalf("rows %d warnings %d %v", len(rows), len(warnings), warnings)
	}
	got := map[string][]any{}
	for _, r := range rows {
		got[r[1].(string)] = r
	}
	tp := got["63000"]
	if tp[0] != 2025 || *tp[2].(*int64) != 46 || tp[3] != int64(2439507) || *tp[4].(*int64) != 8020820 ||
		*tp[5].(*int64) != 2750265 || tp[6] != int64(13413178) || *tp[7].(*int64) != 4308210 {
		t.Errorf("臺北市 %v", tp)
	}
	if got["65000"][6] != int64(35301750) || *got["65000"][4].(*int64) != 8468012 {
		t.Errorf("新北市 should exclude national libraries: %v", got["65000"])
	}

	b, err = os.ReadFile("testdata/2026.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Parse(b, 2026, counties); !errors.Is(err, ErrNotPublished) {
		t.Errorf("2026 %v", err)
	}
	if _, _, err := Parse([]byte(`[{"縣市別":"2024-臺北市","服務轄區人口數":"1","全年圖書資訊借閱冊數":"1"}]`), 2025, counties); err == nil {
		t.Error("wrong year should fail")
	}
	if _, _, err := Parse([]byte(`[{"縣市別":"2025-臺北市"}]`), 2025, counties); err == nil {
		t.Error("missing columns should fail")
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/y/2024": "testdata/2024.json",
		"/y/2025": "testdata/2025.json",
		"/y/2026": "testdata/2026.json",
	})
	env := srv.Env(db, time.Date(2026, 12, 2, 19, 29, 0, 0, pipeline.Taipei))
	ctx := context.Background()
	p := &Pipeline{URL: srv.URL + "/y/%d", FirstYear: 2024}

	res, err := p.Run(ctx, env)
	if err != nil || res.RowsInserted != 44 || len(res.Warnings) != 0 {
		t.Fatalf("%+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2025, 12, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(loans) FROM data.library_county WHERE year = 2025`); n != 132433826 {
		t.Errorf("national loans %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(population) FROM data.library_county WHERE year = 2024`); n != 23400220 {
		t.Errorf("2024 population %d", n)
	}

	if _, err := p.Run(ctx, env); err != nil {
		t.Fatal(err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.library_county`); n != 44 {
		t.Errorf("rows after rerun %d", n)
	}

	srv.Fail("/y/2025", 500)
	if _, err := p.Run(ctx, env); err == nil {
		t.Error("server error should fail")
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.library_county`); n != 44 {
		t.Errorf("rows after failed run %d", n)
	}
}
