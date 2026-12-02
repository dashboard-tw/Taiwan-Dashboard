// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package drinkwater

import (
	"context"
	"errors"
	"fmt"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/sources/moenvstat"
)

type Tap struct {
	Period moenvstat.Period
	County string
	Tested int
	Failed int
}

func isTotal(name string) bool {
	name = pipeline.NormalizeCountyText(name)
	return name == "總計" || name == "全國" || name == "合計"
}

// ParseTap 讀自來水水質抽驗檢驗結果，總計列略過。
func ParseTap(recs []map[string]string) ([]Tap, []string) {
	var out []Tap
	var warnings []string
	for i, rec := range recs {
		p, ok := moenvstat.ParsePeriod(rec["item1"])
		if !ok {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆的統計期看不懂：%s", i+1, rec["item1"]))
			continue
		}
		name := rec["item2"]
		if isTotal(name) {
			continue
		}
		tested, err := count(rec["value1"])
		var failed int
		if err == nil {
			failed, err = count(rec["value2"])
		}
		if err == nil && failed > tested {
			err = errors.New("不合格件數多於檢驗件數")
		}
		if err != nil || name == "" {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆（%s %s）：%v", i+1, rec["item1"], name, err))
			continue
		}
		out = append(out, Tap{Period: p, County: name, Tested: tested, Failed: failed})
	}
	return out, warnings
}

type TapPipeline struct {
	URL    string
	APIKey string
}

func (p *TapPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "drinking_water_tap",
		Name:         "自來水水質抽驗檢驗結果",
		SourceAgency: "環境部",
		SourceURL:    "https://data.gov.tw/dataset/89035",
		UpdateFreq:   30 * day,
		StaleAfter:   200 * day,
	}
}

func (p *TapPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	recs, err := fetchAll(ctx, env, p.URL, p.APIKey)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(recs)
	list, warnings := ParseTap(recs)
	res.Warnings = warnings
	if len(list) == 0 {
		return res, errors.New("自來水水質抽驗結果是空的")
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	missing := map[string]bool{}
	var rows [][]any
	for _, t := range list {
		code, ok := counties.Code(t.County)
		if !ok {
			if !missing[t.County] {
				missing[t.County] = true
				res.Warnf("對不到的縣市：%s", t.County)
			}
			continue
		}
		rows = append(rows, []any{"tap", t.Period.Kind(), t.Period.Start().Format("2006-01-02"), code, t.Tested, t.Failed})
		res.ObserveTime(t.Period.End())
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	res.RowsInserted, err = upsert(ctx, tx, "data.drinking_water_test",
		[]string{"source", "period_type", "period", "county_code"}, []string{"tested", "failed"}, rows)
	if err != nil {
		return res, err
	}
	return res, tx.Commit()
}
