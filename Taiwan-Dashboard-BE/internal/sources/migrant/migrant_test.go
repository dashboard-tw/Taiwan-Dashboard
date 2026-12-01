// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package migrant

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParseCounty(t *testing.T) {
	b, err := os.ReadFile("testdata/county.csv")
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]bool{"65000": true, "63000": true, "09020": true, "09007": true}
	rows, warnings, err := ParseCounty(b, codes)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4*7 {
		t.Fatalf("rows %d", len(rows))
	}
	if len(warnings) != 18 {
		t.Errorf("warnings %d %v", len(warnings), warnings)
	}
	got := map[string]int{}
	for _, r := range rows {
		if r[0] != 2025 {
			t.Errorf("year %v", r[0])
		}
		got[r[1].(string)+r[2].(string)] = r[3].(int)
	}
	if got["65000印尼"] != 46716 || got["09007越南"] != 98 || got["63000其他"] != 0 {
		t.Errorf("values %v", got)
	}
	if _, _, err := ParseCounty([]byte("年度,縣市\n114,臺北市\n"), codes); err == nil {
		t.Error("missing columns should fail")
	}
}

func TestParseSector(t *testing.T) {
	b, err := os.ReadFile("testdata/sector112.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, warnings, err := ParseSector(b)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("112 %v %v", warnings, err)
	}
	got := map[string]int{}
	for _, r := range rows {
		got[r[1].(string)+r[2].(string)] = r[3].(int)
	}
	if _, ok := got["產業農業"]; ok {
		t.Error("農業 is a subtotal in 112")
	}
	if _, ok := got["社福看護工"]; ok {
		t.Error("看護工 is a subtotal in 112")
	}
	if got["產業合計"] != 519125 || got["社福合計"] != 234305 || got["產業船員"] != 12062 || got["社福家庭看護工"] != 214256 {
		t.Errorf("112 %v", got)
	}

	b, err = os.ReadFile("testdata/sector114.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, warnings, err = ParseSector(b)
	if err != nil || len(warnings) != 0 || len(rows) != 2+4+4 {
		t.Fatalf("114 %d %v %v", len(rows), warnings, err)
	}
	if r := rows[0]; r[0] != 2025 || r[1] != "產業" || r[2] != "合計" || r[3] != 540662 {
		t.Errorf("114 first %v", r)
	}
	if _, _, err := ParseSector([]byte("年度,總計\n114,1\n")); err == nil {
		t.Error("missing totals should fail")
	}
}

func fixture(t *testing.T, dir, name string, urls ...string) string {
	t.Helper()
	type d struct {
		Format string `json:"resourceFormat"`
		URL    string `json:"resourceDownloadUrl"`
	}
	var list []d
	for _, u := range urls {
		list = append(list, d{"CSV", u}, d{"JSON", u + ".json"})
	}
	b, err := json.Marshal(map[string]any{"success": true, "result": map[string]any{"distribution": list}})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	dir := t.TempDir()
	srv := pipelinetest.NewServer(t, map[string]string{
		"/county.csv": "testdata/county.csv",
		"/s112.csv":   "testdata/sector112.csv",
		"/s114.csv":   "testdata/sector114.csv",
	})
	srv.Set("/dataset/41881", fixture(t, dir, "41881.json", srv.URL+"/county.csv"))
	srv.Set("/dataset/41880", fixture(t, dir, "41880.json", srv.URL+"/s112.csv", srv.URL+"/s114.csv"))
	env := srv.Env(db, time.Date(2026, 12, 2, 17, 41, 0, 0, pipeline.Taipei))
	ctx := context.Background()

	res, err := (&CountyPipeline{Base: srv.URL + "/dataset/"}).Run(ctx, env)
	if err != nil || res.RowsInserted != 22*7 || len(res.Warnings) != 0 {
		t.Fatalf("county %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2025, 12, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(workers) FROM data.migrant_county WHERE year = 2025`); n != 866275 {
		t.Errorf("national total %d", n)
	}

	res, err = (&SectorPipeline{Base: srv.URL + "/dataset/"}).Run(ctx, env)
	if err != nil || res.RowsInserted != 21 || len(res.Warnings) != 0 {
		t.Fatalf("sector %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(workers) FROM data.migrant_sector WHERE year = 2025 AND item = '合計'`); n != 766212 {
		t.Errorf("sector total %d", n)
	}

	if _, err := (&CountyPipeline{Base: srv.URL + "/dataset/"}).Run(ctx, env); err != nil {
		t.Fatal(err)
	}
	if _, err := (&SectorPipeline{Base: srv.URL + "/dataset/"}).Run(ctx, env); err != nil {
		t.Fatal(err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.migrant_sector`); n != 21 {
		t.Errorf("sector rows after rerun %d", n)
	}
}
