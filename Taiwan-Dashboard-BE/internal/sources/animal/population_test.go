// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package animal

import (
	"context"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParsePopulation(t *testing.T) {
	b, err := os.ReadFile("testdata/population.json")
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParsePopulation(b)
	if err != nil || len(list) != 9 {
		t.Fatalf("population %+v, %v", list, err)
	}
	if p := list[0]; p.Year != 2025 || p.County != "臺北市" || p.HouseholdDogs == nil || *p.HouseholdDogs != 135956 || p.StrayDogs != nil {
		t.Errorf("first %+v", p)
	}
	if p := list[3]; p.Year != 2024 || p.HouseholdDogs != nil || p.StrayDogs == nil || *p.StrayDogs != 1908 {
		t.Errorf("stray year %+v", p)
	}
	if p := list[len(list)-1]; p.County != "桃園市" || p.Year != 2013 {
		t.Errorf("last %+v", p)
	}
}

func TestPopulationRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/pop": "testdata/population.json"})
	env := srv.Env(db, time.Date(2026, 12, 2, 9, 0, 0, 0, pipeline.Taipei))
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		res, err := (&PopulationPipeline{URL: srv.URL + "/pop"}).Run(ctx, env)
		if err != nil || res.RowsInserted != 9 || len(res.Warnings) != 0 {
			t.Fatalf("run %d: %+v, %v", i, res, err)
		}
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.pet_population WHERE county_code = '68000' AND year = 2013`); n != 1 {
		t.Errorf("桃園 2013 rows = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.pet_population WHERE stray_dogs IS NOT NULL AND year = 2024`); n != 3 {
		t.Errorf("2024 stray rows = %d", n)
	}
}
