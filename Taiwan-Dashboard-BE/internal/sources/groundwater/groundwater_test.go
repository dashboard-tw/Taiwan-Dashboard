// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package groundwater

import (
	"context"
	"net/http"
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

func TestParseWells(t *testing.T) {
	wells, warnings, err := ParseWells(read(t, "wells.json"))
	if err != nil || len(wells) != 10 {
		t.Fatalf("wells %d, %v", len(wells), err)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings %v", warnings)
	}
	byID := map[string]Well{}
	for _, w := range wells {
		byID[w.ID] = w
	}
	if w := byID["3132019GW15010311"]; w.Address[:len("花蓮縣")] != "花蓮縣" {
		t.Errorf("postcode not trimmed: %q", w.Address)
	}
	if w := byID["3132014GW070215T1"]; w.IsActive {
		t.Errorf("disused well marked active: %+v", w)
	}
	if w := byID["3132015GW09050321"]; !w.IsActive || w.Zone != "濁水溪沖積扇" || w.DepthM == nil {
		t.Errorf("土庫(2) %+v", w)
	}
}

func TestParseLevels(t *testing.T) {
	rs, warnings, err := ParseLevels(read(t, "levels.json"))
	if err != nil || len(rs) != 30 {
		t.Fatalf("readings %d, %v", len(rs), err)
	}
	if len(warnings) != 1 {
		t.Errorf("warnings %v", warnings)
	}
	daily := DailyMedians(rs)
	if len(daily) != 6 {
		t.Fatalf("daily %+v", daily)
	}
	for _, d := range daily {
		if d.WellID == "3132015GW09050321" && (d.LevelM != 4.42 || d.Count != 5 || d.Name != "土庫(2)") {
			t.Errorf("土庫(2) %+v", d)
		}
		if d.Date != time.Date(2026, 12, 2, 0, 0, 0, 0, pipeline.Taipei) {
			t.Errorf("date %v", d.Date)
		}
	}
}

func TestMedian(t *testing.T) {
	if m := median([]float64{3, 1, 2}); m != 2 {
		t.Errorf("odd %v", m)
	}
	if m := median([]float64{4, 1, 2, 3}); m != 2.5 {
		t.Errorf("even %v", m)
	}
}

func TestParseGNSS(t *testing.T) {
	obs, warnings, err := ParseGNSS(read(t, "gnss.json"))
	if err != nil || len(obs) != 68 || len(warnings) != 0 {
		t.Fatalf("obs %d, %v, %v", len(obs), warnings, err)
	}
	years, warnings := YearlyHeights(obs)
	if len(years) != 6 {
		t.Fatalf("years %+v", years)
	}
	if len(warnings) != 1 {
		t.Errorf("warnings %v", warnings)
	}
	rated := 0
	for _, y := range years {
		if y.RateCM == nil {
			continue
		}
		rated++
		if y.StationID != "A130600LSTKJS" || y.Year != 2025 || *y.RateCM >= 0 {
			t.Errorf("rate %+v %v", y, *y.RateCM)
		}
	}
	if rated != 1 {
		t.Errorf("rated %d", rated)
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/wells": "testdata/wells.json", "/levels": "testdata/levels.json", "/gnss": "testdata/gnss.json",
	})
	env := srv.Env(db, time.Date(2026, 12, 2, 8, 20, 0, 0, pipeline.Taipei))
	ctx := context.Background()

	wp := &WellPipeline{URL: srv.URL + "/wells"}
	res, err := wp.Run(ctx, env)
	if err != nil || res.RowsInserted != 10 {
		t.Fatalf("wells %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.groundwater_well WHERE county_code IS NULL`); n != 0 {
		t.Errorf("wells without a county = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.groundwater_well WHERE well_id = '3132017GW13160111' AND county_code = '10013'`); n != 1 {
		t.Error("水底寮(1) should be in 屏東縣 by its address")
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.groundwater_well WHERE well_id = '3132015GW09040222' AND county_code = '10009'`); n != 1 {
		t.Error("九隆(2) should fall back to 雲林縣")
	}
	if res, err := wp.Run(ctx, env); err != nil || res.RowsInserted != 0 {
		t.Errorf("second well run %+v, %v", res, err)
	}

	if _, err := db.Exec(`INSERT INTO data.groundwater_level_daily (well_id, date, level_m, readings) VALUES ('3132011GW02050311', '2024-01-01', 1, 1)`); err != nil {
		t.Fatal(err)
	}
	lp := &LevelPipeline{URL: srv.URL + "/levels"}
	res, err = lp.Run(ctx, env)
	if err != nil || res.RowsInserted != 6 {
		t.Fatalf("levels %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.groundwater_level_daily`); n != 6 {
		t.Errorf("daily rows = %d, old row should be deleted", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.groundwater_well WHERE well_id = '3132015GW09050331' AND name = '土庫(3)'`); n != 1 {
		t.Error("unknown well should get a placeholder")
	}
	if res, err := lp.Run(ctx, env); err != nil || res.RowsInserted != 0 {
		t.Errorf("second level run %+v, %v", res, err)
	}

	late := srv.Env(db, time.Date(2026, 12, 6, 8, 20, 0, 0, pipeline.Taipei))
	if _, err := lp.Run(ctx, late); err == nil {
		t.Error("stale readings should fail the run")
	}

	sp := &SubsidencePipeline{URL: srv.URL + "/gnss"}
	res, err = sp.Run(ctx, env)
	if err != nil || res.RowsInserted != 6 {
		t.Fatalf("gnss %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.land_subsidence_gnss WHERE rate_cm IS NOT NULL AND county_code = '10009'`); n != 1 {
		t.Errorf("rated stations = %d", n)
	}
	if res, err := sp.Run(ctx, env); err != nil || res.RowsInserted != 6 {
		t.Errorf("second gnss run %+v, %v", res, err)
	}

	srv.Fail("/levels", http.StatusInternalServerError)
	if _, err := lp.Run(ctx, env); err == nil {
		t.Error("failed fetch should fail the run")
	}
}
