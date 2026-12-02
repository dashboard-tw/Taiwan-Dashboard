// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package population

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 原住民族委員會「台閩縣市鄉鎮市區原住民族人口-按性別族別」（data.gov.tw 145512）的 CSV
const DefaultIndigenousURL = "https://data.cip.gov.tw/API/v1/dump/datastore/A53000000A-110049-003"

const UnreportedTribe = "尚未申報"

type IndigenousRow struct {
	Month      time.Time
	Area       string
	Tribe      string
	Population int
}

type indigenousKey struct {
	month       time.Time
	area, tribe string
}

// ParseIndigenous 只取「不分平地山地」的列，男女相加。尚未申報 = 總計 - 各族加總。
// DateListed 是公布日，資料是前一個月的。
func ParseIndigenous(body []byte) ([]IndigenousRow, []string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("read header: %w", err)
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.TrimSpace(h)] = i
	}
	for _, k := range []string{"DateListed", "身分", "區域別", "性別", "總計"} {
		if _, ok := col[k]; !ok {
			return nil, nil, fmt.Errorf("原住民族人口的欄位格式改變了，少了 %s", k)
		}
	}
	type tribeCol struct {
		name string
		i    int
	}
	var tribes []tribeCol
	for i := col["總計"] + 1; i < len(header); i++ {
		name := strings.TrimSpace(header[i])
		if name != "" && name != UnreportedTribe {
			tribes = append(tribes, tribeCol{name, i})
		}
	}
	if len(tribes) < 10 {
		return nil, nil, errors.New("原住民族人口的族別欄位太少")
	}
	sums := map[indigenousKey]int{}
	var warnings []string
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		if len(rec) < len(header) || strings.TrimSpace(rec[col["身分"]]) != "不分平地山地" {
			continue
		}
		area := strings.TrimSpace(rec[col["區域別"]])
		if area == "" || area == "合計" {
			continue
		}
		listed, err := time.ParseInLocation("20060102", strings.TrimSpace(rec[col["DateListed"]]), pipeline.Taipei)
		if err != nil {
			return nil, nil, fmt.Errorf("資料日期「%s」無法辨識", rec[col["DateListed"]])
		}
		month := time.Date(listed.Year(), listed.Month()-1, 1, 0, 0, 0, 0, pipeline.Taipei)
		num := func(i int) (int, error) {
			v, err := pipeline.ParseNumber(rec[i])
			if err != nil || v == nil || *v < 0 {
				return 0, fmt.Errorf("%s %s 的 %s 不是數字：%q", rec[col["DateListed"]], area, header[i], rec[i])
			}
			return int(*v), nil
		}
		total, err := num(col["總計"])
		if err != nil {
			return nil, nil, err
		}
		named := 0
		for _, t := range tribes {
			n, err := num(t.i)
			if err != nil {
				return nil, nil, err
			}
			named += n
			sums[indigenousKey{month, area, t.name}] += n
		}
		if named > total {
			warnings = append(warnings, fmt.Sprintf("%s %s 各族加總大於總計", month.Format("2006-01"), area))
			named = total
		}
		sums[indigenousKey{month, area, UnreportedTribe}] += total - named
	}
	out := make([]IndigenousRow, 0, len(sums))
	for k, v := range sums {
		out = append(out, IndigenousRow{Month: k.month, Area: k.area, Tribe: k.tribe, Population: v})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if !a.Month.Equal(b.Month) {
			return a.Month.Before(b.Month)
		}
		if a.Area != b.Area {
			return a.Area < b.Area
		}
		return a.Tribe < b.Tribe
	})
	return out, warnings, nil
}

type IndigenousPipeline struct {
	URL string
}

func (p *IndigenousPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "indigenous_population",
		Name:         "各縣市原住民族人口（按族別）",
		SourceAgency: "原住民族委員會",
		SourceURL:    "https://data.gov.tw/dataset/145512",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   100 * 24 * time.Hour,
	}
}

func (p *IndigenousPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	url := p.URL
	if url == "" {
		url = DefaultIndigenousURL
	}
	body, err := env.Fetch.Get(ctx, url, url)
	if err != nil {
		return res, err
	}
	rows, warnings, err := ParseIndigenous(body)
	if err != nil {
		return res, err
	}
	res.Warnings = warnings
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var data [][]any
	var latest time.Time
	for _, r := range rows {
		if !strings.HasSuffix(r.Area, "縣") && !strings.HasSuffix(r.Area, "市") {
			continue
		}
		code, ok := counties.Code(r.Area)
		if !ok {
			continue
		}
		data = append(data, []any{r.Month, code, r.Tribe, r.Population})
		if r.Month.After(latest) {
			latest = r.Month
		}
	}
	res.RowsFetched = len(data)
	if len(data) == 0 {
		return res, errors.New("原住民族人口沒有縣市資料")
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.indigenous_population (month, county_code, tribe, population) VALUES`,
		data, `ON CONFLICT (month, county_code, tribe) DO UPDATE SET population = EXCLUDED.population
		WHERE data.indigenous_population.population IS DISTINCT FROM EXCLUDED.population`)
	if err != nil {
		return res, fmt.Errorf("upsert indigenous population: %w", err)
	}
	res.RowsInserted = n
	res.ObserveTime(latest)
	return res, tx.Commit()
}
