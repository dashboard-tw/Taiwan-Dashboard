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

func TestParseMigrationPage(t *testing.T) {
	b, err := os.ReadFile("testdata/migration.json")
	if err != nil {
		t.Fatal(err)
	}
	rows, pages, err := ParseMigrationPage(b)
	if err != nil || pages != 1 || len(rows) != 10 {
		t.Fatalf("rows %+v, pages %d, %v", rows, pages, err)
	}
	if r := rows[0]; r.Code != "65000" || r.In != 1 || r.Out != 7 || r.InWithin != 1 || r.OutWithin != 3 {
		t.Errorf("first %+v", r)
	}
	if rows, _, err := ParseMigrationPage([]byte(`{"responseCode":"OD-0102-S","responseMessage":"查無資料"}`)); err != nil || len(rows) != 0 {
		t.Errorf("unpublished month: %v, %v", rows, err)
	}
	if _, _, err := ParseMigrationPage([]byte(`{"responseCode":"OD-0101-S","totalPage":"1","responseData":[{"district_code":"65000010001","in_total_m":"x"}]}`)); err == nil {
		t.Error("bad number accepted")
	}
}

func TestMigrationRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/migration/11510": "testdata/migration.json"})
	ctx := context.Background()
	env := srv.Env(db, time.Date(2026, 11, 20, 17, 0, 0, 0, pipeline.Taipei))
	p := &MigrationPipeline{URL: srv.URL + "/migration/%d?page=%d"}
	res, err := p.Run(ctx, env)
	if err != nil || res.RowsInserted != 3 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if res, err := p.Run(ctx, env); err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}
	for code, want := range map[string][2]int{"65000": {6, 5}, "63000": {33, 21}, "09007": {19, 17}} {
		var in, out int
		if err := db.QueryRowContext(ctx, `SELECT moved_in, moved_out FROM data.migration_month WHERE month = '2026-10-01' AND county_code = $1`, code).Scan(&in, &out); err != nil || in != want[0] || out != want[1] {
			t.Errorf("%s: in %d out %d, %v", code, in, out, err)
		}
	}
}

func TestMigrationQueries(t *testing.T) {
	db := testdb.New(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `
		INSERT INTO data.migration_month (month, county_code, moved_in, moved_out)
		VALUES ('2026-09-01', '65000', 5000, 5100), ('2026-10-01', '65000', 4930, 5078),
		       ('2026-10-01', '63000', 3863, 3868), ('2026-10-01', '09007', 48, 62);
		INSERT INTO data.population_year (year, county_code, households, population, male, female)
		VALUES (2025, '65000', 1700000, 4000000, 1950000, 2050000),
		       (2025, '63000', 1000000, 2500000, 1200000, 1300000),
		       (2025, '09007', 6000, 14000, 8000, 6000)`); err != nil {
		t.Fatal(err)
	}
	queries := []string{
		`SELECT c.short_name AS x_axis, round(sum(m.moved_in - m.moved_out) * 1000.0 / max(p.population), 1) AS data
FROM data.migration_month m
JOIN data.population_year p ON p.county_code = m.county_code
  AND p.year = (SELECT max(year) FROM data.population_year)
JOIN ref.county c ON c.code = m.county_code
WHERE m.month > (SELECT max(month) FROM data.migration_month) - interval '12 months'
GROUP BY c.short_name
ORDER BY data DESC`,
		`SELECT m.month::timestamp AT TIME ZONE 'Asia/Taipei' AS x_axis, s.y_axis, sum(s.data) AS data
FROM data.migration_month m,
     LATERAL (VALUES ('遷入', m.moved_in), ('遷出', m.moved_out)) AS s (y_axis, data)
WHERE m.month >= (:from::timestamptz AT TIME ZONE 'Asia/Taipei')::date
  AND (:county::char(5) IS NULL OR m.county_code = :county)
GROUP BY 1, 2
ORDER BY 1, 2`,
	}
	for _, county := range []string{"NULL", "'65000'"} {
		for i, q := range queries {
			q = strings.NewReplacer(":from", "'2025-01-01T00:00:00+08:00'", ":county", county).Replace(q)
			rows, err := db.QueryContext(ctx, q)
			if err != nil {
				t.Fatalf("query %d: %v", i, err)
			}
			cols, _ := rows.Columns()
			n := 0
			for rows.Next() {
				n++
			}
			rows.Close()
			if n == 0 || cols[0] != "x_axis" || cols[len(cols)-1] != "data" {
				t.Errorf("query %d county %s: %d rows, columns %v", i, county, n, cols)
			}
		}
	}
}
