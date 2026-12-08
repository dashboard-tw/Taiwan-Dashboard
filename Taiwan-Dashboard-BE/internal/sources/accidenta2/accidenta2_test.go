// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package accidenta2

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
	return pipeline.NewCounties(map[string][]string{
		"63000": {"臺北市"}, "09007": {"連江縣"}, "10005": {"苗栗縣"}, "10018": {"新竹市"}, "10016": {"澎湖縣"},
	})
}

func TestParse(t *testing.T) {
	rc, err := OpenZip(read(t, "115_09.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	sep := time.Date(2026, 9, 1, 0, 0, 0, 0, pipeline.Taipei)
	m, err := Parse(rc, sep, testCounties())
	if err != nil {
		t.Fatal(err)
	}
	if m.National != (Totals{Accidents: 9, Injuries: 12}) || len(m.Unknown) != 0 || m.Other != 0 {
		t.Errorf("national %+v unknown %v other %d", m.National, m.Unknown, m.Other)
	}
	if got := m.County["63000"]; got == nil || *got != (Totals{Accidents: 4, Injuries: 6}) {
		t.Errorf("臺北市 %+v", got)
	}
	if got := m.County["10005"]; got == nil || got.Accidents != 1 {
		t.Errorf("國道事故要依地點算到苗栗縣 %+v", got)
	}
	if got := m.County["10018"]; got == nil || got.Accidents != 1 {
		t.Errorf("保二總隊事故要依地點算到新竹市 %+v", got)
	}
	if len(m.Cells) != 9 {
		t.Errorf("cells %d", len(m.Cells))
	}
	if got := m.Cells[Cell{"63000", 60782, 12524}]; got == nil || *got != (Totals{Accidents: 1, Injuries: 1}) {
		t.Errorf("八德路的格子 %+v", got)
	}
	if !m.LastDay.Equal(time.Date(2026, 9, 30, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("last day %v", m.LastDay)
	}

	rc2, _ := OpenZip(read(t, "115_09.zip"))
	defer rc2.Close()
	if _, err := Parse(rc2, sep.AddDate(0, 1, 0), testCounties()); err == nil {
		t.Error("a file without rows of its month must fail")
	}
	if _, err := Parse(strings.NewReader("發生日期,發生地點\n20260901,臺北市\n"), sep, testCounties()); err == nil {
		t.Error("missing columns must fail")
	}
	if _, err := OpenZip([]byte("not a zip")); err == nil {
		t.Error("bad zip must fail")
	}
}

const rateSQL = `WITH ms AS (
  SELECT n.month FROM data.accident_a2_national n
  WHERE n.last_day = (n.month + interval '1 month - 1 day')::date
  ORDER BY n.month DESC LIMIT 12),
d AS (
  SELECT a.county_code, sum(a.injuries) AS n FROM data.accident_a2_month a
  JOIN ms ON ms.month = a.month GROUP BY 1)
SELECT p.county_code, round(coalesce(d.n, 0) * 1e5 / p.population, 1) AS data
FROM data.population_year p
LEFT JOIN d ON d.county_code = p.county_code
WHERE p.year = (SELECT max(year) FROM data.population_year)
ORDER BY p.county_code`

const rateCountySQL = `WITH ms AS (
  SELECT n.month FROM data.accident_a2_national n
  WHERE n.last_day = (n.month + interval '1 month - 1 day')::date
  ORDER BY n.month DESC LIMIT 12),
r AS (
  SELECT p.county_code, coalesce(sum(a.injuries), 0) AS n, max(p.population) AS population
  FROM data.population_year p
  LEFT JOIN (data.accident_a2_month a JOIN ms ON ms.month = a.month) ON a.county_code = p.county_code
  WHERE p.year = (SELECT max(year) FROM data.population_year)
  GROUP BY p.county_code)
SELECT s.x_axis, s.data FROM (
  SELECT 1 AS k, c.name AS x_axis, round(r.n * 1e5 / r.population, 1) AS data
  FROM r JOIN ref.county c ON c.code = r.county_code WHERE r.county_code = :county
  UNION ALL
  SELECT 2, '全國', round(sum(r.n) * 1e5 / sum(r.population), 1) FROM r
) s
ORDER BY s.k`

const monthlySQL = `SELECT n.month::timestamp AT TIME ZONE 'Asia/Taipei' AS x_axis, s.y_axis, s.data
FROM data.accident_a2_national n,
LATERAL (VALUES ('事故件數', n.accidents), ('受傷人數', n.injuries)) AS s (y_axis, data)
WHERE n.last_day = (n.month + interval '1 month - 1 day')::date
  AND n.month >= (:from::timestamptz AT TIME ZONE 'Asia/Taipei')::date
  AND n.month < (:to::timestamptz AT TIME ZONE 'Asia/Taipei')::date
ORDER BY 1, 2`

const monthlyCountySQL = `SELECT a.month::timestamp AT TIME ZONE 'Asia/Taipei' AS x_axis, s.y_axis, s.data
FROM data.accident_a2_month a
JOIN data.accident_a2_national n ON n.month = a.month,
LATERAL (VALUES ('事故件數', a.accidents), ('受傷人數', a.injuries)) AS s (y_axis, data)
WHERE a.county_code = :county
  AND n.last_day = (n.month + interval '1 month - 1 day')::date
  AND a.month >= (:from::timestamptz AT TIME ZONE 'Asia/Taipei')::date
  AND a.month < (:to::timestamptz AT TIME ZONE 'Asia/Taipei')::date
ORDER BY 1, 2`

func TestRun(t *testing.T) {
	db := testdb.New(t)
	const prefix = "/api/v1/no-auth/resource/api/dataset/986931B3-0E46-4F94-BF52-A2911499301F/resource/"
	sepPath := prefix + "AF160B89-F60F-4829-B3C5-0DA1FB3BDC37/download"
	novPath := prefix + "B75F8FAD-ED7D-4FD4-A0BC-651EC003E3B5/download"
	srv := pipelinetest.NewServer(t, map[string]string{
		sepPath: "testdata/115_09.zip",
		novPath: "testdata/115_11.zip",
	})
	meta := strings.ReplaceAll(string(read(t, "dataset.json")), "https://opdadm.moi.gov.tw", srv.URL)
	metaFile := filepath.Join(t.TempDir(), "dataset.json")
	if err := os.WriteFile(metaFile, []byte(meta), 0o600); err != nil {
		t.Fatal(err)
	}
	srv.Set("/dataset/13139", metaFile)
	env := srv.Env(db, time.Date(2026, 12, 2, 2, 53, 0, 0, pipeline.Taipei))
	p := &Pipeline{Base: srv.URL + "/dataset/", Refresh: 1}
	ctx := context.Background()

	res, err := p.Run(ctx, env)
	if err != nil {
		t.Fatalf("run %+v, %v", res, err)
	}
	if res.RowsFetched != 12 || res.RowsInserted != 5+9+1+2+3+1 || len(res.Warnings) != 0 {
		t.Errorf("fetched %d inserted %d warnings %v", res.RowsFetched, res.RowsInserted, res.Warnings)
	}
	if got := res.LastObservedAt.Format(time.DateOnly); got != "2026-11-10" {
		t.Errorf("observed %s", got)
	}
	if n := pipelinetest.Count(t, db, `SELECT injuries FROM data.accident_a2_month WHERE month = '2026-09-01' AND county_code = '63000'`); n != 6 {
		t.Errorf("臺北市 9 月受傷 %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT accidents FROM data.accident_a2_national WHERE month = '2026-09-01'`); n != 9 {
		t.Errorf("全國 9 月件數 %d", n)
	}

	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.accident_a2_cell WHERE month = '2026-09-01' AND county_code = '63000'`); n != 4 {
		t.Errorf("臺北市 9 月格子 %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.accident_a2_cell WHERE month = '2026-09-01' AND town_code = '63000010'`); n != 2 {
		t.Errorf("松山區 9 月格子 %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.accident_a2_cell WHERE town_code IS NULL`); n != 0 {
		t.Errorf("沒有鄉鎮的格子 %d", n)
	}
	if _, err := db.ExecContext(ctx, `UPDATE data.accident_a2_national SET has_cells = false WHERE month = '2026-09-01'`); err != nil {
		t.Fatal(err)
	}
	if res, err = p.Run(ctx, env); err != nil || res.RowsFetched != 12 {
		t.Fatalf("months without cells must be fetched again %+v, %v", res, err)
	}

	srv.Fail(sepPath, 500)
	res, err = p.Run(ctx, env)
	if err != nil || res.RowsFetched != 3 {
		t.Fatalf("older months must not be fetched again %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.accident_a2_month`); n != 7 {
		t.Errorf("county rows after second run %d", n)
	}

	if _, err := db.ExecContext(ctx, `
		INSERT INTO data.population_year (year, county_code, households, population, male, female)
		VALUES (2025, '63000', 1100000, 2480000, 1180000, 1300000), (2025, '10016', 40000, 108000, 55000, 53000),
		       (2025, '09007', 6000, 14000, 8000, 6000)`); err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct{ name, cols, sql string }{
		{"rate national", "county_code,data", rateSQL},
		{"rate county", "x_axis,data", rateCountySQL},
		{"monthly national", "x_axis,y_axis,data", monthlySQL},
		{"monthly county", "x_axis,y_axis,data", monthlyCountySQL},
	} {
		s := strings.NewReplacer(":county", "'63000'", ":from", "'2024-11-01T00:00:00+08:00'", ":to", "'2026-12-31T00:00:00+08:00'").Replace(q.sql)
		rows, err := db.QueryContext(ctx, s)
		if err != nil {
			t.Fatalf("%s: %v", q.name, err)
		}
		cols, _ := rows.Columns()
		n := 0
		for rows.Next() {
			n++
		}
		rows.Close()
		if strings.Join(cols, ",") != q.cols || n == 0 {
			t.Errorf("%s: cols %v rows %d", q.name, cols, n)
		}
		t.Logf("%s: %d rows", q.name, n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM (`+strings.NewReplacer(":from", "'2024-11-01T00:00:00+08:00'", ":to", "'2026-12-31T00:00:00+08:00'").Replace(monthlySQL)+`) x`); n != 2 {
		t.Errorf("incomplete months must be left out of the trend: %d rows", n)
	}
}
