// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package drug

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

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/ca0072.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Parse(b)
	if err != nil || len(rows) != 80 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	oct := time.Date(2026, 10, 1, 0, 0, 0, 0, pipeline.Taipei)
	found := false
	for _, r := range rows {
		if r.Offense == "罪名合計" && r.Outcome == "偵查終結情形合計" && r.Month.Equal(oct) {
			found = r.Cases == 8910
		}
	}
	if !found {
		t.Error("no October total of 8910")
	}
	if _, err := Parse([]byte("罪名,情形,年,月,件\n")); err == nil {
		t.Error("changed header accepted")
	}
	if _, err := Parse([]byte("罪名別,偵查終結情形,民國年,月份,件\n罪名合計,起訴,115,10,abc\n")); err == nil {
		t.Error("bad number accepted")
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/ca0072": "testdata/ca0072.csv"})
	ctx := context.Background()
	env := srv.Env(db, time.Date(2026, 12, 2, 22, 23, 0, 0, pipeline.Taipei))
	p := &Pipeline{URL: srv.URL + "/ca0072"}
	res, err := p.Run(ctx, env)
	if err != nil || res.RowsInserted != 80 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2026, 10, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if res, err := p.Run(ctx, env); err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}

	queries := []string{
		`SELECT d.month::timestamp AT TIME ZONE 'Asia/Taipei' AS x_axis, CASE d.offense WHEN '罪名合計' THEN '全部毒品案件' ELSE d.offense END AS y_axis, d.cases AS data
FROM data.drug_prosecution_month d
WHERE d.outcome = '偵查終結情形合計' AND d.offense IN ('罪名合計', '第一級毒品', '第二級毒品', '第三級毒品')
  AND d.month >= (:from::timestamptz AT TIME ZONE 'Asia/Taipei')::date
ORDER BY 1, 2`,
		`SELECT d.outcome AS x_axis, sum(d.cases) AS data
FROM data.drug_prosecution_month d
WHERE d.offense = '罪名合計' AND d.outcome <> '偵查終結情形合計'
  AND d.month > (SELECT max(month) FROM data.drug_prosecution_month) - interval '12 months'
GROUP BY d.outcome
ORDER BY min(CASE d.outcome WHEN '起訴' THEN 1 WHEN '緩起訴處分' THEN 2 WHEN '不起訴處分' THEN 3 ELSE 4 END)`,
		`SELECT CASE WHEN d.offense LIKE '%純製賣運輸' THEN '製造販賣運輸' WHEN d.offense LIKE '%施用' THEN '施用' ELSE '持有' END AS x_axis,
       '第' || left(d.offense, 4) AS y_axis, sum(d.cases) AS data
FROM data.drug_prosecution_month d
WHERE d.outcome = '偵查終結情形合計' AND d.offense ~ '^[一二三四]級毒品(純製賣運輸|施用|持有)$'
  AND d.month > (SELECT max(month) FROM data.drug_prosecution_month) - interval '12 months'
GROUP BY 1, 2
ORDER BY min(strpos('一二三四', left(d.offense, 1))), min(CASE WHEN d.offense LIKE '%純製賣運輸' THEN 1 WHEN d.offense LIKE '%持有' THEN 2 ELSE 3 END)`,
	}
	wantCols := [][]string{{"x_axis", "y_axis", "data"}, {"x_axis", "data"}, {"x_axis", "y_axis", "data"}}
	for i, q := range queries {
		q = strings.NewReplacer(":from", "'2021-12-01T00:00:00+08:00'").Replace(q)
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
		if n == 0 || strings.Join(cols, ",") != strings.Join(wantCols[i], ",") {
			t.Errorf("query %d: %d rows, columns %v", i, n, cols)
		}
	}
}
