// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package agridisaster

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

var seedQueries = []struct{ name, cols, sql string }{
	{"agri-disaster-by-county national", "county_code,data", `SELECT d.county_code, round(sum(d.value_k) / 1e5, 2) AS data
FROM data.agri_disaster_crop d
WHERE d.year = (SELECT max(year) FROM data.agri_disaster_crop)
GROUP BY d.county_code
ORDER BY d.county_code`},
	{"agri-disaster-by-county county", "x_axis,data", `SELECT d.disaster AS x_axis, round(sum(d.value_k) / 1e5, 2) AS data
FROM data.agri_disaster_crop d
WHERE d.county_code = :county AND d.year = (SELECT max(year) FROM data.agri_disaster_crop)
GROUP BY d.disaster
ORDER BY data DESC, x_axis
LIMIT 15`},
	{"agri-disaster-by-kind national", "x_axis,y_axis,data", `WITH s AS (
  SELECT year, kind, sum(value_k) AS v FROM data.agri_disaster_crop GROUP BY year, kind
), y AS (SELECT DISTINCT year FROM s), k AS (SELECT DISTINCT kind FROM s)
SELECT y.year || ' 年' AS x_axis, k.kind AS y_axis, round(coalesce(s.v, 0) / 1e5, 2) AS data
FROM y CROSS JOIN k
LEFT JOIN s ON s.year = y.year AND s.kind = k.kind
ORDER BY y.year, array_position(ARRAY['颱風', '豪雨', '寒害', '乾旱', '高溫', '強風', '冰雹', '地震', '其他'], k.kind)`},
	{"agri-disaster-by-kind county", "x_axis,y_axis,data", `WITH s AS (
  SELECT year, kind, sum(value_k) AS v FROM data.agri_disaster_crop WHERE county_code = :county GROUP BY year, kind
), y AS (SELECT DISTINCT year FROM data.agri_disaster_crop), k AS (SELECT DISTINCT kind FROM s)
SELECT y.year || ' 年' AS x_axis, k.kind AS y_axis, round(coalesce(s.v, 0) / 1e5, 2) AS data
FROM y CROSS JOIN k
LEFT JOIN s ON s.year = y.year AND s.kind = k.kind
ORDER BY y.year, array_position(ARRAY['颱風', '豪雨', '寒害', '乾旱', '高溫', '強風', '冰雹', '地震', '其他'], k.kind)`},
	{"agri-disaster-latest national", "x_axis,data", `SELECT d.year || ' 年｜' || d.disaster
       || E'\n' || '損失 ' || CASE WHEN sum(d.value_k) >= 1e5 THEN to_char(round(sum(d.value_k) / 1e5, 1), 'FM999,990.0') || ' 億元'
                              ELSE to_char(round(sum(d.value_k) / 10), 'FM999,990') || ' 萬元' END
       || '，受害 ' || to_char(round(sum(d.area_ha)), 'FM999,999,990') || ' 公頃' AS x_axis,
       NULL::numeric AS data
FROM data.agri_disaster_crop d
GROUP BY d.year, d.disaster
ORDER BY d.year DESC, min(d.month) DESC NULLS LAST, d.disaster
LIMIT 15`},
	{"agri-disaster-latest county", "x_axis,data", `SELECT d.year || ' 年｜' || d.disaster
       || E'\n' || '損失 ' || CASE WHEN sum(d.value_k) >= 1e5 THEN to_char(round(sum(d.value_k) / 1e5, 1), 'FM999,990.0') || ' 億元'
                              ELSE to_char(round(sum(d.value_k) / 10), 'FM999,990') || ' 萬元' END
       || '，受害 ' || to_char(round(sum(d.area_ha), 1), 'FM999,999,990.0') || ' 公頃' AS x_axis,
       NULL::numeric AS data
FROM data.agri_disaster_crop d
WHERE d.county_code = :county
GROUP BY d.year, d.disaster
ORDER BY d.year DESC, min(d.month) DESC NULLS LAST, d.disaster
LIMIT 15`},
}

func checkQueries(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	for _, q := range seedQueries {
		query := strings.ReplaceAll(q.sql, ":county", "'67000'")
		rows, err := db.QueryContext(ctx, query)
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
