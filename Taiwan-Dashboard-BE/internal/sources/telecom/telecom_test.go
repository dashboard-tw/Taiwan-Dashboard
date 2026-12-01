// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package telecom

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
	"63000": {"臺北市"}, "09007": {"連江縣"}, "10015": {"花蓮縣"},
})

func TestRocDate(t *testing.T) {
	for in, want := range map[string]string{"1151031": "2026-10-31", "1090229": "2020-02-29", "1100229": "", "115103": "", "1151301": ""} {
		got, ok := rocDate(in)
		if got != want || ok != (want != "") {
			t.Errorf("rocDate(%q) = %q, %v", in, got, ok)
		}
	}
}

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/county.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, unknown, err := Parse(b, testCounties)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 20 {
		t.Fatalf("%d rows", len(rows))
	}
	if !slices.Contains(unknown, "宜蘭縣") || slices.Contains(unknown, "臺北市") {
		t.Errorf("unknown %v", unknown)
	}
	var hualien []Row
	for _, r := range rows {
		if r.County == "10015" && r.Period == "2021-05-31" {
			hualien = append(hualien, r)
		}
	}
	if len(hualien) != 1 || hualien[0].Stations != 930 || hualien[0].Tech != "4G" || hualien[0].Operator != "中華電信股份有限公司" {
		t.Errorf("hualien 2021-05 %+v", hualien)
	}
	for _, bad := range []string{
		"縣市,統計期,業者名稱,類別\n臺北市,1151031,中華電信股份有限公司,5G\n",
		"縣市,統計期,業者名稱,類別,基地臺\n臺北市,115/10/31,中華電信股份有限公司,5G,1\n",
		"縣市,統計期,業者名稱,類別,基地臺\n臺北市,1151031,中華電信股份有限公司,6G,1\n",
		"縣市,統計期,業者名稱,類別,基地臺\n臺北市,1151031,中華電信股份有限公司,5G,abc\n",
	} {
		if _, _, err := Parse([]byte(bad), testCounties); err == nil {
			t.Errorf("Parse accepted %q", bad)
		}
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/c.csv": "testdata/county.csv"})
	env := srv.Env(db, time.Date(2026, 12, 2, 7, 23, 0, 0, pipeline.Taipei))
	p := &Pipeline{URL: srv.URL + "/c.csv"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 58 || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2026, 10, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(DISTINCT county_code) FROM data.telecom_base_station WHERE period = '2026-10-31' AND tech = '5G'`); n != 22 {
		t.Errorf("2026-10 counties = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT stations FROM data.telecom_base_station WHERE period = '2026-10-31' AND county_code = '10002' AND tech = '5G'`); n != 847 {
		t.Errorf("yilan 5G = %d", n)
	}

	res, err = p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}

	srv.Fail("/c.csv", http.StatusInternalServerError)
	if _, err := p.Run(context.Background(), env); err == nil {
		t.Error("run with a failing download should fail")
	}
}

func TestRunTooFewCounties(t *testing.T) {
	db := testdb.New(t)
	dir := t.TempDir()
	f := dir + "/few.csv"
	if err := os.WriteFile(f, []byte("縣市,統計期,業者名稱,類別,基地臺\n臺北市,1151031,中華電信股份有限公司,5G,1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := pipelinetest.NewServer(t, map[string]string{"/c.csv": f})
	env := srv.Env(db, time.Date(2026, 12, 2, 7, 23, 0, 0, pipeline.Taipei))
	p := &Pipeline{URL: srv.URL + "/c.csv"}
	if _, err := p.Run(context.Background(), env); err == nil {
		t.Error("run with one county should fail")
	}
}
