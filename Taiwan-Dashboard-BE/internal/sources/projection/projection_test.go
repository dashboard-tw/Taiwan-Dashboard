// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package projection

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParseProjection(t *testing.T) {
	b, err := os.ReadFile("testdata/projection.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, warnings, err := ParseProjection(b, 2025)
	if err != nil || len(warnings) != 0 || len(rows) != 21 {
		t.Fatalf("rows=%d warnings=%v err=%v", len(rows), warnings, err)
	}
	var got *Row
	for i, r := range rows {
		if r.Year == 1960 {
			t.Fatalf("empty year kept: %+v", r)
		}
		if r.Year < 2025 && r.Projected || r.Year >= 2025 && !r.Projected {
			t.Errorf("projected flag %+v", r)
		}
		if r.Scenario == "medium" && r.Year == 2040 {
			got = &rows[i]
		}
	}
	want := Row{Scenario: "medium", Year: 2040, Projected: true, Total: 21053737,
		Child: 1158403, Working: 13087193, Elderly: 6808141, Age6: 74515, Age18: 141389}
	if got == nil || *got != want {
		t.Errorf("2040 medium %+v", got)
	}
	if _, _, err := ParseProjection([]byte("推估情境,西元年,性別\n"), 2025); err == nil {
		t.Error("changed header must fail")
	}
}

func TestCSVURL(t *testing.T) {
	b, err := os.ReadFile("testdata/meta.json")
	if err != nil {
		t.Fatal(err)
	}
	u, start, err := CSVURL(b)
	if err != nil || start != 2025 ||
		u != "BASE/Common/Custom/Custom_GetOpenDatas.ashx/464/CsvClick/1AF8BC963E1CB6F5?eYear=2070&sYear=1960" {
		t.Errorf("url %q start %d err %v", u, start, err)
	}
	if _, _, err := CSVURL([]byte(`{"result":{"distribution":[{"resourceFormat":"CSV","resourceDownloadUrl":"https://x/a.csv"}]}}`)); err == nil {
		t.Error("missing sYear must fail")
	}
}

func newServer(t *testing.T) *pipelinetest.Server {
	t.Helper()
	srv := pipelinetest.NewServer(t, map[string]string{
		"/Common/Custom/Custom_GetOpenDatas.ashx/464/CsvClick/1AF8BC963E1CB6F5": "testdata/projection.csv",
	})
	b, err := os.ReadFile("testdata/meta.json")
	if err != nil {
		t.Fatal(err)
	}
	meta := filepath.Join(t.TempDir(), "meta.json")
	if err := os.WriteFile(meta, bytes.ReplaceAll(b, []byte("BASE"), []byte(srv.URL)), 0o600); err != nil {
		t.Fatal(err)
	}
	srv.Set("/api/v2/rest/dataset/6101", meta)
	return srv
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := newServer(t)
	ctx := context.Background()
	env := srv.Env(db, time.Date(2026, 12, 2, 10, 0, 0, 0, pipeline.Taipei))
	p := &Pipeline{MetaURL: srv.URL + "/api/v2/rest/dataset/6101"}
	for i := 0; i < 2; i++ {
		res, err := p.Run(ctx, env)
		if err != nil || res.RowsInserted != 21 || len(res.Warnings) != 0 {
			t.Fatalf("run %d %+v, %v", i, res, err)
		}
		if !res.LastObservedAt.Equal(time.Date(2025, 1, 1, 0, 0, 0, 0, pipeline.Taipei)) {
			t.Errorf("observed %v", res.LastObservedAt)
		}
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.population_projection`); n != 21 {
		t.Errorf("rows %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT age_65_plus FROM data.population_projection WHERE scenario = 'medium' AND year = 2070`); n != 7021507 {
		t.Errorf("2070 elderly %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.population_projection WHERE projected`); n != 12 {
		t.Errorf("projected rows %d", n)
	}

	srv.Set("/Common/Custom/Custom_GetOpenDatas.ashx/464/CsvClick/1AF8BC963E1CB6F5", "testdata/meta.json")
	if _, err := p.Run(ctx, env); err == nil {
		t.Error("broken csv must fail")
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.population_projection`); n != 21 {
		t.Errorf("rows after failed run %d", n)
	}
}
