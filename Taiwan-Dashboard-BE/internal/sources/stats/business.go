// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// ---------- 各縣市營利事業家數與營業稅申報（財政部財政資訊中心，每年） ----------

const (
	businessCountNID = 8694
	businessTaxNID   = 8355
)

// businessArea 把「臺北市(Taipei City)(Taipei City)」「合  計(Total)」轉成縣市代碼，改制前的縣併到現在的直轄市，總計是 TW。
func businessArea(c *pipeline.Counties, name string) (string, bool) {
	n := pipeline.NormalizeCountyText(parenRe.ReplaceAllString(name, ""))
	if n == "合計" || n == "總計" {
		return "TW", true
	}
	if to, ok := oldCountyName[n]; ok {
		n = to
	}
	return c.Code(n)
}

// businessYear 民國年轉西元年。
func businessYear(s string) (int, bool) {
	y, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || y <= 0 {
		return 0, false
	}
	if y < 1911 {
		y += 1911
	}
	return y, true
}

func headerIndex(hdr map[string]int, prefix string) (int, bool) {
	for h, i := range hdr {
		if strings.HasPrefix(h, prefix) {
			return i, true
		}
	}
	return 0, false
}

type yearArea struct {
	year int
	area string
}

// parseBusinessCSV 依欄位前綴取值，同年同縣市加總，回傳 year, area, 各欄數值。
func parseBusinessCSV(b []byte, counties *pipeline.Counties, yearCol, areaCol string, cols []string) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	yi, ok1 := headerIndex(hdr, yearCol)
	ai, ok2 := headerIndex(hdr, areaCol)
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("少了欄位 %s 或 %s", yearCol, areaCol)
	}
	idx := make([]int, len(cols))
	for i, c := range cols {
		j, ok := headerIndex(hdr, c)
		if !ok {
			return nil, fmt.Errorf("少了欄位 %s", c)
		}
		idx[i] = j
	}
	sums := map[yearArea][]float64{}
	var keys []yearArea
	for _, rec := range rows {
		if yi >= len(rec) || ai >= len(rec) {
			continue
		}
		y, ok := businessYear(rec[yi])
		if !ok {
			continue
		}
		area, ok := businessArea(counties, rec[ai])
		if !ok {
			continue
		}
		k := yearArea{y, area}
		s := sums[k]
		if s == nil {
			s = make([]float64, len(cols))
			sums[k] = s
			keys = append(keys, k)
		}
		for i, j := range idx {
			if j >= len(rec) {
				continue
			}
			if v, err := pipeline.ParseNumber(rec[j]); err == nil && v != nil {
				s[i] += *v
			}
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].year != keys[j].year {
			return keys[i].year < keys[j].year
		}
		return keys[i].area < keys[j].area
	})
	out := make([][]any, 0, len(keys))
	for _, k := range keys {
		r := []any{k.year, k.area}
		for _, v := range sums[k] {
			r = append(r, v)
		}
		out = append(out, r)
	}
	return out, nil
}

// ParseBusinessCount 讀營利事業家數 CSV，回傳 year, county_code, count。
func ParseBusinessCount(b []byte, counties *pipeline.Counties) ([][]any, error) {
	return parseBusinessCSV(b, counties, "年度", "縣市", []string{"家數"})
}

// ParseBusinessTax 讀營業稅申報 CSV，回傳 year, area 與申報家數、各項銷售額、應實繳與應退稅額。
func ParseBusinessTax(b []byte, counties *pipeline.Counties) ([][]any, error) {
	return parseBusinessCSV(b, counties, "年度", "縣市", []string{"申報家數", "銷售額合計", "應稅銷售額", "零稅率銷售額", "免稅銷售額", "特種計稅銷售額", "本年應實繳稅額", "本年應退稅額"})
}

func latestYear(rows [][]any) int {
	y := 0
	for _, r := range rows {
		if v := r[0].(int); v > y {
			y = v
		}
	}
	return y
}

func countYear(rows [][]any, year int) int {
	n := 0
	for _, r := range rows {
		if r[0].(int) == year && r[1] != "TW" {
			n++
		}
	}
	return n
}

func fetchCSV(ctx context.Context, env pipeline.Env, base string, nid int) ([]byte, error) {
	list, err := distributions(ctx, env, base, nid)
	if err != nil {
		return nil, err
	}
	for _, d := range list {
		if d.Format == "CSV" && d.URL != "" {
			return get(ctx, env, d.URL)
		}
	}
	return nil, fmt.Errorf("資料集 %d 沒有 CSV", nid)
}

type BusinessCountPipeline struct{ Base string }

func (p *BusinessCountPipeline) Dataset() pipeline.Dataset {
	return ds("business_count", "各縣市營利事業家數", "財政部財政資訊中心", "https://data.gov.tw/dataset/8694", 7*day, 900*day)
}

func (p *BusinessCountPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	b, err := fetchCSV(ctx, env, p.Base, businessCountNID)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	data, err := ParseBusinessCount(b, counties)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	y := latestYear(data)
	if n := countYear(data, y); n < 20 {
		return res, fmt.Errorf("營利事業家數 %d 年只有 %d 個縣市", y, n)
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.business_count",
		`INSERT INTO data.business_count (year, county_code, count) VALUES`, data)
	if err != nil {
		return res, err
	}
	res.ObserveTime(time.Date(y, 1, 1, 0, 0, 0, 0, pipeline.Taipei))
	return res, nil
}

type BusinessTaxPipeline struct{ Base string }

func (p *BusinessTaxPipeline) Dataset() pipeline.Dataset {
	return ds("business_tax", "營業稅申報情形（各縣市）", "財政部財政資訊中心", "https://data.gov.tw/dataset/8355", 7*day, 900*day)
}

func (p *BusinessTaxPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	b, err := fetchCSV(ctx, env, p.Base, businessTaxNID)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	data, err := ParseBusinessTax(b, counties)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	y := latestYear(data)
	if n := countYear(data, y); n < 20 {
		return res, fmt.Errorf("營業稅申報 %d 年只有 %d 個縣市", y, n)
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.business_tax",
		`INSERT INTO data.business_tax (year, area, declarers, sales_total, sales_taxable, sales_zero_rate, sales_exempt, sales_special, tax_payable, tax_refund) VALUES`, data)
	if err != nil {
		return res, err
	}
	res.ObserveTime(time.Date(y, 1, 1, 0, 0, 0, 0, pipeline.Taipei))
	return res, nil
}
