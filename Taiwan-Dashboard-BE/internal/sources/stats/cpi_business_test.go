// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestCPIClass(t *testing.T) {
	cases := []struct {
		in    string
		name  string
		level int
	}{
		{"總指數(指數基期：民國110年=100)", "總指數", 0},
		{"一.食物類(指數基期：民國110年=100)", "食物類", 1},
		{"17.外食費(指數基期：民國110年=100)", "外食費", 2},
		{"(3)葉菜(指數基期：民國110年=100)", "葉菜", 3},
		{"不明", "", -1},
	}
	for _, c := range cases {
		if n, lv := CPIClass(c.in); n != c.name || lv != c.level {
			t.Errorf("%s = %s %d", c.in, n, lv)
		}
	}
}

func TestParseCPIItems(t *testing.T) {
	b, err := os.ReadFile("testdata/cpi.xml")
	if err != nil {
		t.Fatal(err)
	}
	rows, latest, err := ParseCPIItems(b, cpiSince)
	if err != nil {
		t.Fatal(err)
	}
	if latest != "2026-10-01" || len(rows) != 26 {
		t.Fatalf("latest %s, rows %d", latest, len(rows))
	}
	got := map[string][]any{}
	for _, r := range rows {
		if r[0] == "2026-10-01" {
			got[r[1].(string)] = r
		}
	}
	leaf := got["葉菜"]
	if leaf == nil || leaf[2] != 3 || leaf[3] != "蔬菜" || leaf[5] != 127.41 || leaf[6] != -6.02 {
		t.Errorf("葉菜 %v", leaf)
	}
	if r := got["蔬菜"]; r == nil || r[2] != 2 || r[3] != "食物類" {
		t.Errorf("蔬菜 %v", r)
	}
	if r := got["米類及其製品"]; r == nil || r[3] != "穀類及其製品" {
		t.Errorf("米類 %v", r)
	}
	if r := got["總指數"]; r == nil || r[2] != 0 || r[3] != nil {
		t.Errorf("總指數 %v", r)
	}
	if r := got["雜項類"]; r == nil || r[3] != "總指數" {
		t.Errorf("雜項類 %v", r)
	}
}

func businessCounties() *pipeline.Counties {
	return pipeline.NewCounties(map[string][]string{
		"63000": {"臺北市"}, "65000": {"新北市"}, "66000": {"臺中市"}, "67000": {"臺南市"}, "64000": {"高雄市"}, "68000": {"桃園市"},
		"10017": {"基隆市"}, "10018": {"新竹市"}, "10020": {"嘉義市"}, "10002": {"宜蘭縣"}, "10004": {"新竹縣"}, "10005": {"苗栗縣"},
		"10007": {"彰化縣"}, "10008": {"南投縣"}, "10009": {"雲林縣"}, "10010": {"嘉義縣"}, "10013": {"屏東縣"}, "10014": {"臺東縣"},
		"10015": {"花蓮縣"}, "10016": {"澎湖縣"}, "09020": {"金門縣"}, "09007": {"連江縣"},
	})
}

func TestParseBusiness(t *testing.T) {
	c := businessCounties()
	b, err := os.ReadFile("testdata/business_count.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseBusinessCount(b, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 66 {
		t.Fatalf("count rows %d", len(rows))
	}
	find := func(rows [][]any, y int, area string) []any {
		for _, r := range rows {
			if r[0] == y && r[1] == area {
				return r
			}
		}
		return nil
	}
	if r := find(rows, 2010, "66000"); r == nil || r[2] != 77300.0+90205 {
		t.Errorf("2010 臺中 %v", r)
	}
	if r := find(rows, 2010, "63000"); r == nil || r[2] != 217449.0 {
		t.Errorf("2010 臺北 %v", r)
	}
	if r := find(rows, 2025, "63000"); r == nil || r[2] != 276699.0 {
		t.Errorf("2025 臺北 %v", r)
	}

	b, err = os.ReadFile("testdata/business_tax.csv")
	if err != nil {
		t.Fatal(err)
	}
	tax, err := ParseBusinessTax(b, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(tax) != 46 {
		t.Fatalf("tax rows %d", len(tax))
	}
	if r := find(tax, 2010, "TW"); r == nil || r[2] != 807134.0 || len(r) != 10 {
		t.Errorf("2010 合計 %v", r)
	}
	if r := find(tax, 2010, "65000"); r == nil || r[2] != 147444.0 {
		t.Errorf("2010 臺北縣 %v", r)
	}
	if r := find(tax, 2025, "68000"); r == nil || r[2] != 112361.0 {
		t.Errorf("2025 桃園 %v", r)
	}
}

func datasetFixture(t *testing.T, dir, name, url string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	body := `{"success":true,"result":{"distribution":[{"resourceFormat":"CSV","resourceDownloadUrl":"` + url + `","resourceDescription":"x"}]}}`
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunCPIAndBusiness(t *testing.T) {
	db := testdb.New(t)
	dir := t.TempDir()
	srv := pipelinetest.NewServer(t, map[string]string{
		"/cpi.xml":   "testdata/cpi.xml",
		"/count.csv": "testdata/business_count.csv",
		"/tax.csv":   "testdata/business_tax.csv",
	})
	srv.Set("/dataset/8694", datasetFixture(t, dir, "8694.json", srv.URL+"/count.csv"))
	srv.Set("/dataset/8355", datasetFixture(t, dir, "8355.json", srv.URL+"/tax.csv"))
	env := srv.Env(db, time.Date(2026, 12, 2, 11, 47, 0, 0, pipeline.Taipei))
	ctx := context.Background()

	res, err := (&CPIItemPipeline{URL: srv.URL + "/cpi.xml"}).Run(ctx, env)
	if err != nil || res.RowsInserted != 26 {
		t.Fatalf("cpi %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2026, 10, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("cpi observed %v", res.LastObservedAt)
	}
	res, err = (&BusinessCountPipeline{Base: srv.URL + "/dataset/"}).Run(ctx, env)
	if err != nil || res.RowsInserted != 66 {
		t.Fatalf("business_count %+v, %v", res, err)
	}
	res, err = (&BusinessTaxPipeline{Base: srv.URL + "/dataset/"}).Run(ctx, env)
	if err != nil || res.RowsInserted != 46 {
		t.Fatalf("business_tax %+v, %v", res, err)
	}
}
