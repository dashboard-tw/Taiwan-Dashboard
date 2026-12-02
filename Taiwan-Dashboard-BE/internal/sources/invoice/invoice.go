// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package invoice 抓財政部財政資訊中心的電子發票中獎落點統計，只存各期的張數加總。
package invoice

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// data.gov.tw 24840、24839
const (
	DefaultCountyURL   = "https://dataset.einvoice.nat.gov.tw/ods/portal/ODS303W/download/1487A5C3-8F08-4F56-AB87-E00CC5429427/7/43D68302-55F9-408D-ACA9-6B5A04A5E707/0/?fileType=csv"
	DefaultIndustryURL = "https://dataset.einvoice.nat.gov.tw/ods/portal/ODS303W/download/1487A5C3-8F08-4F56-AB87-E00CC5429427/7/132FD972-F5E9-465B-B536-2B8BC72E6DC4/0/?fileType=csv"
)

const day = 24 * time.Hour

// ParsePeriod 讀開獎期別編碼「20250506」，回傳該期第一個月的 1 日。
func ParsePeriod(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if len(s) != 8 {
		return time.Time{}, false
	}
	y, err1 := strconv.Atoi(s[:4])
	m1, err2 := strconv.Atoi(s[4:6])
	m2, err3 := strconv.Atoi(s[6:])
	if err1 != nil || err2 != nil || err3 != nil || y < 2000 || m1 < 1 || m1 > 11 || m1%2 != 1 || m2 != m1+1 {
		return time.Time{}, false
	}
	return time.Date(y, time.Month(m1), 1, 0, 0, 0, 0, pipeline.Taipei), true
}

type table struct {
	hdr  map[string]int
	rows [][]string
}

func readCSV(b []byte, need ...string) (*table, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	all, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, errors.New("中獎統計是空的")
	}
	t := &table{hdr: map[string]int{}, rows: all[1:]}
	for i, h := range all[0] {
		t.hdr[strings.TrimSpace(h)] = i
	}
	for _, h := range need {
		if _, ok := t.hdr[h]; !ok {
			return nil, fmt.Errorf("中獎統計少了欄位 %s", h)
		}
	}
	return t, nil
}

func (t *table) col(rec []string, name string) string {
	i := t.hdr[name]
	if i >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[i])
}

func count(s string) (int, error) {
	v, err := pipeline.ParseNumber(s)
	if err != nil {
		return 0, err
	}
	if v == nil {
		return 0, nil
	}
	return int(*v), nil
}

type CountyRow struct {
	Period    time.Time
	County    string
	PrizeCode string
	PrizeName string
	Invoices  int
}

// ParseCounty 把各鄉鎮市區的張數加總到縣市。對不到代碼的縣市名稱放在 unknown。
func ParseCounty(b []byte, counties *pipeline.Counties) (rows []CountyRow, unknown []string, err error) {
	t, err := readCSV(b, "開獎期別編碼", "中獎獎項", "獎項編碼", "縣市", "電子發票中獎張數")
	if err != nil {
		return nil, nil, err
	}
	type key struct {
		period       time.Time
		county, code string
	}
	sum := map[key]*CountyRow{}
	bad := map[string]bool{}
	for _, rec := range t.rows {
		period, ok := ParsePeriod(t.col(rec, "開獎期別編碼"))
		code := t.col(rec, "獎項編碼")
		if !ok || code == "" {
			continue
		}
		name := t.col(rec, "縣市")
		county, ok := counties.Code(name)
		if !ok {
			if name != "" {
				bad[name] = true
			}
			continue
		}
		n, err := count(t.col(rec, "電子發票中獎張數"))
		if err != nil {
			return nil, nil, err
		}
		k := key{period, county, code}
		if r := sum[k]; r != nil {
			r.Invoices += n
			continue
		}
		sum[k] = &CountyRow{Period: period, County: county, PrizeCode: code, PrizeName: t.col(rec, "中獎獎項"), Invoices: n}
	}
	for _, r := range sum {
		rows = append(rows, *r)
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if !a.Period.Equal(b.Period) {
			return a.Period.Before(b.Period)
		}
		if a.County != b.County {
			return a.County < b.County
		}
		return a.PrizeCode < b.PrizeCode
	})
	for n := range bad {
		unknown = append(unknown, n)
	}
	sort.Strings(unknown)
	return rows, unknown, nil
}

