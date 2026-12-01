// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package watersupply

import (
	"context"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func testCounties() *pipeline.Counties {
	return pipeline.NewCounties(map[string][]string{
		"63000": {"臺北市", "台北市"}, "65000": {"新北市"}, "66000": {"臺中市", "台中市"}, "10002": {"宜蘭縣"},
	})
}

func TestParseDrought(t *testing.T) {
	list, warnings, err := ParseDrought(read(t, "drought.json"))
	if err != nil || len(warnings) != 0 {
		t.Fatalf("%v %v", err, warnings)
	}
	if len(list) != 36 {
		t.Fatalf("alerts = %d", len(list))
	}
	last := list[len(list)-1]
	if last.Date.Format(time.DateOnly) != "2026-04-27" || last.SupplyArea != "臺中地區" || last.Rank != 1 || last.Level != "水情稍緊" {
		t.Errorf("last %+v", last)
	}
	for _, a := range list {
		if a.SupplyArea == "臺南市" && a.Date.Format(time.DateOnly) == "2021-04-06" && a.Rank != 3 {
			t.Errorf("臺南 2021-04-06 %+v", a)
		}
	}
	if _, _, err := ParseDrought([]byte(`[{"日期":"2026-01-01"}]`)); err == nil {
		t.Error("missing columns should fail")
	}
	_, warnings, _ = ParseDrought([]byte(`[{"通報日期":"2026-01-01","預警水情":"四階限水","供水區":"某地"}]`))
	if len(warnings) != 1 {
		t.Errorf("unknown level warnings = %v", warnings)
	}
}

func TestParseUse(t *testing.T) {
	list, warnings, err := ParseUse(read(t, "use.json"), testCounties())
	if err != nil || len(warnings) != 0 || len(list) != 29 {
		t.Fatalf("%d %v %v", len(list), err, warnings)
	}
	codes := map[string]string{}
	for _, u := range list {
		if u.Year == 2025 && u.Unit == "宜蘭縣" {
			if u.PerPerson == nil || *u.PerPerson < 304 || *u.PerPerson > 305 || u.Consumption != 47907128 {
				t.Errorf("宜蘭 2025 %+v", u)
			}
		}
		if u.Year == 2010 {
			codes[u.Unit] = u.CountyCode
		}
	}
	if codes["臺中市"] != "66000" || codes["臺中縣"] != "" || codes["臺北縣"] != "" {
		t.Errorf("2010 codes %v", codes)
	}
}

func TestParseCoverage(t *testing.T) {
	list, warnings, err := ParseCoverage(read(t, "coverage.json"))
	if err != nil || len(warnings) != 0 || len(list) != 20 {
		t.Fatalf("%d %v %v", len(list), err, warnings)
	}
	kinds := map[string]int{}
	for _, c := range list {
		kinds[c.Kind]++
		if c.Unit == taiwanWater && c.Period.Year() == 2006 && c.AreaPopulation != 18917224 {
			t.Errorf("台水 2006 %+v", c)
		}
	}
	if kinds["company"] != 2 || kinds["branch"] != 14 || kinds["utility"] != 4 {
		t.Errorf("kinds %v", kinds)
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/drought":  "testdata/drought.json",
		"/use":      "testdata/use.json",
		"/coverage": "testdata/coverage.json",
	})
	env := srv.Env(db, time.Date(2026, 12, 2, 12, 40, 0, 0, pipeline.Taipei))
	ctx := context.Background()

	dp := &DroughtPipeline{URL: srv.URL + "/drought"}
	res, err := dp.Run(ctx, env)
	if err != nil || res.RowsInserted != 36 {
		t.Fatalf("drought %+v, %v", res, err)
	}
	if res, err := dp.Run(ctx, env); err != nil || res.RowsInserted != 0 {
		t.Errorf("drought rerun %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.drought_alert WHERE level_rank >= 2`); n == 0 {
		t.Error("no rationing alerts")
	}

	up := &UsePipeline{URL: srv.URL + "/use"}
	res, err = up.Run(ctx, env)
	if err != nil || res.RowsInserted != 29 || len(res.Warnings) != 0 {
		t.Fatalf("use %+v, %v", res, err)
	}
	if res.LastObservedAt.Year() != 2025 {
		t.Errorf("use observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.water_use WHERE year = 2025 AND county_code IS NOT NULL`); n != 22 {
		t.Errorf("2025 counties = %d", n)
	}

	cp := &CoveragePipeline{URL: srv.URL + "/coverage"}
	res, err = cp.Run(ctx, env)
	if err != nil || res.RowsInserted != 20 || len(res.Warnings) != 0 {
		t.Fatalf("coverage %+v, %v", res, err)
	}
	var rate float64
	if err := db.QueryRow(`SELECT sum(served) / sum(area_population) * 100 FROM data.water_coverage
		WHERE kind <> 'branch' AND period = '2025-12-31'`).Scan(&rate); err != nil || rate < 95 || rate > 96.5 {
		t.Errorf("national coverage %v, %v", rate, err)
	}
}
