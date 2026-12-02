// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package laborins

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func testCounties() *pipeline.Counties {
	return pipeline.NewCounties(map[string][]string{"09007": {"連江縣", "馬祖"}, "10016": {"澎湖縣"}})
}

func TestParse(t *testing.T) {
	rows, unknown, err := Parse(read(t, "2025.csv"), testCounties())
	if err != nil || len(unknown) != 0 || len(rows) != 45 {
		t.Fatalf("rows=%d unknown=%v err=%v", len(rows), unknown, err)
	}
	var top Row
	for _, r := range rows {
		if r.County == "09007" && r.Sex == "M" && r.Grade == 45800 {
			top = r
		}
	}
	if top.Year != 2025 || top.Insured != 524 {
		t.Errorf("連江縣 45800 M %+v", top)
	}
	_, unknown, err = Parse([]byte("年度,地區別,月投保薪資等級,性別,投保人數\n2025,外島,11100,F,3\n2025,連江縣,11100,F,1\n2025,連江縣,11100,F,2\n"), testCounties())
	if err != nil || len(unknown) != 1 || unknown[0] != "外島" {
		t.Errorf("unknown=%v err=%v", unknown, err)
	}
	if _, _, err := Parse([]byte("年度,地區別,性別\n2025,連江縣,F\n"), testCounties()); err == nil {
		t.Error("missing columns must fail")
	}
}

var chartSQL = []string{
	`SELECT l.county_code, round(sum(l.wage_grade::numeric * l.insured) / sum(l.insured)) AS data
FROM data.labor_insurance l
WHERE l.year = (SELECT max(year) FROM data.labor_insurance)
GROUP BY l.county_code
ORDER BY l.county_code`,
	`SELECT CASE l.sex WHEN 'F' THEN '女性' WHEN 'M' THEN '男性' ELSE '全體' END AS x_axis, round(sum(l.wage_grade::numeric * l.insured) / sum(l.insured)) AS data
FROM data.labor_insurance l
WHERE l.year = (SELECT max(year) FROM data.labor_insurance) AND l.county_code = :county
GROUP BY ROLLUP (l.sex)
ORDER BY l.sex NULLS FIRST`,
	`SELECT make_date(l.year, 12, 31)::timestamp AT TIME ZONE 'Asia/Taipei' AS x_axis, CASE l.sex WHEN 'F' THEN '女性' ELSE '男性' END AS y_axis, sum(l.insured) AS data
FROM data.labor_insurance l
GROUP BY 1, 2
ORDER BY 1, 2`,
	`SELECT make_date(l.year, 12, 31)::timestamp AT TIME ZONE 'Asia/Taipei' AS x_axis, CASE l.sex WHEN 'F' THEN '女性' ELSE '男性' END AS y_axis, sum(l.insured) AS data
FROM data.labor_insurance l
WHERE l.county_code = :county
GROUP BY 1, 2
ORDER BY 1, 2`,
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/download/A17000000J-030232-2UH": "testdata/2024.csv",
		"/download/A17000000J-030232-9dv": "testdata/2025.csv",
	})
	meta := strings.ReplaceAll(string(read(t, "dataset.json")), "https://apiservice.mol.gov.tw/OdService", srv.URL)
	metaFile := filepath.Join(t.TempDir(), "dataset.json")
	if err := os.WriteFile(metaFile, []byte(meta), 0o600); err != nil {
		t.Fatal(err)
	}
	srv.Set("/dataset/119861", metaFile)
	env := srv.Env(db, time.Date(2026, 12, 2, 13, 0, 0, 0, pipeline.Taipei))
	p := &Pipeline{Base: srv.URL + "/dataset/"}
	ctx := context.Background()

	res, err := p.Run(ctx, env)
	if err != nil {
		t.Fatalf("run %+v, %v", res, err)
	}
	if res.RowsInserted != 40+45 || len(res.Warnings) != 0 {
		t.Errorf("inserted %d warnings %v", res.RowsInserted, res.Warnings)
	}
	if got := res.LastObservedAt.Format("2006-01-02"); got != "2025-12-31" {
		t.Errorf("observed %s", got)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.labor_insurance WHERE year = 2025 AND county_code = '09007' AND sex = 'M' AND wage_grade = 45800 AND insured = 524`); n != 1 {
		t.Errorf("連江縣 top grade rows = %d", n)
	}

	srv.Fail("/download/A17000000J-030232-2UH", 500)
	res, err = p.Run(ctx, env)
	if err != nil || res.RowsFetched != 45 {
		t.Fatalf("earlier years must not be fetched again %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.labor_insurance`); n != 85 {
		t.Errorf("rows after second run = %d", n)
	}

	for i, q := range chartSQL {
		q = strings.ReplaceAll(q, ":county", "'09007'")
		rows, err := db.QueryContext(ctx, q)
		if err != nil {
			t.Fatalf("chart sql %d: %v", i, err)
		}
		cols, _ := rows.Columns()
		n := 0
		for rows.Next() {
			n++
		}
		rows.Close()
		if n == 0 {
			t.Errorf("chart sql %d returned no rows", i)
		}
		t.Logf("chart sql %d: %d rows, columns %v", i, n, cols)
	}
}
