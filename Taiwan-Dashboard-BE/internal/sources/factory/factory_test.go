// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package factory

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

var testCounties = pipeline.NewCounties(map[string][]string{
	"63000": {"臺北市", "台北市"}, "65000": {"新北市"}, "66000": {"臺中市", "台中市"},
	"68000": {"桃園市", "桃園"}, "10007": {"彰化縣"}, "10014": {"臺東縣", "台東縣"},
})

func TestFirstIndustry(t *testing.T) {
	for _, c := range []struct{ in, code, name string }{
		{"29機械設備製造業、27電腦、電子產品及光學製品製造業  ", "29", "機械設備製造業"},
		{"27電腦、電子產品及光學製品製造業  ", "27", "電腦、電子產品及光學製品製造業"},
		{"15紙漿、紙及紙製品製造業", "15", "紙漿、紙及紙製品製造業"},
		{" 08食品製造業", "08", "食品製造業"},
	} {
		code, name, ok := FirstIndustry(c.in)
		if !ok || code != c.code || name != c.name {
			t.Errorf("%q = %q %q %v", c.in, code, name, ok)
		}
	}
	if _, _, ok := FirstIndustry("食品製造業"); ok {
		t.Error("accepted an industry without a code")
	}
}

func TestRegistryMonth(t *testing.T) {
	if m, ok := RegistryMonth("11510.csv"); !ok || m != "2026-10-01" {
		t.Errorf("11510.csv = %q %v", m, ok)
	}
	for _, s := range []string{"11513.csv", "生產中工廠清冊.csv", "11510.xls"} {
		if _, ok := RegistryMonth(s); ok {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestRegistryZipURL(t *testing.T) {
	u, err := RegistryZipURL([]byte("\ufeff序號,年份,名稱,檔案格式,下載連結\n1,113,登記工廠名錄,ZIP,https://example.test/a.zip\n"))
	if err != nil || u != "https://example.test/a.zip" {
		t.Errorf("%q %v", u, err)
	}
	if _, err := RegistryZipURL([]byte("序號,年份,名稱,檔案格式,下載連結\n1,113,登記工廠名錄,CSV,https://example.test/a.csv\n")); err == nil {
		t.Error("accepted an index without a zip")
	}
}

func TestParseRegistry(t *testing.T) {
	b, err := os.ReadFile("testdata/registry.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, skipped, err := ParseRegistry(b, testCounties)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	total := 0
	for _, r := range rows {
		got[r.County+"/"+r.Code] = r.Count
		total += r.Count
		if r.Name == "" {
			t.Errorf("no name %+v", r)
		}
	}
	if total != 13 || skipped != 16 {
		t.Errorf("total %d skipped %d", total, skipped)
	}
	if got["66000/29"] != 2 || got["66000/25"] != 1 || got["68000/29"] != 1 || got["68000/26"] != 1 || got["65000/24"] != 1 || got["65000/26"] != 1 {
		t.Errorf("counts %v", got)
	}
	if _, _, err := ParseRegistry([]byte("工廠名稱,工廠地址\nx,y\n"), testCounties); err == nil {
		t.Error("accepted a file with missing columns")
	}
}

func TestParseOperating(t *testing.T) {
	b, err := os.ReadFile("testdata/g_city.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseOperating(b, testCounties)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, r := range rows {
		got[fmt.Sprintf("%s/%d", r.County, r.Year)] = r.Factories
	}
	if len(rows) != 12 || got["66000/2024"] != 18809 || got["66000/2023"] != 18716 || got["10014/2024"] != 202 || got["63000/2023"] != 875 {
		t.Errorf("%d rows %v", len(rows), got)
	}
	if _, err := ParseOperating([]byte("統計項目,縣市代碼\n"), testCounties); err == nil {
		t.Error("accepted a file with missing columns")
	}
}

func TestRegistryRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/f.zip": "testdata/registry.zip"})
	index := filepath.Join(t.TempDir(), "index.csv")
	if err := os.WriteFile(index, []byte("序號,年份,名稱,檔案格式,下載連結\r\n1,113,登記工廠名錄,ZIP,"+srv.URL+"/f.zip\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv.Set("/index.csv", index)
	env := srv.Env(db, time.Date(2026, 12, 2, 15, 3, 0, 0, pipeline.Taipei))
	p := &RegistryPipeline{IndexURL: srv.URL + "/index.csv"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsFetched != 29 || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2026, 10, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(DISTINCT county_code) FROM data.factory_industry_county`); n != 22 {
		t.Errorf("counties = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(factories) FROM data.factory_industry_county WHERE month = '2026-10-01'`); n != 29 {
		t.Errorf("factories = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(factories) FROM data.factory_industry_county WHERE county_code = '68000'`); n != 2 {
		t.Errorf("taoyuan = %d", n)
	}
	first := res.RowsInserted

	res, err = p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != first {
		t.Errorf("second run %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(factories) FROM data.factory_industry_county`); n != 29 {
		t.Errorf("second run doubled the snapshot: %d", n)
	}

	srv.Fail("/f.zip", http.StatusInternalServerError)
	if _, err := p.Run(context.Background(), env); err == nil {
		t.Error("run with a failing download should fail")
	}
}

func TestOperatingRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/g.csv": "testdata/g_city.csv"})
	env := srv.Env(db, time.Date(2026, 12, 2, 15, 13, 0, 0, pipeline.Taipei))
	p := &OperatingPipeline{URL: srv.URL + "/g.csv"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 44 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2024, 12, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(factories) FROM data.factory_operating_county WHERE year = 2024`); n != 93564 {
		t.Errorf("2024 total = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT factories FROM data.factory_operating_county WHERE year = 2024 AND county_code = '10007'`); n != 12619 {
		t.Errorf("changhua = %d", n)
	}

	res, err = p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}

	srv.Fail("/g.csv", http.StatusInternalServerError)
	if _, err := p.Run(context.Background(), env); err == nil {
		t.Error("run with a failing download should fail")
	}
}
