// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package ltcstat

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

func testCounties() *pipeline.Counties {
	return pipeline.NewCounties(map[string][]string{
		"63000": {"臺北市", "台北市"},
		"09007": {"連江縣"},
	})
}

func TestElderHomePeriod(t *testing.T) {
	got, ok := ElderHomePeriod("https://example/sfaa/8572/115%E4%B8%8B%E5%8D%8A%E5%B9%B4%E9%80%A3%E6%B1%9F%E7%B8%A3%E8%80%81%E4%BA%BA%E7%A6%8F%E5%88%A9%E6%A9%9F%E6%A7%8B%E5%90%8D%E5%86%8A(%E6%88%AA%E8%87%B3115%E5%B9%B46%E6%9C%88).csv")
	if !ok || got != "2026-06-30" {
		t.Errorf("period %q %v", got, ok)
	}
	if got, ok := ElderHomePeriod("截至114年12月.csv"); !ok || got != "2025-12-31" {
		t.Errorf("period %q %v", got, ok)
	}
	if _, ok := ElderHomePeriod("名冊.csv"); ok {
		t.Error("no period expected")
	}
}

func TestParseElderHome(t *testing.T) {
	b, err := os.ReadFile("testdata/taipei.csv")
	if err != nil {
		t.Fatal(err)
	}
	area, e, err := ParseElderHome(b, testCounties(), "臺北市")
	if err != nil {
		t.Fatal(err)
	}
	want := ElderHome{Homes: 5, Beds: 1736, LTC: 256, Nursing: 547, Tube: 0, Dementia: 0, Settle: 933, Residents: 1123}
	if area != "63000" || e != want {
		t.Errorf("taipei %s %+v", area, e)
	}
	b, err = os.ReadFile("testdata/lienchiang.csv")
	if err != nil {
		t.Fatal(err)
	}
	area, e, err = ParseElderHome(b, testCounties(), "")
	if err != nil || area != "09007" || e.Beds != 46 || e.Residents != 25 {
		t.Errorf("lienchiang %s %+v %v", area, e, err)
	}
	if _, _, err := ParseElderHome([]byte("機構名稱,區域別\nx,臺北市\n"), testCounties(), "臺北市"); err == nil {
		t.Error("missing columns should fail")
	}
}

func TestParseHistory(t *testing.T) {
	b, err := os.ReadFile("testdata/history.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseHistory(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 8 {
		t.Fatalf("rows %d", len(rows))
	}
	if r := rows[7]; r[0] != "2022-12-31" || r[2] != 1067 || r[3] != 60925 || r[4] != 50615 {
		t.Errorf("111 %v", r)
	}
}

func fixture(t *testing.T, dir, name string, dists ...[2]string) string {
	t.Helper()
	type d struct {
		Format string `json:"resourceFormat"`
		URL    string `json:"resourceDownloadUrl"`
		Desc   string `json:"resourceDescription"`
	}
	var list []d
	for _, x := range dists {
		list = append(list, d{"CSV", x[0], x[1]})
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
		"/a/115下半年臺北市老人福利機構名冊(截至115年6月).csv": "testdata/taipei.csv",
		"/a/115下半年連江縣老人福利機構名冊(截至115年6月).csv": "testdata/lienchiang.csv",
		"/h.csv": "testdata/history.csv",
	})
	srv.Set("/dataset/8572", fixture(t, dir, "8572.json",
		[2]string{srv.URL + "/a/115%E4%B8%8B%E5%8D%8A%E5%B9%B4%E8%87%BA%E5%8C%97%E5%B8%82%E8%80%81%E4%BA%BA%E7%A6%8F%E5%88%A9%E6%A9%9F%E6%A7%8B%E5%90%8D%E5%86%8A(%E6%88%AA%E8%87%B3115%E5%B9%B46%E6%9C%88).csv", "臺北市"},
		[2]string{srv.URL + "/a/115%E4%B8%8B%E5%8D%8A%E5%B9%B4%E9%80%A3%E6%B1%9F%E7%B8%A3%E8%80%81%E4%BA%BA%E7%A6%8F%E5%88%A9%E6%A9%9F%E6%A7%8B%E5%90%8D%E5%86%8A(%E6%88%AA%E8%87%B3115%E5%B9%B46%E6%9C%88).csv", "連江縣"}))
	srv.Set("/dataset/161626", fixture(t, dir, "161626.json", [2]string{srv.URL + "/h.csv", "x"}))
	env := srv.Env(db, time.Date(2026, 12, 2, 16, 13, 0, 0, pipeline.Taipei))
	ctx := context.Background()

	res, err := (&HistoryPipeline{Base: srv.URL + "/dataset/"}).Run(ctx, env)
	if err != nil || res.RowsInserted != 8 {
		t.Fatalf("history %+v, %v", res, err)
	}
	res, err = (&ElderHomePipeline{Base: srv.URL + "/dataset/"}).Run(ctx, env)
	if err != nil || res.RowsInserted != 2 {
		t.Fatalf("elder home %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2026, 6, 30, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT residents FROM data.elder_home_county WHERE area = 'TW' AND period = '2026-06-30'`); n != 1148 {
		t.Errorf("TW residents %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT settle_beds FROM data.elder_home_county WHERE area = 'TW' AND period = '2026-06-30'`); n != 961 {
		t.Errorf("TW settle beds %d", n)
	}

	res, err = (&ElderHomePipeline{Base: srv.URL + "/dataset/"}).Run(ctx, env)
	if err != nil || res.RowsFetched != 0 || len(res.Warnings) != 1 {
		t.Fatalf("second run %+v, %v", res, err)
	}
	if _, err := (&HistoryPipeline{Base: srv.URL + "/dataset/"}).Run(ctx, env); err != nil {
		t.Fatal(err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.elder_home_county`); n != 11 {
		t.Errorf("rows %d", n)
	}
}
