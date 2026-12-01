// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package watersupply

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const (
	DefaultDroughtURL  = "https://opendata.wra.gov.tw/api/v2/51ea7202-18fd-46e3-adae-4d05bc827a28?sort=_importdate%20asc&format=JSON"
	DefaultUseURL      = "https://opendata.wra.gov.tw/api/v2/76249361-736b-449d-9d96-2c74b5013b93?sort=_importdate%20asc&format=JSON"
	DefaultCoverageURL = "https://opendata.wra.gov.tw/api/v2/c34cfc50-a765-416b-afec-7dae4659cacc?sort=_importdate%20asc&format=JSON"
)

const day = 24 * time.Hour

var droughtLevels = map[string]int{
	"水情正常": 0,
	"水情稍緊": 1,
	"一階限水": 2,
	"二階限水": 3,
	"三階限水": 4,
}

type DroughtAlert struct {
	Date       time.Time
	SupplyArea string
	Level      string
	Rank       int
	Reservoir  string
	Title      string
}

func ParseDrought(body []byte) ([]DroughtAlert, []string, error) {
	recs, err := pipeline.DecodeWRAList(pipeline.StripBOM(body))
	if err != nil {
		return nil, nil, err
	}
	if len(recs) > 0 {
		for _, k := range []string{"通報日期", "預警水情", "供水區"} {
			if _, ok := recs[0][k]; !ok {
				return nil, nil, fmt.Errorf("枯旱預警少了欄位 %s", k)
			}
		}
	}
	type key struct {
		date string
		area string
	}
	byKey := map[key]DroughtAlert{}
	var warnings []string
	for i, r := range recs {
		area := strings.ReplaceAll(strings.Join(strings.Fields(r["供水區"]), ""), "台", "臺")
		level := strings.TrimSpace(r["預警水情"])
		d, err := pipeline.ParseTaipeiTime(r["通報日期"], "2006-01-02", "2006/01/02", "2006-01-02T15:04:05")
		if err != nil || area == "" {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆缺少日期或供水區", i+1))
			continue
		}
		rank, ok := droughtLevels[level]
		if !ok {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆的預警水情無法辨識：%s", i+1, level))
			continue
		}
		a := DroughtAlert{
			Date: pipeline.TaipeiDate(d), SupplyArea: area, Level: level, Rank: rank,
			Reservoir: strings.TrimSpace(r["水庫名稱"]), Title: strings.TrimSpace(r["標題"]),
		}
		k := key{a.Date.Format(time.DateOnly), area}
		if old, ok := byKey[k]; ok && old.Rank >= a.Rank {
			continue
		}
		byKey[k] = a
	}
	out := make([]DroughtAlert, 0, len(byKey))
	for _, a := range byKey {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Date.Equal(out[j].Date) {
			return out[i].Date.Before(out[j].Date)
		}
		return out[i].SupplyArea < out[j].SupplyArea
	})
	return out, warnings, nil
}

type DroughtPipeline struct{ URL string }

func (p *DroughtPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "drought_alert",
		Name:         "枯旱預警通報",
		SourceAgency: "經濟部水利署",
		SourceURL:    "https://data.gov.tw/dataset/36695",
		UpdateFreq:   day,
		StaleAfter:   4 * day,
	}
}

func (p *DroughtPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	alerts, warnings, err := ParseDrought(body)
	if err != nil {
		return res, err
	}
	res.Warnings = append(res.Warnings, warnings...)
	res.RowsFetched = len(alerts)
	if len(alerts) == 0 {
		return res, fmt.Errorf("枯旱預警沒有資料")
	}

	rows := make([][]any, 0, len(alerts))
	for _, a := range alerts {
		rows = append(rows, []any{a.Date.Format(time.DateOnly), a.SupplyArea, a.Level, a.Rank,
			pipeline.NullIfEmpty(a.Reservoir), pipeline.NullIfEmpty(a.Title)})
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.drought_alert (notice_date, supply_area, level, level_rank, reservoir, title) VALUES`,
		rows, `ON CONFLICT (notice_date, supply_area) DO UPDATE SET level = EXCLUDED.level, level_rank = EXCLUDED.level_rank,
		reservoir = EXCLUDED.reservoir, title = EXCLUDED.title
		WHERE (data.drought_alert.level, data.drought_alert.reservoir, data.drought_alert.title)
		      IS DISTINCT FROM (EXCLUDED.level, EXCLUDED.reservoir, EXCLUDED.title)`)
	if err != nil {
		return res, fmt.Errorf("insert data.drought_alert: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	res.ObserveTime(env.Now())
	return res, nil
}