type IndustryRow struct {
	Period       time.Time
	IndustryCode string
	IndustryName string
	PrizeCode    string
	PrizeName    string
	Invoices     int
}

func ParseIndustry(b []byte) ([]IndustryRow, error) {
	t, err := readCSV(b, "開獎期別編碼", "中獎獎項", "中獎獎項編碼", "行業別", "行業別2碼編碼", "中獎電子發票張數")
	if err != nil {
		return nil, err
	}
	var out []IndustryRow
	for _, rec := range t.rows {
		period, ok := ParsePeriod(t.col(rec, "開獎期別編碼"))
		code := t.col(rec, "中獎獎項編碼")
		ind := t.col(rec, "行業別2碼編碼")
		if !ok || code == "" || ind == "" {
			continue
		}
		n, err := count(t.col(rec, "中獎電子發票張數"))
		if err != nil {
			return nil, err
		}
		out = append(out, IndustryRow{Period: period, IndustryCode: ind, IndustryName: t.col(rec, "行業別"),
			PrizeCode: code, PrizeName: t.col(rec, "中獎獎項"), Invoices: n})
	}
	return out, nil
}

func periodEnd(p time.Time) time.Time { return p.AddDate(0, 2, -1) }

type CountyPipeline struct{ URL string }

func (p *CountyPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "invoice_prize_county",
		Name:         "電子發票各縣市中獎張數（每期）",
		SourceAgency: "財政部財政資訊中心",
		SourceURL:    "https://data.gov.tw/dataset/24840",
		UpdateFreq:   60 * day,
		StaleAfter:   180 * day,
	}
}

func (p *CountyPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	rows, unknown, err := ParseCounty(body, counties)
	if err != nil {
		return res, err
	}
	for _, n := range unknown {
		res.Warnf("縣市「%s」對不到縣市代碼", n)
	}
	if len(rows) == 0 {
		return res, errors.New("各縣市中獎統計是空的")
	}
	res.RowsFetched = len(rows)
	data := make([][]any, 0, len(rows))
	for _, r := range rows {
		data = append(data, []any{r.Period.Format(time.DateOnly), r.County, r.PrizeCode, r.PrizeName, r.Invoices})
		res.ObserveTime(periodEnd(r.Period))
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.invoice_prize_county (period, county_code, prize_code, prize_name, invoices) VALUES`, data,
		`ON CONFLICT (period, county_code, prize_code) DO UPDATE SET prize_name = EXCLUDED.prize_name, invoices = EXCLUDED.invoices
		WHERE (data.invoice_prize_county.prize_name, data.invoice_prize_county.invoices) IS DISTINCT FROM (EXCLUDED.prize_name, EXCLUDED.invoices)`)
	if err != nil {
		return res, fmt.Errorf("upsert invoice_prize_county: %w", err)
	}
	return res, tx.Commit()
}

type IndustryPipeline struct{ URL string }

func (p *IndustryPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "invoice_prize_industry",
		Name:         "電子發票各行業中獎張數（每期）",
		SourceAgency: "財政部財政資訊中心",
		SourceURL:    "https://data.gov.tw/dataset/24839",
		UpdateFreq:   60 * day,
		StaleAfter:   180 * day,
	}
}

func (p *IndustryPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	rows, err := ParseIndustry(body)
	if err != nil {
		return res, err
	}
	if len(rows) == 0 {
		return res, errors.New("各行業中獎統計是空的")
	}
	res.RowsFetched = len(rows)
	data := make([][]any, 0, len(rows))
	for _, r := range rows {
		data = append(data, []any{r.Period.Format(time.DateOnly), r.IndustryCode, r.IndustryName, r.PrizeCode, r.PrizeName, r.Invoices})
		res.ObserveTime(periodEnd(r.Period))
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.invoice_prize_industry (period, industry_code, industry_name, prize_code, prize_name, invoices) VALUES`, data,
		`ON CONFLICT (period, industry_code, prize_code) DO UPDATE SET industry_name = EXCLUDED.industry_name,
		prize_name = EXCLUDED.prize_name, invoices = EXCLUDED.invoices
		WHERE (data.invoice_prize_industry.industry_name, data.invoice_prize_industry.prize_name, data.invoice_prize_industry.invoices)
		IS DISTINCT FROM (EXCLUDED.industry_name, EXCLUDED.prize_name, EXCLUDED.invoices)`)
	if err != nil {
		return res, fmt.Errorf("upsert invoice_prize_industry: %w", err)
	}
	return res, tx.Commit()
}
