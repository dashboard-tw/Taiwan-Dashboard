// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package population

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParseIndigenous(t *testing.T) {
	b, err := os.ReadFile("testdata/indigenous.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, warnings, err := ParseIndigenous(b)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("rows=%d warnings=%v err=%v", len(rows), warnings, err)
	}
	oct := time.Date(2026, 10, 1, 0, 0, 0, 0, pipeline.Taipei)
	got := map[string]int{}
	for _, r := range rows {
		if r.Area == "合計" {
			t.Fatal("合計 must be skipped")
		}
		if r.Month.Equal(oct) {
			got[r.Area+"/"+r.Tribe] = r.Population
			got[r.Area] += r.Population
		}
	}
	for k, want := range map[string]int{"新北市": 66847, "新北市/阿美族": 37827, "新北市/" + UnreportedTribe: 1519, "嘉義市": 1563, "花蓮縣/阿美族": 53629} {
		if got[k] != want {
			t.Errorf("%s = %d, want %d", k, got[k], want)
		}
	}
	if _, _, err := ParseIndigenous([]byte("Seq,DateListed,區域別\n")); err == nil {
		t.Error("changed header must fail")
	}
}

const indigenousShareSQL = `SELECT i.county_code, round(100.0 * sum(i.population) / max(p.population), 2) AS data
FROM data.indigenous_population i
JOIN data.population_year p ON p.county_code = i.county_code
  AND p.year = (SELECT max(year) FROM data.population_year)
WHERE i.month = (SELECT max(month) FROM data.indigenous_population)
GROUP BY i.county_code
ORDER BY i.county_code`

const indigenousTribeSQL = `SELECT i.tribe AS x_axis, sum(i.population) AS data
FROM data.indigenous_population i
WHERE i.month = (SELECT max(month) FROM data.indigenous_population) AND i.tribe <> '尚未申報'
GROUP BY i.tribe
ORDER BY data DESC, x_axis`

const indigenousTribeCountySQL = `SELECT i.tribe AS x_axis, i.population AS data
FROM data.indigenous_population i
WHERE i.county_code = :county AND i.tribe <> '尚未申報' AND i.population > 0
  AND i.month = (SELECT max(month) FROM data.indigenous_population)
ORDER BY data DESC, x_axis`

func TestIndigenousRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/dump": "testdata/indigenous.csv"})
	ctx := context.Background()
	env := srv.Env(db, time.Date(2026, 12, 2, 10, 0, 0, 0, pipeline.Taipei))
	p := &IndigenousPipeline{URL: srv.URL + "/dump"}
	res, err := p.Run(ctx, env)
	if err != nil || res.RowsInserted != 2*4*17 || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if res, err := p.Run(ctx, env); err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(population)::int FROM data.indigenous_population WHERE month = '2026-10-01' AND county_code = '10020'`); n != 1563 {
		t.Errorf("Chiayi City %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(DISTINCT county_code) FROM data.indigenous_population`); n != 4 {
		t.Errorf("counties %d", n)
	}

	if _, err := db.ExecContext(ctx, `
		INSERT INTO data.population_year (year, county_code, households, population, male, female)
		VALUES (2025, '65000', 1700000, 4050000, 1950000, 2100000), (2025, '10015', 130000, 315000, 160000, 155000),
		       (2025, '10020', 100000, 262000, 128000, 134000), (2025, '67000', 700000, 1850000, 910000, 940000)`); err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct{ name, cols, sql string }{
		{"share national", "county_code,data", indigenousShareSQL},
		{"tribe national", "x_axis,data", indigenousTribeSQL},
		{"tribe county", "x_axis,data", indigenousTribeCountySQL},
	} {
		rows, err := db.QueryContext(ctx, strings.ReplaceAll(q.sql, ":county", "'10015'"))
		if err != nil {
			t.Errorf("%s: %v", q.name, err)
			continue
		}
		cols, _ := rows.Columns()
		n := 0
		for rows.Next() {
			n++
		}
		rows.Close()
		if n == 0 || strings.Join(cols, ",") != q.cols {
			t.Errorf("%s: %d rows, columns %v", q.name, n, cols)
		}
	}
}
