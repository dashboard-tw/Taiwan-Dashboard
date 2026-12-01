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

// RecyclingColumns 依序對應 value2 到 value12。
var RecyclingColumns = []string{"paper_t", "metal_t", "plastic_t", "glass_t", "textile_t", "appliance_t",
	"battery_t", "ict_t", "pesticide_t", "cooking_oil_t", "other_t"}

type Recycling struct {
	Period
	County string
	Total  float64
	Parts  []*float64
}

func ParseRecycling(recs []map[string]string) ([]Recycling, []string) {
	var out []Recycling
	var warnings []string
	for i, rec := range recs {
		p, ok := ParsePeriod(rec["item1"])
		if !ok {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆的統計期看不懂：%s", i+1, rec["item1"]))
			continue
		}
		county := rec["item2"]
		v, err := values(rec, 1+len(RecyclingColumns))
		if err != nil || county == "" {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆（%s %s）：%v", i+1, rec["item1"], county, err))
			continue
		}
		out = append(out, Recycling{Period: p, County: county, Total: *v[0], Parts: v[1:]})
	}
	return out, warnings
}

type RecyclingPipeline struct {
	URL    string
	APIKey string
}

func (p *RecyclingPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "recycling",
		Name:         "執行機關資源回收量",
		SourceAgency: "環境部",
		SourceURL:    "https://data.gov.tw/dataset/89046",
		UpdateFreq:   30 * day,
		StaleAfter:   200 * day,
	}
}

func (p *RecyclingPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	recs, err := fetchAll(ctx, env, p.URL, p.APIKey)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(recs)
	list, warnings := ParseRecycling(recs)
	res.Warnings = warnings
	if len(list) == 0 {
		return res, errors.New("資源回收量是空的")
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
		row := []any{r.Kind(), r.Start().Format("2006-01-02"), code, r.Total}
		for _, v := range r.Parts {
			row = append(row, v)
		}
		rows = append(rows, row)
		if r.Month > 0 {
			res.ObserveTime(r.End())
		}
	}
	res.RowsInserted, err = upsert(ctx, env, "data.recycling_county", []string{"period_type", "period", "county_code"},
		append([]string{"total_t"}, RecyclingColumns...), rows)
	return res, err
}
