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

// 勞動力發展署「產業及社福移工人數－按產業分」，每年一個檔案
type SectorPipeline struct{ Base string }

func (p *SectorPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "migrant_sector",
		Name:         "產業及社福移工人數（按產業）",
		SourceAgency: "勞動部勞動力發展署",
		SourceURL:    "https://data.gov.tw/dataset/41880",
		UpdateFreq:   365 * day,
		StaleAfter:   550 * day,
	}
}

type sectorItem struct {
	sector, item string
	workers      int
}

// leafItems 拿掉小計欄。小計等於緊接在後面幾欄的加總。
func leafItems(items []sectorItem) []sectorItem {
	var out []sectorItem
	for i, it := range items {
		sub := false
		if it.workers > 0 {
			sum := 0
			for j := i + 1; j < len(items) && sum < it.workers; j++ {
				sum += items[j].workers
				if sum == it.workers && j >= i+2 {
					sub = true
				}
			}
		}
		if !sub {
			out = append(out, it)
		}
	}
	return out
}

// ParseSector 回傳 year, sector（產業、社福）, item, workers。item 為「合計」的是該類的總數。
func ParseSector(b []byte) ([][]any, []string, error) {
	hdr, rows, err := readCSV(b)
	if err != nil {
		return nil, nil, err
	}
	yearCol := indexOf(hdr, "年度")
	if yearCol < 0 {
		return nil, nil, fmt.Errorf("移工人數按產業少了欄位 年度")
	}
	var out [][]any
	var warnings []string
	for _, rec := range rows {
		year, ok := rocYear(cell(rec, yearCol))
		if !ok {
			continue
		}
		totals := map[string]int{}
		items := map[string][]sectorItem{}
		sector := ""
		for i, h := range hdr {
			name, ok := strings.CutSuffix(h, "_數量")
			if !ok || name == "" {
				continue
			}
			v, ok := number(cell(rec, i))
			if !ok {
				continue
			}
			if strings.Contains(name, "合計") {
				switch {
				case strings.HasPrefix(name, "產業"):
					sector = "產業"
				case strings.HasPrefix(name, "社福"):
					sector = "社福"
				default:
					sector = ""
					continue
				}
				totals[sector] = v
				continue
			}
			if sector != "" {
				items[sector] = append(items[sector], sectorItem{sector, name, v})
			}
		}
		if _, ok := totals["產業"]; !ok {
			return nil, nil, fmt.Errorf("移工人數按產業 %d 年沒有產業合計", year)
		}
		if _, ok := totals["社福"]; !ok {
			return nil, nil, fmt.Errorf("移工人數按產業 %d 年沒有社福合計", year)
		}
		for _, s := range []string{"產業", "社福"} {
			out = append(out, []any{year, s, "合計", totals[s]})
			sum := 0
			for _, it := range leafItems(items[s]) {
				sum += it.workers
				out = append(out, []any{year, s, it.item, it.workers})
			}
			if sum != totals[s] {
				warnings = append(warnings, fmt.Sprintf("%d 年%s移工各項加總 %d 和合計 %d 不同", year, s, sum, totals[s]))
			}
		}
	}
	return out, warnings, nil
}

func (p *SectorPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	urls, err := distributions(ctx, env, p.Base, sectorNID)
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
		rows, warnings, err := ParseSector(b)
		if err != nil {
			return res, err
		}
		res.Warnings = append(res.Warnings, warnings...)
		for _, r := range rows {
			y := r[0].(int)
			if years[y] {
				continue
			}
			data = append(data, r)
		}
		for _, r := range rows {
			years[r[0].(int)] = true
		}
	}
	res.RowsFetched = len(data)
	if len(data) == 0 {
		return res, fmt.Errorf("移工人數按產業是空的")
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for y := range years {
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.migrant_sector WHERE year = $1`, y); err != nil {
			return res, err
		}
	}
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.migrant_sector (year, sector, item, workers) VALUES`, data,
		`ON CONFLICT (year, sector, item) DO UPDATE SET workers = EXCLUDED.workers`)
	if err != nil {
		return res, fmt.Errorf("insert data.migrant_sector: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	if y := latestYear(years); y > 0 {
		res.ObserveTime(yearEnd(y))
	}
	return res, nil
}
