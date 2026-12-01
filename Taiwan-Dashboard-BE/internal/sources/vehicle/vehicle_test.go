// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package vehicle

import (
	"bytes"
	"context"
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
	"63000": {"臺北市"}, "65000": {"新北市"}, "09020": {"金門縣"}, "09007": {"連江縣"},
})

func TestCSVURL(t *testing.T) {
	b, err := os.ReadFile("testdata/meta.json")
	if err != nil {
		t.Fatal(err)
	}
	if u, err := CSVURL(b); err != nil || u != "{{BASE}}/vehicle.csv" {
		t.Errorf("CSVURL = %q, %v", u, err)
	}
	if _, err := CSVURL([]byte(`{"result":{"distribution":[{"resourceFormat":"PDF","resourceDownloadUrl":"x"}]}}`)); err == nil {
		t.Error("CSVURL accepted a dataset without CSV")
	}
}

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/vehicle.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Parse(b, testCounties)
	if err != nil || len(rows) != 5 {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
	if r := rows[0]; r[0] != 2024 || r[1] != "TW" || r[2] != int64(8605993) || r[3] != int64(7420160) || r[4] != int64(1185833) || r[5] != int64(14656084) {
		t.Errorf("total %v", r)
	}
	if r := rows[1]; r[1] != "63000" || r[5] != int64(928634) {
		t.Errorf("taipei %v", r)
	}
	if _, err := Parse([]byte("年,地區,汽車數合計\n2024,臺北市,1\n"), testCounties); err == nil {
		t.Error("Parse accepted a file with missing columns")
	}
	if _, err := Parse([]byte("年,地區,汽車數合計,小客車數,大客車/大小貨車數,機車數\n2024,臺北市,1,x,1,1\n"), testCounties); err == nil {
		t.Error("Parse accepted a bad number")
	}
}

func fixtureMeta(t *testing.T, base string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/meta.json")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "meta.json")
	if err := os.WriteFile(p, bytes.ReplaceAll(b, []byte("{{BASE}}"), []byte(base)), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/vehicle.csv": "testdata/vehicle.csv"})
	srv.Set("/api/6500", fixtureMeta(t, srv.URL))
	env := srv.Env(db, time.Date(2026, 12, 2, 8, 53, 0, 0, pipeline.Taipei))
	p := &Pipeline{Base: srv.URL + "/api/"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsInserted != 23 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2024, 12, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.vehicle_county v JOIN ref.county c ON c.code = v.area`); n != 22 {
		t.Errorf("county rows = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT motorcycles FROM data.vehicle_county WHERE area = 'TW'`); n != 14656084 {
		t.Errorf("national motorcycles = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(motorcycles) FROM data.vehicle_county WHERE area <> 'TW'`); n != 14656084 {
		t.Errorf("county motorcycles sum = %d", n)
	}

	if _, err := p.Run(context.Background(), env); err != nil {
		t.Errorf("second run: %v", err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.vehicle_county`); n != 23 {
		t.Errorf("rows after rerun = %d", n)
	}

	srv.Fail("/vehicle.csv", http.StatusInternalServerError)
	if _, err := p.Run(context.Background(), env); err == nil {
		t.Error("run with a failing download should fail")
	}
}
