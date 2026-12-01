// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package ltcstat

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// ParseHistory 讀全國歷年年底的機構數、可供進住人數與實際進住人數。
func ParseHistory(b []byte) ([][]any, error) {
	hdr, rows, err := readCSV(b)
	if err != nil {
		return nil, err
	}
	for _, h := range []string{"年底別", "機構數總計", "可供進住人數", "實際進住人數總計"} {
		if _, ok := hdr[h]; !ok {
			return nil, fmt.Errorf("老人長期照顧、安養機構統計少了欄位 %s", h)
		}
	}
	var out [][]any
	for _, rec := range rows {
		y, err := strconv.Atoi(cell(rec, hdr, "年底別"))
		if err != nil || y < 80 || y > 200 {
			continue
		}
		homes, beds, residents := count(cell(rec, hdr, "機構數總計")), count(cell(rec, hdr, "可供進住人數")), count(cell(rec, hdr, "實際進住人數總計"))
		if homes == 0 || beds == 0 {
			continue
		}
		period := time.Date(y+1911, 12, 31, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly)
		out = append(out, []any{period, "TW", homes, beds, residents})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("老人長期照顧、安養機構統計沒有資料")
	}
	return out, nil
}

type HistoryPipeline struct{ Base string }

func (p *HistoryPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "elder_home_history",
		Name:         "老人長期照顧、安養機構歷年概況（全國）",
		SourceAgency: "衛生福利部社會及家庭署",
		SourceURL:    "https://data.gov.tw/dataset/161626",
		UpdateFreq:   365 * day,
		StaleAfter:   10 * 365 * day,
	}
}

func (p *HistoryPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	list, err := distributions(ctx, env, p.Base, historyNID)
	if err != nil {
		return res, err
	}
	u := ""
	for _, d := range list {
		if d.Format == "CSV" {
			u = d.URL
			break
		}
	}
	if u == "" {
		return res, fmt.Errorf("資料集 %d 沒有 CSV", historyNID)
	}
	b, err := env.Fetch.Get(ctx, u, u)
	if err != nil {
		return res, err
	}
	data, err := ParseHistory(b)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.elder_home_county (period, area, homes, beds, residents) VALUES`, data,
		`ON CONFLICT (period, area) DO UPDATE SET homes = EXCLUDED.homes, beds = EXCLUDED.beds, residents = EXCLUDED.residents, ingested_at = now()
		WHERE data.elder_home_county.ltc_beds IS NULL`)
	if err != nil {
		return res, fmt.Errorf("insert data.elder_home_county: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	for _, r := range data {
		if t, err := time.ParseInLocation(time.DateOnly, r[0].(string), pipeline.Taipei); err == nil {
			res.ObserveTime(t)
		}
	}
	return res, nil
}
