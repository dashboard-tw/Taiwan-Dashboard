// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package watersupply

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const taiwanWater = "台灣自來水公司"

type Coverage struct {
	Period         time.Time
	Unit           string
	Kind           string
	AreaPopulation float64
	Served         float64
	Rate           *float64
}

func coverageUnit(name string) (string, string) {
	name = strings.Join(strings.Fields(name), "")
	switch {
	case strings.HasPrefix(name, "台灣自來水股份有限公司"), strings.HasPrefix(name, "臺灣自來水股份有限公司"):
		return taiwanWater, "company"
	case strings.HasSuffix(name, "管理處"):
		return name, "branch"
	}
	return name, "utility"
}

func ParseCoverage(body []byte) ([]Coverage, []string, error) {
	recs, err := pipeline.DecodeWRAList(pipeline.StripBOM(body))
	if err != nil {
		return nil, nil, err
	}
	if len(recs) > 0 {
		for _, k := range []string{"datetime", "executingunit", "populationinservedarea", "actualpopulationserved", "percentageofpopulationserved"} {
			if _, ok := recs[0][k]; !ok {
				return nil, nil, fmt.Errorf("供水普及率少了欄位 %s", k)
			}
		}
	}
	var out []Coverage
	var warnings []string
	seen := map[string]bool{}
	for i, r := range recs {
		unit, kind := coverageUnit(r["executingunit"])
		t, err := pipeline.ParseTaipeiTime(r["datetime"], "2006-01-02T15:04:05", "2006-01-02")
		if err != nil || unit == "" {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆缺少日期或供水單位", i+1))
			continue
		}
		area, err1 := pipeline.ParseNumber(r["populationinservedarea"])
		served, err2 := pipeline.ParseNumber(r["actualpopulationserved"])
		rate, err3 := pipeline.ParseNumber(r["percentageofpopulationserved"])
		if err1 != nil || err2 != nil || err3 != nil || area == nil || served == nil || *area <= 0 {
			warnings = append(warnings, fmt.Sprintf("%s %s 的數字無法辨識", t.Format(time.DateOnly), unit))
			continue
		}
		c := Coverage{Period: pipeline.TaipeiDate(t), Unit: unit, Kind: kind, AreaPopulation: *area, Served: *served, Rate: rate}
		k := c.Period.Format(time.DateOnly) + unit
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, c)
	}
	return out, warnings, nil
}

type CoveragePipeline struct{ URL string }

func (p *CoveragePipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "water_coverage",
		Name:         "自來水供水普及率",
		SourceAgency: "經濟部水利署",
		SourceURL:    "https://data.gov.tw/dataset/8989",
		UpdateFreq:   182 * day,
		StaleAfter:   548 * day,
	}
}

func (p *CoveragePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	list, warnings, err := ParseCoverage(body)
	if err != nil {
		return res, err
	}
	res.Warnings = append(res.Warnings, warnings...)
	res.RowsFetched = len(list)
	if len(list) == 0 {
		return res, fmt.Errorf("供水普及率沒有資料")
	}

	var latest time.Time
	for _, c := range list {
		if c.Period.After(latest) {
			latest = c.Period
		}
	}
	hasCompany := false
	for _, c := range list {
		if c.Period.Equal(latest) && c.Kind == "company" {
			hasCompany = true
		}
	}
	if !hasCompany {
		res.Warnf("%s 沒有台灣自來水公司的合計", latest.Format(time.DateOnly))
	}

	rows := make([][]any, 0, len(list))
	for _, c := range list {
		rows = append(rows, []any{c.Period.Format(time.DateOnly), c.Unit, c.Kind, c.AreaPopulation, c.Served, c.Rate})
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.water_coverage (period, unit, kind, area_population, served, rate) VALUES`,
		rows, `ON CONFLICT (period, unit) DO UPDATE SET kind = EXCLUDED.kind, area_population = EXCLUDED.area_population,
		served = EXCLUDED.served, rate = EXCLUDED.rate
		WHERE (data.water_coverage.kind, data.water_coverage.area_population, data.water_coverage.served, data.water_coverage.rate)
		      IS DISTINCT FROM (EXCLUDED.kind, EXCLUDED.area_population, EXCLUDED.served, EXCLUDED.rate)`)
	if err != nil {
		return res, fmt.Errorf("insert data.water_coverage: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	res.ObserveTime(latest)
	return res, nil
}
