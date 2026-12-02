// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package drinkwater

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

type Sample struct {
	Date   time.Time
	County string
	Failed bool
	Items  []string
}

var (
	reItemSep = regexp.MustCompile(`[,，、;；]`)
	reDigits  = regexp.MustCompile(`^\d+$`)
)

// SplitItems 拆開檢驗項目，「1,1,1-三氯乙烷」「2,4-地」這類名稱不拆。
func SplitItems(s string) []string {
	var out []string
	carry := ""
	for _, part := range reItemSep.Split(s, -1) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if reDigits.MatchString(part) {
			carry += part + ","
			continue
		}
		out = append(out, carry+part)
		carry = ""
	}
	if carry != "" {
		out = append(out, strings.TrimSuffix(carry, ","))
	}
	return out
}

// ParsePackaged 讀包裝及盛裝飲用水水源水質抽驗資料，只留日期、縣市與結果。
func ParsePackaged(recs []map[string]string) ([]Sample, []string) {
	var out []Sample
	var warnings []string
	for i, rec := range recs {
		d, ok := ParseROCDate(rec["test_date"])
		if !ok {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆的抽查時間看不懂：%s", i+1, rec["test_date"]))
			continue
		}
		name := rec["county"]
		items := SplitItems(rec["items_failed"])
		var failed bool
		switch strings.TrimSpace(rec["result"]) {
		case "合格":
			failed = len(items) > 0
		case "不合格":
			failed = true
		default:
			warnings = append(warnings, fmt.Sprintf("第 %d 筆的抽驗結果看不懂：%s", i+1, rec["result"]))
			continue
		}
		if name == "" {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆沒有縣市", i+1))
			continue
		}
		out = append(out, Sample{Date: d, County: name, Failed: failed, Items: items})
	}
	return out, warnings
}

type PackagedPipeline struct {
	URL    string
	APIKey string
}

func (p *PackagedPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "drinking_water_packaged",
		Name:         "包裝及盛裝飲用水水源水質抽驗資料",
		SourceAgency: "環境部",
		SourceURL:    "https://data.gov.tw/dataset/28180",
		UpdateFreq:   30 * day,
		StaleAfter:   365 * day,
	}
}

func (p *PackagedPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	recs, err := fetchAll(ctx, env, p.URL, p.APIKey)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(recs)
	list, warnings := ParsePackaged(recs)
	res.Warnings = warnings
	if len(list) == 0 {
		return res, errors.New("包裝及盛裝飲用水水源抽驗資料是空的")
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	type monthKey struct {
		period string
		code   string
	}
	type itemKey struct {
		year int
		code string
		item string
	}
	tests := map[monthKey]*[2]int{}
	var monthOrder []monthKey
	items := map[itemKey]int{}
	var itemOrder []itemKey
	missing := map[string]bool{}
	for _, s := range list {
		code, ok := counties.Code(s.County)
		if !ok {
			if !missing[s.County] {
				missing[s.County] = true
				res.Warnf("對不到的縣市：%s", s.County)
			}
			continue
		}
		k := monthKey{time.Date(s.Date.Year(), s.Date.Month(), 1, 0, 0, 0, 0, pipeline.Taipei).Format("2006-01-02"), code}
		t, ok := tests[k]
		if !ok {
			t = &[2]int{}
			tests[k] = t
			monthOrder = append(monthOrder, k)
		}
		t[0]++
		if s.Failed {
			t[1]++
		}
		for _, it := range s.Items {
			ik := itemKey{s.Date.Year(), code, it}
			if _, ok := items[ik]; !ok {
				itemOrder = append(itemOrder, ik)
			}
			items[ik]++
		}
		res.ObserveTime(s.Date)
	}
	testRows := make([][]any, len(monthOrder))
	for i, k := range monthOrder {
		testRows[i] = []any{"packaged", "month", k.period, k.code, tests[k][0], tests[k][1]}
	}
	itemRows := make([][]any, len(itemOrder))
	for i, k := range itemOrder {
		itemRows[i] = []any{"packaged", k.year, k.code, k.item, items[k]}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := upsert(ctx, tx, "data.drinking_water_test",
		[]string{"source", "period_type", "period", "county_code"}, []string{"tested", "failed"}, testRows)
	if err != nil {
		return res, err
	}
	res.RowsInserted = n
	if len(itemRows) > 0 {
		n, err = upsert(ctx, tx, "data.drinking_water_failed_item",
			[]string{"source", "year", "county_code", "item"}, []string{"failed"}, itemRows)
		if err != nil {
			return res, err
		}
		res.RowsInserted += n
	}
	return res, tx.Commit()
}
