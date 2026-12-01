// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package energy

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultConsumptionURL = "https://www.moeaea.gov.tw/ECW/populace/opendata/wHandOpenData_File.ashx?set_id=235"

const consumptionTotal = "國內能源消費(數值)"

var consumptionColumns = []struct{ head, breakdown, item string }{
	{"按部門別_能源部門自用(數值)", "sector", "energy_own_use"},
	{"按部門別_最終消費_工業部門(數值)", "sector", "industry"},
	{"按部門別_最終消費_運輸部門(數值)", "sector", "transport"},
	{"按部門別_最終消費_農業部門(數值)", "sector", "agriculture"},
	{"按部門別_最終消費_服務業部門(數值)", "sector", "service"},
	{"按部門別_最終消費_住宅部門(數值)", "sector", "residential"},
	{"按部門別_最終消費_非能源消費(數值)", "sector", "non_energy"},
	{"按能源別_煤及煤產品(數值)", "fuel", "coal"},
	{"按能源別_石油產品(數值)", "fuel", "oil"},
	{"按能源別_天然氣(數值)", "fuel", "gas"},
	{"按能源別_生質能及廢棄物(數值)", "fuel", "biomass_waste"},
	{"按能源別_電力(數值)", "fuel", "electricity"},
	{"按能源別_太陽熱能(數值)", "fuel", "solar_heat"},
	{"按能源別_熱能(數值)", "fuel", "heat"},
}

type Consumption struct {
	Month     time.Time
	Breakdown string
	Item      string
	KToe      float64
}

func ParseConsumption(body []byte) ([]Consumption, []string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	head, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("read consumption header: %w", err)
	}
	cols := map[string]int{}
	for i, h := range head {
		cols[strings.TrimSpace(h)] = i
	}
	monthCol, okMonth := cols["日期(年/月)"]
	unitCol, okUnit := cols["單位"]
	totalCol, okTotal := cols[consumptionTotal]
	if !okMonth || !okUnit || !okTotal {
		return nil, nil, fmt.Errorf("國內能源消費的欄位不符：%v", head)
	}
	for _, c := range consumptionColumns {
		if _, ok := cols[c.head]; !ok {
			return nil, nil, fmt.Errorf("國內能源消費的欄位不符：%v", head)
		}
	}

	var out []Consumption
	var warnings []string
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("read consumption: %w", err)
		}
		if monthCol >= len(rec) || strings.TrimSpace(rec[monthCol]) == "" {
			continue
		}
		raw := strings.TrimSpace(rec[monthCol])
		month, err := time.ParseInLocation("200601", raw, pipeline.Taipei)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("看不懂的月份：%q", raw))
			continue
		}
		if unitCol >= len(rec) || strings.TrimSpace(rec[unitCol]) != "千公噸油當量" {
			return nil, nil, fmt.Errorf("國內能源消費 %s 的單位不是千公噸油當量", raw)
		}
		var total *float64
		if totalCol < len(rec) {
			total, _ = pipeline.ParseNumber(rec[totalCol])
		}
		sums := map[string]float64{}
		var row []Consumption
		for _, c := range consumptionColumns {
			i := cols[c.head]
			if i >= len(rec) {
				continue
			}
			v, err := pipeline.ParseNumber(rec[i])
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("%s %s：%v", raw, c.head, err))
				continue
			}
			if v == nil {
				continue
			}
			sums[c.breakdown] += *v
			row = append(row, Consumption{Month: month, Breakdown: c.breakdown, Item: c.item, KToe: *v})
		}
		if total != nil {
			for _, b := range []string{"sector", "fuel"} {
				if math.Abs(sums[b]-*total) > 1 {
					warnings = append(warnings, fmt.Sprintf("%s 的%s加總 %.1f 與國內能源消費 %.1f 不符", raw, breakdownName[b], sums[b], *total))
				}
			}
		}
		out = append(out, row...)
	}
	return out, warnings, nil
}

var breakdownName = map[string]string{"sector": "部門別", "fuel": "能源別"}

type ConsumptionPipeline struct {
	URL string
}

func (p *ConsumptionPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "energy_consumption",
		Name:         "國內能源消費",
		SourceAgency: "經濟部能源署",
		SourceURL:    "https://data.gov.tw/dataset/161208",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   120 * 24 * time.Hour,
	}
}

func (p *ConsumptionPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	list, warnings, err := ParseConsumption(body)
	if err != nil {
		return res, err
	}
	res.Warnings = warnings
	res.RowsFetched = len(list)
	if len(list) == 0 {
		return res, errors.New("國內能源消費是空的")
	}
	rows := make([][]any, 0, len(list))
	for _, c := range list {
		rows = append(rows, []any{pipeline.DateColumn(c.Month), c.Breakdown, c.Item, math.Round(c.KToe*1000) / 1000})
		res.ObserveTime(c.Month)
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if res.RowsInserted, err = pipeline.InsertRows(ctx, tx, `INSERT INTO data.energy_consumption_month (month, breakdown, item, ktoe) VALUES`, rows,
		`ON CONFLICT (month, breakdown, item) DO UPDATE SET ktoe = EXCLUDED.ktoe, ingested_at = now()
		WHERE data.energy_consumption_month.ktoe IS DISTINCT FROM EXCLUDED.ktoe`); err != nil {
		return res, fmt.Errorf("upsert energy consumption: %w", err)
	}
	return res, tx.Commit()
}
