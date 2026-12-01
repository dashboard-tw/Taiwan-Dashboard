// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package solar

import (
	"context"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

var testCounties = pipeline.NewCounties(map[string][]string{
	"63000": {"臺北市"}, "65000": {"新北市"}, "66000": {"臺中市"}, "09007": {"連江縣"},
})

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/purchase.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, unknown, err := Parse(b, testCounties)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 36 {
		t.Fatalf("%d rows", len(rows))
	}
	if slices.Contains(unknown, "臺中縣") || slices.Contains(unknown, "連江縣") || !slices.Contains(unknown, "彰化縣") {
		t.Errorf("unknown %v", unknown)
	}
	if r := rows[0]; r.Year != 2025 || r.County != "63000" || r.Source != "solar" || r.Cases != 545 || r.CapacityKW != 83444.602 || r.KWh != 79552165 {
		t.Errorf("first %+v", r)
	}
	var tc, lj []Row
	for _, r := range rows {
		if r.County == "66000" && r.Year == 2014 {
			tc = append(tc, r)
		}
		if r.County == "09007" && r.Year == 2022 {
			lj = append(lj, r)
		}
	}
	if len(tc) != 3 || tc[0].CapacityKW != 23465 || tc[0].KWh != 28571218 || tc[1].Source != "wind" || tc[1].CapacityKW != 75900 {
		t.Errorf("taichung 2014 %+v", tc)
	}
	if len(lj) != 3 || lj[0].KWh != 67482 {
		t.Errorf("lienchiang 2022 %+v", lj)
	}
	if _, _, err := Parse([]byte("年度,縣市,太陽光電件數\n114,臺北市,1\n"), testCounties); err == nil {
		t.Error("Parse accepted a file with missing columns")
	}
	bad := "年度,縣市,風力件數,風力躉購容量(KW),風力本年累計購電度數(度),太陽光電件數,太陽光電躉購容量(KW),太陽光電本年累計購電度數(度),其他(含水力)件數,其他(含水力)躉購容量(KW),其他(含水力)本年累計購電度數(度)\n114,臺北市,0,0,0,1,abc,1,0,0,0\n"
	if _, _, err := Parse([]byte(bad), testCounties); err == nil {
		t.Error("Parse accepted a bad number")
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/p.csv": "testdata/purchase.csv"})
	env := srv.Env(db, time.Date(2026, 12, 2, 13, 47, 0, 0, pipeline.Taipei))
	p := &Pipeline{URL: srv.URL + "/p.csv"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 144 || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2025, 12, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(DISTINCT county_code) FROM data.renewable_county WHERE year = 2025`); n != 22 {
		t.Errorf("2025 counties = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT round(sum(capacity_kw))::int FROM data.renewable_county WHERE year = 2025 AND source = 'solar'`); n != 14504285 {
		t.Errorf("2025 solar kW = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT purchased_kwh FROM data.renewable_county WHERE year = 2025 AND county_code = '10007' AND source = 'wind'`); n != 6099369025 {
		t.Errorf("changhua wind kWh = %d", n)
	}

	res, err = p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}

	srv.Fail("/p.csv", http.StatusInternalServerError)
	if _, err := p.Run(context.Background(), env); err == nil {
		t.Error("run with a failing download should fail")
	}
}
