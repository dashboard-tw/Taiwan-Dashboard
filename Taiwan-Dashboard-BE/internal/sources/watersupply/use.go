// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package watersupply

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

type WaterUse struct {
	Year        int
	Unit        string
	CountyCode  string
	Consumption float64 // 立方公尺
	Population  float64
	PerPerson   *float64 // 公升/人/日
}

func ParseUse(body []byte, counties *pipeline.Counties) ([]WaterUse, []string, error) {
	recs, err := pipeline.DecodeWRAList(pipeline.StripBOM(body))
	if err != nil {
		return nil, nil, err
	}
	if len(recs) > 0 {
		for _, k := range []string{"year", "executingunit", "consumptionofwater", "populationserved", "thedailydomesticconsumptionofwaterperperson"} {
			if _, ok := recs[0][k]; !ok {
				return nil, nil, fmt.Errorf("生活用水量少了欄位 %s", k)
			}
		}
	}
	var out []WaterUse
	var warnings []string
	seen := map[string]bool{}
	for i, r := range recs {
		unit := strings.TrimSpace(r["executingunit"])
		year, err := strconv.Atoi(strings.TrimSpace(r["year"]))
		if err != nil || unit == "" {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆缺少年份或縣市", i+1))
			continue
		}
		if year < 1911 {
			year += 1911
		}
		cons, err1 := pipeline.ParseNumber(r["consumptionofwater"])
		pop, err2 := pipeline.ParseNumber(r["populationserved"])
		per, err3 := pipeline.ParseNumber(r["thedailydomesticconsumptionofwaterperperson"])
		if err1 != nil || err2 != nil || err3 != nil || cons == nil || pop == nil || *pop <= 0 {
			warnings = append(warnings, fmt.Sprintf("%d 年 %s 的數字無法辨識", year, unit))
			continue
		}
		k := strconv.Itoa(year) + unit
		if seen[k] {
			continue
		}
		seen[k] = true
		code, _ := counties.Code(unit)
		out = append(out, WaterUse{Year: year, Unit: unit, CountyCode: code, Consumption: *cons, Population: *pop, PerPerson: per})
	}
	return out, warnings, nil
}

type UsePipeline struct{ URL string }

func (p *UsePipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "water_use",
		Name:         "自來水生活用水量",
		SourceAgency: "經濟部水利署",
		SourceURL:    "https://data.gov.tw/dataset/8316",
		UpdateFreq:   365 * day,
		StaleAfter:   2 * 365 * day,
	}
}

func (p *UsePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	list, warnings, err := ParseUse(body, counties)
	if err != nil {
		return res, err
	}
	res.Warnings = append(res.Warnings, warnings...)
	res.RowsFetched = len(list)
	if len(list) == 0 {
		return res, fmt.Errorf("生活用水量沒有資料")
	}

	latest := 0
	perYear := map[int]int{}
	for _, u := range list {
		latest = max(latest, u.Year)
		if u.CountyCode != "" {
			perYear[u.Year]++
		}
	}
	if perYear[latest] < 20 {
		res.Warnf("%d 年只有 %d 個縣市", latest, perYear[latest])
	}

	rows := make([][]any, 0, len(list))
	for _, u := range list {
		rows = append(rows, []any{u.Year, u.Unit, pipeline.NullIfEmpty(u.CountyCode), u.Consumption, u.Population, u.PerPerson})
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.water_use (year, unit, county_code, consumption, population, per_person) VALUES`,
		rows, `ON CONFLICT (year, unit) DO UPDATE SET county_code = EXCLUDED.county_code, consumption = EXCLUDED.consumption,
		population = EXCLUDED.population, per_person = EXCLUDED.per_person
		WHERE (data.water_use.county_code, data.water_use.consumption, data.water_use.population, data.water_use.per_person)
		      IS DISTINCT FROM (EXCLUDED.county_code, EXCLUDED.consumption, EXCLUDED.population, EXCLUDED.per_person)`)
	if err != nil {
		return res, fmt.Errorf("insert data.water_use: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	res.ObserveTime(time.Date(latest, 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	return res, nil
}
