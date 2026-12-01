// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package moenvstat

import (
	"context"
	"errors"
	"fmt"

	"dashboard.tw/backend/internal/pipeline"
)

// AQIDaysColumns 依序對應 value2 到 value8。
var AQIDaysColumns = []string{"good_days", "moderate_days", "usg_days", "unhealthy_days",
	"very_unhealthy_days", "hazardous_days", "over100_pct"}

type AQIDays struct {
	Period
	County      string
	StationDays float64
	Levels      []*float64
}

func ParseAQIDays(recs []map[string]string) ([]AQIDays, []string) {
	var out []AQIDays
	var warnings []string
	for i, rec := range recs {
		p, ok := ParsePeriod(rec["item1"])
		if !ok {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆的統計期看不懂：%s", i+1, rec["item1"]))
			continue
		}
		county := rec["item2"]
		v, err := values(rec, 1+len(AQIDaysColumns))
		if err == nil && v[7] != nil && *v[7] > 100 {
			err = fmt.Errorf("比率超過 100：%v", *v[7])
		}
		if err != nil || county == "" {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆（%s %s）：%v", i+1, rec["item1"], county, err))
			continue
		}
		out = append(out, AQIDays{Period: p, County: county, StationDays: *v[0], Levels: v[1:]})
	}
	return out, warnings
}

type AQIDaysPipeline struct {
	URL    string
	APIKey string
}

func (p *AQIDaysPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "aqi_days",
		Name:         "空氣品質指標（AQI）概況",
		SourceAgency: "環境部",
		SourceURL:    "https://data.gov.tw/dataset/89029",
		UpdateFreq:   30 * day,
		StaleAfter:   200 * day,
	}
}

func (p *AQIDaysPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	recs, err := fetchAll(ctx, env, p.URL, p.APIKey)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(recs)
	list, warnings := ParseAQIDays(recs)
	res.Warnings = warnings
	if len(list) == 0 {
		return res, errors.New("AQI 概況是空的")
	}
	names := make([]string, len(list))
	for i, r := range list {
		names[i] = r.County
	}
	codes, err := countyCodes(ctx, env, &res, names)
	if err != nil {
		return res, err
	}
	var rows [][]any
	for _, r := range list {
		code := codes[r.County]
		if code == "" {
			continue
		}
		row := []any{r.Kind(), r.Start().Format("2006-01-02"), code, r.StationDays}
		for _, v := range r.Levels {
			row = append(row, v)
		}
		rows = append(rows, row)
		if r.Month > 0 {
			res.ObserveTime(r.End())
		}
	}
	res.RowsInserted, err = upsert(ctx, env, "data.aqi_county_days", []string{"period_type", "period", "county_code"},
		append([]string{"station_days"}, AQIDaysColumns...), rows)
	return res, err
}
