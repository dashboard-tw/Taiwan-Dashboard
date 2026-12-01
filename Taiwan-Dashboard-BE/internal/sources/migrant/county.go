// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package migrant

import (
	"context"
	"fmt"
	"strings"

	"dashboard.tw/backend/internal/pipeline"
)

// 勞動力發展署「產業及社福移工人數－按國籍及縣市分」，每年底一筆
type CountyPipeline struct{ Base string }

func (p *CountyPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "migrant_county",
		Name:         "產業及社福移工人數（各縣市按國籍）",
		SourceAgency: "勞動部勞動力發展署",
		SourceURL:    "https://data.gov.tw/dataset/41881",
		UpdateFreq:   365 * day,
		StaleAfter:   550 * day,
	}
}

// ParseCounty 每列一個縣市，各國籍一欄。回傳 year, county_code, nationality, workers。
func ParseCounty(b []byte, codes map[string]bool) ([][]any, []string, error) {
	hdr, rows, err := readCSV(b)
	if err != nil {
		return nil, nil, err
	}
	yearCol, codeCol, totalCol := indexOf(hdr, "年度"), indexOf(hdr, "縣市代碼"), indexOf(hdr, "總計")
	if yearCol < 0 || codeCol < 0 || totalCol < 0 {
		return nil, nil, fmt.Errorf("移工人數按縣市的欄位格式改變了")
	}
	nat := map[int]string{}
	for i, h := range hdr {
		if n, ok := strings.CutSuffix(h, "_數量"); ok && n != "" {
			nat[i] = n
		}
	}
	if len(nat) == 0 {
		return nil, nil, fmt.Errorf("移工人數按縣市沒有國籍欄位")
	}
	var out [][]any
	var warnings []string
	for _, rec := range rows {
		year, ok := rocYear(cell(rec, yearCol))
		if !ok {
			continue
		}
		code := cell(rec, codeCol)
		if len(code) == 4 {
			code = "0" + code
		}
		if !codes[code] {
			warnings = append(warnings, fmt.Sprintf("縣市代碼「%s」無法辨識", code))
			continue
		}
		sum := 0
		for i, n := range nat {
			v, ok := number(cell(rec, i))
			if !ok {
				continue
			}
			sum += v
			out = append(out, []any{year, code, n, v})
		}
		if total, ok := number(cell(rec, totalCol)); ok && total != sum {
			warnings = append(warnings, fmt.Sprintf("%d 年 %s 各國籍加總 %d 和總計 %d 不同", year, code, sum, total))
		}
	}
	return out, warnings, nil
}

func (p *CountyPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	urls, err := distributions(ctx, env, p.Base, countyNID)
	if err != nil {
		return res, err
	}
	codes, err := countyCodes(ctx, env)
	if err != nil {
		return res, err
	}
	var data [][]any
	years := map[int]bool{}
	for _, u := range urls {
		b, err := env.Fetch.Get(ctx, u, u)
		if err != nil {
			return res, err
		}
		rows, warnings, err := ParseCounty(b, codes)
		if err != nil {
			return res, err
		}
		res.Warnings = append(res.Warnings, warnings...)
		for _, r := range rows {
			if !years[r[0].(int)] {
				data = append(data, r)
			}
		}
		for _, r := range rows {
			years[r[0].(int)] = true
		}
	}
	res.RowsFetched = len(data)
	if len(data) == 0 {
		return res, fmt.Errorf("移工人數按縣市是空的")
	}
	for y := range years {
		n := map[any]bool{}
		for _, r := range data {
			if r[0].(int) == y {
				n[r[1]] = true
			}
		}
		if len(n) < 20 {
			return res, fmt.Errorf("移工人數 %d 年只有 %d 個縣市", y, len(n))
		}
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for y := range years {
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.migrant_county WHERE year = $1`, y); err != nil {
			return res, err
		}
	}
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.migrant_county (year, county_code, nationality, workers) VALUES`, data,
		`ON CONFLICT (year, county_code, nationality) DO UPDATE SET workers = EXCLUDED.workers`)
	if err != nil {
		return res, fmt.Errorf("insert data.migrant_county: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	if y := latestYear(years); y > 0 {
		res.ObserveTime(yearEnd(y))
	}
	return res, nil
}
