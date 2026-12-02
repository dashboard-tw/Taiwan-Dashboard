// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package newresident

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

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/a_1_9.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != (14+22+14)*2 {
		t.Fatalf("rows %d", len(rows))
	}
	sum := map[string]int{}
	for _, r := range rows {
		if r.SchoolYear == 114 {
			sum[r.Kind+r.Level] += r.Male + r.Female
		}
	}
	if sum["countyelementary"] != 63145 || sum["nationalityelementary"] != 63145 || sum["countyjunior"] != 35690 {
		t.Errorf("sums %v", sum)
	}
	if r := rows[0]; r.SchoolYear != 113 || r.Kind != "nationality" || r.Name != "大陸地區" || r.Level != "elementary" {
		t.Errorf("first %+v", r)
	}
	if _, err := Parse([]byte("學年度,縣市別\n114,臺北市\n")); err == nil {
		t.Error("missing columns should fail")
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/a.csv": "testdata/a_1_9.csv"})
	meta, err := json.Marshal(map[string]any{"success": true, "result": map[string]any{"distribution": []map[string]string{
		{"resourceFormat": "JSON", "resourceDownloadUrl": srv.URL + "/a.json"},
		{"resourceFormat": "CSV", "resourceDownloadUrl": srv.URL + "/a.csv"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	mp := filepath.Join(t.TempDir(), "46320.json")
	if err := os.WriteFile(mp, meta, 0o600); err != nil {
		t.Fatal(err)
	}
	srv.Set("/dataset/46320", mp)
	env := srv.Env(db, time.Date(2026, 12, 2, 23, 47, 0, 0, pipeline.Taipei))
	ctx := context.Background()
	p := &Pipeline{Base: srv.URL + "/dataset/"}

	res, err := p.Run(ctx, env)
	if err != nil || res.RowsInserted != (22+28)*2 || len(res.Warnings) != 0 {
		t.Fatalf("%+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2025, 9, 1, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(male + female) FROM data.new_resident_county WHERE school_year = 114 AND level = 'junior'`); n != 35690 {
		t.Errorf("junior total %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT male FROM data.new_resident_county WHERE school_year = 114 AND level = 'elementary' AND county_code = '09020'`); n != 244 {
		t.Errorf("金門 %d", n)
	}
	if _, err := p.Run(ctx, env); err != nil {
		t.Fatal(err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.new_resident_nationality`); n != 56 {
		t.Errorf("rows after rerun %d", n)
	}
}
