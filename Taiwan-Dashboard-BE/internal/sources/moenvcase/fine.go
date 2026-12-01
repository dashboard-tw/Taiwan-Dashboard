// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package moenvcase

import (
	"context"
	"errors"

	"dashboard.tw/backend/internal/pipeline"
)

// FineCategories 依序對應 value2 到 value21。value1 是總計，不存。
var FineCategories = []string{"營建工程", "其他固定污染源", "移動污染源", "事業廢水", "畜牧業廢水",
	"工業區專用污水下水道", "公共及社區下水道", "其他廢水", "一般廢棄物", "事業廢棄物",
	"廢棄物清除處理機構", "回收資源及其他", "噪音", "毒性化學物質", "環境用藥",
	"飲用水", "環境影響評估", "土壤及地下水", "海洋污染", "其他"}

var fineKeys = valueKeys(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21)

func ParseFines(recs []map[string]string) ([]Row, []string) {
	return parseRows(recs, fineKeys)
}

func runFines(ctx context.Context, env pipeline.Env, base, key, col, name string) (pipeline.Result, error) {
	var res pipeline.Result
	recs, err := fetchAll(ctx, env, base, key)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(recs)
	list, warnings := ParseFines(recs)
	res.Warnings = warnings
	if len(list) == 0 {
		return res, errors.New(name + "是空的")
	}
	codes, err := rowCodes(ctx, env, &res, list)
	if err != nil {
		return res, err
	}
	var rows [][]any
	for _, r := range list {
		code := codes[r.County]
		if code == "" {
			continue
		}
		for i, v := range r.Values[1:] {
			if v != nil {
				rows = append(rows, []any{r.Kind(), r.Start().Format("2006-01-02"), code, FineCategories[i], *v})
			}
		}
		if r.Month > 0 {
			res.ObserveTime(r.End())
		}
	}
	res.RowsInserted, err = upsert(ctx, env, "data.env_fine",
		[]string{"period_type", "period", "county_code", "category"}, []string{col}, rows)
	return res, err
}

type FineCountPipeline struct {
	URL    string
	APIKey string
}

func (p *FineCountPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "env_fine_count",
		Name:         "地方環保局環保罰鍰次數",
		SourceAgency: "環境部",
		SourceURL:    "https://data.gov.tw/dataset/89017",
		UpdateFreq:   30 * day,
		StaleAfter:   200 * day,
	}
}

func (p *FineCountPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	return runFines(ctx, env, p.URL, p.APIKey, "fine_count", "環保罰鍰次數")
}

type FineAmountPipeline struct {
	URL    string
	APIKey string
}

func (p *FineAmountPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "env_fine_amount",
		Name:         "地方環保局環保實收罰鍰",
		SourceAgency: "環境部",
		SourceURL:    "https://data.gov.tw/dataset/89016",
		UpdateFreq:   30 * day,
		StaleAfter:   200 * day,
	}
}

func (p *FineAmountPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	return runFines(ctx, env, p.URL, p.APIKey, "fine_amount_k", "環保實收罰鍰")
}
