// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package moenvstat

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"dashboard.tw/backend/internal/pipeline"
)

type Trophic struct {
	Year      int
	Reservoir string
	CTSI      float64
	ChlA      *float64
	TP        *float64
	SD        *float64
}

// ReservoirName 去掉名稱中間的全形與半形空白。
func ReservoirName(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "　", " ")), "")
}

func ParseTrophic(recs []map[string]string) ([]Trophic, []string) {
	var out []Trophic
	var warnings []string
	for i, rec := range recs {
		p, ok := ParsePeriod(rec["item1"])
		if !ok || p.Month != 0 {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆的年份看不懂：%s", i+1, rec["item1"]))
			continue
		}
		name := ReservoirName(rec["item2"])
		v, err := values(rec, 4)
		if err == nil && *v[0] > 100 {
			err = fmt.Errorf("卡爾森指數超過 100：%v", *v[0])
		}
		if err != nil || name == "" {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆（%s %s）：%v", i+1, rec["item1"], name, err))
			continue
		}
		out = append(out, Trophic{Year: p.Year, Reservoir: name, CTSI: *v[0], ChlA: v[1], TP: v[2], SD: v[3]})
	}
	return out, warnings
}

type TrophicPipeline struct {
	URL    string
	APIKey string
}

func (p *TrophicPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "reservoir_trophic",
		Name:         "主要水庫優養指數",
		SourceAgency: "環境部",
		SourceURL:    "https://data.gov.tw/dataset/89037",
		UpdateFreq:   365 * day,
		StaleAfter:   640 * day,
	}
}

func (p *TrophicPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	recs, err := fetchAll(ctx, env, p.URL, p.APIKey)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(recs)
	list, warnings := ParseTrophic(recs)
	res.Warnings = warnings
	if len(list) == 0 {
		return res, errors.New("水庫優養指數是空的")
	}
	rows := make([][]any, len(list))
	for i, t := range list {
		rows[i] = []any{t.Year, t.Reservoir, t.CTSI, t.ChlA, t.TP, t.SD}
		res.ObserveTime(Period{Year: t.Year}.End())
	}
	res.RowsInserted, err = upsert(ctx, env, "data.reservoir_trophic", []string{"year", "reservoir"},
		[]string{"ctsi", "chla", "tp", "sd"}, rows)
	return res, err
}
