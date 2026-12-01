// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package tourism

import (
	"context"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func testCounties() *pipeline.Counties {
	return pipeline.NewCounties(map[string][]string{
		"63000": {"臺北市"}, "65000": {"新北市"}, "67000": {"臺南市"}, "10015": {"花蓮縣"},
		"09007": {"連江縣"}, "10013": {"屏東縣"}, "10002": {"宜蘭縣"}, "09020": {"金門縣"},
	})
}

func TestParseSpotVisits(t *testing.T) {
	list, unknown, err := ParseSpotVisits(read(t, "testdata/spots.csv"), testCounties())
	if err != nil {
		t.Fatal(err)
	}
	if unknown != 1 {
		t.Errorf("unknown = %d", unknown)
	}
	if len(list) != 31*12 {
		t.Fatalf("visits = %d", len(list))
	}
	first := list[0]
	if first.Year != 2012 || first.Month != 1 || first.Area != "陽明山國家公園" || first.Spot != "陽明山遊客中心" ||
		first.County != "63000" || first.Category != "國家公園" || first.Visitors != 12187 {
		t.Errorf("first %+v", first)
	}
	seen := map[string]bool{}
	for _, v := range list {
		if v.Year == 2024 && v.Area != "" {
			t.Errorf("a dash area must be empty %+v", v)
		}
		seen[v.County] = true
		if v.Spot == "鵝鑾鼻公園" && v.County != "10013" {
			t.Errorf("trimmed spot %+v", v)
		}
	}
	if !seen["09007"] || !seen["67000"] {
		t.Errorf("counties %v", seen)
	}
	if _, _, err := ParseSpotVisits([]byte("a,b\n1,2\n"), testCounties()); err == nil {
		t.Error("a wrong header must fail")
	}
}

func TestSpotRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/spots.csv": "testdata/spots.csv"})
	ctx := context.Background()
	env := srv.Env(db, time.Date(2026, 12, 2, 6, 36, 0, 0, pipeline.Taipei))
	p := &SpotPipeline{URL: srv.URL + "/spots.csv"}
	for i := 0; i < 2; i++ {
		res, err := p.Run(ctx, env)
		if err != nil || res.RowsInserted != 31*12 || len(res.Warnings) != 0 {
			t.Fatalf("run %d: %+v, %v", i, res, err)
		}
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.tourism_spot_visitors`); n != 31*12 {
		t.Errorf("rows = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(DISTINCT county_code) FROM data.tourism_spot_visitors WHERE year = 2024`); n != 8 {
		t.Errorf("2024 counties = %d", n)
	}
}
