// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package telecom 抓國家通訊傳播委員會的行動通信基地臺統計。
package telecom

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 行動通信業務基地臺統計數（區分縣市業者），資料集 22592。
const DefaultURL = "https://api.ncc.gov.tw/uploaddowndoc?file=datagov/%E8%A1%8C%E5%8B%95%E9%80%9A%E4%BF%A1%E6%A5%AD%E5%8B%99%E5%9F%BA%E5%9C%B0%E8%87%BA%E7%B5%B1%E8%A8%88%E6%95%B8(%E5%8D%80%E5%88%86%E7%B8%A3%E5%B8%82%E6%A5%AD%E8%80%85).csv&filedisplay=%E8%A1%8C%E5%8B%95%E9%80%9A%E4%BF%A1%E6%A5%AD%E5%8B%99%E5%9F%BA%E5%9C%B0%E8%87%BA%E7%B5%B1%E8%A8%88%E6%95%B8(%E5%8D%80%E5%88%86%E7%B8%A3%E5%B8%82%E6%A5%AD%E8%80%85).csv&flag=doc"

const day = 24 * time.Hour

type Row struct {
	Period   string
	County   string
	Operator string
	Tech     string
	Stations int
}

// rocDate 讀「1151031」這種民國年月日。
func rocDate(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if len(s) != 7 {
		return "", false
	}
	y, err1 := strconv.Atoi(s[:3])
	m, err2 := strconv.Atoi(s[3:5])
	d, err3 := strconv.Atoi(s[5:])
	if err1 != nil || err2 != nil || err3 != nil || m < 1 || m > 12 || d < 1 || d > 31 {
		return "", false
	}
	t := time.Date(y+1911, time.Month(m), d, 0, 0, 0, 0, pipeline.Taipei)
	if t.Day() != d {
		return "", false
	}
	return t.Format(time.DateOnly), true
}

// Parse 讀 NCC 的 CSV。同一個統計期、縣市、業者、類別出現多列時相加。
func Parse(b []byte, counties *pipeline.Counties) (rows []Row, unknown []string, err error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	all, err := r.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("read base station csv: %w", err)
	}
	if len(all) == 0 {
		return nil, nil, errors.New("基地臺統計是空的")
	}
	hdr := map[string]int{}
	for i, h := range all[0] {
		hdr[strings.TrimSpace(h)] = i
	}
	recs := all[1:]
	for _, h := range []string{"縣市", "統計期", "業者名稱", "類別", "基地臺"} {
		if _, ok := hdr[h]; !ok {
			return nil, nil, fmt.Errorf("基地臺統計少了欄位 %s", h)
		}
	}
	get := func(rec []string, h string) string {
		if i := hdr[h]; i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	type key struct{ period, county, operator, tech string }
	sum := map[key]int{}
	var order []key
	seen := map[string]bool{}
	for _, rec := range recs {
		period, ok := rocDate(get(rec, "統計期"))
		if !ok {
			return nil, nil, fmt.Errorf("看不懂的統計期 %q", get(rec, "統計期"))
		}
		tech := strings.ToUpper(get(rec, "類別"))
		switch tech {
		case "2G", "3G", "4G", "5G":
		default:
			return nil, nil, fmt.Errorf("看不懂的類別 %q", tech)
		}
		name := get(rec, "縣市")
		code, ok := counties.Code(name)
		if !ok {
			if !seen[name] {
				seen[name] = true
				unknown = append(unknown, name)
			}
			continue
		}
		v, err := pipeline.ParseNumber(get(rec, "基地臺"))
		if err != nil {
			return nil, nil, fmt.Errorf("%s %s 基地臺數：%w", period, name, err)
		}
		if v == nil {
			continue
		}
		if *v < 0 {
			return nil, nil, fmt.Errorf("%s %s 基地臺數是負數", period, name)
		}
		k := key{period, code, get(rec, "業者名稱"), tech}
		if _, ok := sum[k]; !ok {
			order = append(order, k)
		}
		sum[k] += int(*v)
	}
	for _, k := range order {
		rows = append(rows, Row{Period: k.period, County: k.county, Operator: k.operator, Tech: k.tech, Stations: sum[k]})
	}
	return rows, unknown, nil
}

type Pipeline struct{ URL string }

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "telecom_base_station",
		Name:         "行動通信基地臺數（各縣市業者）",
		SourceAgency: "國家通訊傳播委員會",
		SourceURL:    "https://data.gov.tw/dataset/22592",
		UpdateFreq:   30 * day,
		StaleAfter:   100 * day,
	}
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	rows, unknown, err := Parse(body, counties)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(rows)
	for _, n := range unknown {
		res.Warnf("對不到的縣市：%s", n)
	}
	latest := ""
	for _, r := range rows {
		latest = max(latest, r.Period)
	}
	if latest == "" {
		return res, errors.New("基地臺統計是空的")
	}
	have := map[string]bool{}
	for _, r := range rows {
		if r.Period == latest && r.Tech == "5G" {
			have[r.County] = true
		}
	}
	if len(have) < 20 {
		return res, fmt.Errorf("%s 只有 %d 個縣市有 5G 基地臺數", latest, len(have))
	}

	sort.Slice(rows, func(i, j int) bool { return rows[i].Period < rows[j].Period })
	data := make([][]any, len(rows))
	for i, r := range rows {
		data[i] = []any{r.Period, r.County, r.Operator, r.Tech, r.Stations}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.telecom_base_station (period, county_code, operator, tech, stations) VALUES`,
		data, `ON CONFLICT (period, county_code, operator, tech) DO UPDATE SET stations = EXCLUDED.stations, ingested_at = now()
		WHERE data.telecom_base_station.stations IS DISTINCT FROM EXCLUDED.stations`)
	if err != nil {
		return res, fmt.Errorf("insert data.telecom_base_station: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var last sql.NullTime
	if err := env.DB.QueryRowContext(ctx, `SELECT max(period)::timestamp FROM data.telecom_base_station`).Scan(&last); err != nil {
		return res, err
	}
	if last.Valid {
		t := last.Time
		res.ObserveTime(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, pipeline.Taipei))
	}
	return res, nil
}
