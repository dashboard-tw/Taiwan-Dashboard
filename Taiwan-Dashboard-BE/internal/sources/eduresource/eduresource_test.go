// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package eduresource

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseCram(t *testing.T) {
	list, err := ParseCram(read(t, "testdata/c69.json"))
	if err != nil || len(list) != 3 {
		t.Fatalf("counts %+v, %v", list, err)
	}
	if c := list[0]; c.County != "澎湖縣" || c.Category != "外語類" || c.Schools != 1 {
		t.Errorf("first %+v", c)
	}
	if c := list[1]; c.Category != "文理類" || c.Schools != 2 {
		t.Errorf("second %+v", c)
	}
	list, err = ParseCram(read(t, "testdata/c83.json"))
	if err != nil || len(list) != 1 || list[0].County != "連江縣" || list[0].Schools != 2 {
		t.Fatalf("leading blank lines %+v, %v", list, err)
	}
	if _, err := ParseCram([]byte("\r\n\r\n")); err == nil {
		t.Error("empty body should fail")
	}
}

func TestParseKindergartens(t *testing.T) {
	list, err := ParseKindergartens(read(t, "testdata/k1.csv"))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, c := range list {
		got[fmt.Sprintf("%d/%s/%s", c.SchoolYear, c.County, c.Operator)] = c.Kindergartens
	}
	want := map[string]int{
		"115/新北市/public": 2, "115/新北市/nonprofit": 1, "115/新北市/private": 2,
		"115/臺北市/public": 1, "115/臺北市/private": 2, "115/連江縣/public": 2, "114/新北市/public": 1,
	}
	if len(got) != len(want) {
		t.Fatalf("counts %+v", got)
	}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("%s = %d, want %d", k, got[k], n)
		}
	}
}

func TestRunCram(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/c69": "testdata/c69.json", "/c83": "testdata/c83.json"})
	env := srv.Env(db, time.Date(2026, 12, 2, 13, 17, 0, 0, pipeline.Taipei))
	p := &CramPipeline{URL: srv.URL + "/c%s", Cities: []string{"69", "83"}}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 4 || res.RowsFetched != 6 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(schools) FROM data.cram_school_county WHERE county_code = '10016'`); n != 4 {
		t.Errorf("Penghu schools = %d", n)
	}

	srv.Set("/c69", "testdata/c83.json")
	srv.Fail("/c83", http.StatusInternalServerError)
	if _, err := p.Run(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(schools) FROM data.cram_school_county WHERE county_code = '09007'`); n != 2 {
		t.Errorf("Lienchiang schools after a failed fetch = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.cram_school_county WHERE county_code = '10016'`); n != 3 {
		t.Errorf("Penghu rows after a failed fetch = %d", n)
	}

	srv.Fail("/c69", http.StatusInternalServerError)
	if _, err := p.Run(context.Background(), env); err == nil {
		t.Error("run with no county should fail")
	}
}

func TestRunKindergarten(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/k1": "testdata/k1.csv"})
	env := srv.Env(db, time.Date(2026, 12, 2, 13, 27, 0, 0, pipeline.Taipei))
	p := &KindergartenPipeline{URL: srv.URL + "/k1"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 7 || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT kindergartens FROM data.kindergarten_county
		WHERE school_year = 115 AND county_code = '63000' AND operator = 'private'`); n != 2 {
		t.Errorf("Taipei private kindergartens = %d", n)
	}
	res, err = p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}
}
