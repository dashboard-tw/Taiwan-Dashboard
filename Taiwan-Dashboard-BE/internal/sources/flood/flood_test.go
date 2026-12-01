// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package flood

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

func TestParseBasic(t *testing.T) {
	b, err := os.ReadFile("testdata/basic.json")
	if err != nil {
		t.Fatal(err)
	}
	st, err := ParseBasic(b)
	if err != nil || len(st) != 4 {
		t.Fatalf("stations %+v, %v", st, err)
	}
	for id, s := range st {
		if s.Code == "" || s.Name == "" || s.Authority == "" || s.Lat == nil || s.Lon == nil {
			t.Errorf("%s %+v", id, s)
		}
	}
}

func TestParseLatest(t *testing.T) {
	b, err := os.ReadFile("testdata/latest.json")
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseLatest(b)
	if err != nil || len(list) != 5 {
		t.Fatalf("latest %+v, %v", list, err)
	}
	if l := list[0]; l.SensorID == "" || l.Depth != 12 || l.Observed.IsZero() {
		t.Errorf("first %+v", l)
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/latest": "testdata/latest.json", "/basic": "testdata/basic.json"})
	env := srv.Env(db, time.Date(2026, 12, 1, 22, 30, 0, 0, pipeline.Taipei))
	p := &Pipeline{LatestURL: srv.URL + "/latest", BasicURL: srv.URL + "/basic"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 3 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM ref.flood_sensor WHERE county_code IS NOT NULL`); n != 4 {
		t.Errorf("sensors with a county = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.flood_obs`); n != 1 {
		t.Errorf("flooded readings = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(flooded) FROM data.flood_county_history`); n != 1 {
		t.Errorf("flooded sensors in the county summary = %d", n)
	}

	srv.Fail("/basic", http.StatusInternalServerError)
	if _, err := p.Run(context.Background(), env); err != nil {
		t.Errorf("second run should reuse the sensor list: %v", err)
	}
}

func TestRunNeedsSensorList(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/latest": "testdata/latest.json"})
	srv.Fail("/basic", http.StatusInternalServerError)
	env := srv.Env(db, time.Date(2026, 12, 1, 22, 30, 0, 0, pipeline.Taipei))
	p := &Pipeline{LatestURL: srv.URL + "/latest", BasicURL: srv.URL + "/basic"}
	if _, err := p.Run(context.Background(), env); err == nil {
		t.Error("run without a sensor list should fail")
	}
}
