// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package vehicle 抓國家發展委員會都市及區域發展統計彙編的各縣市汽車數與機車數。
package vehicle

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const (
	DefaultBase = "https://data.gov.tw/api/v2/rest/dataset/"
	datasetNID  = 6500
	day         = 24 * time.Hour
)

type Pipeline struct{ Base string }

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "vehicle_county",
		Name:         "汽機車登記數（各縣市每年）",
		SourceAgency: "國家發展委員會",
		SourceURL:    "https://data.gov.tw/dataset/6500",
		UpdateFreq:   365 * day,
		StaleAfter:   900 * day,
	}
}

// CSVURL 從 data.gov.tw 的資料集說明取出 CSV 下載網址。
func CSVURL(b []byte) (string, error) {
	var d struct {
		Result struct {
			Distribution []struct {
				Format string `json:"resourceFormat"`
				URL    string `json:"resourceDownloadUrl"`
			} `json:"distribution"`
		} `json:"result"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &d); err != nil {
		return "", fmt.Errorf("decode dataset %d: %w", datasetNID, err)
	}
	for _, x := range d.Result.Distribution {
		if strings.EqualFold(x.Format, "CSV") && x.URL != "" {
			return x.URL, nil
		}
	}
	return "", fmt.Errorf("資料集 %d 沒有 CSV 檔", datasetNID)
}

// Parse 回傳 year, area, cars, passenger_cars, buses_trucks, motorcycles。臺閩地區存成 TW，區域小計略過。
func Parse(b []byte, counties *pipeline.Counties) ([][]any, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	all, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, errors.New("汽機車數 CSV 是空的")
	}
	hdr := map[string]int{}
	for i, h := range all[0] {
		hdr[strings.TrimSpace(h)] = i
	}
	cols := []string{"年", "地區", "汽車數合計", "小客車數", "大客車/大小貨車數", "機車數"}
	for _, h := range cols {
		if _, ok := hdr[h]; !ok {
			return nil, fmt.Errorf("汽機車數少了欄位 %s", h)
		}
	}
	get := func(rec []string, name string) string {
		if i := hdr[name]; i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	var out [][]any
	for _, rec := range all[1:] {
		year, err := strconv.Atoi(get(rec, "年"))
		if err != nil || year < 1990 {
			continue
		}
		name := get(rec, "地區")
		area := ""
		if name == "臺閩地區" {
			area = "TW"
		} else if c, ok := counties.Code(name); ok {
			area = c
		}
		if area == "" {
			continue
		}
		row := []any{year, area}
		for _, h := range cols[2:] {
			v, err := pipeline.ParseNumber(get(rec, h))
			if err != nil || v == nil {
				return nil, fmt.Errorf("%d %s 的%s不是數字", year, name, h)
			}
			row = append(row, int64(*v))
		}
		out = append(out, row)
	}
	return out, nil
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	meta := fmt.Sprintf("%s%d", p.Base, datasetNID)
	b, err := env.Fetch.Get(ctx, meta, meta)
	if err != nil {
		return res, err
	}
	url, err := CSVURL(b)
	if err != nil {
		return res, err
	}
	if b, err = env.Fetch.Get(ctx, url, url); err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	data, err := Parse(b, counties)
	if err != nil {
		return res, err
	}
	perYear := map[int]int{}
	hasTotal := map[int]bool{}
	for _, r := range data {
		y := r[0].(int)
		if r[1] == "TW" {
			hasTotal[y] = true
		} else {
			perYear[y]++
		}
	}
	if len(perYear) == 0 {
		return res, errors.New("汽機車數沒有任何縣市資料")
	}
	for y, n := range perYear {
		if n < 20 || !hasTotal[y] {
			return res, fmt.Errorf("汽機車數 %d 年只有 %d 個縣市", y, n)
		}
	}
	res.RowsFetched = len(data)

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.vehicle_county (year, area, cars, passenger_cars, buses_trucks, motorcycles) VALUES`,
		data, `ON CONFLICT (year, area) DO UPDATE SET cars = EXCLUDED.cars, passenger_cars = EXCLUDED.passenger_cars,
		buses_trucks = EXCLUDED.buses_trucks, motorcycles = EXCLUDED.motorcycles`)
	if err != nil {
		return res, fmt.Errorf("insert data.vehicle_county: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var latest sql.NullInt64
	if err := env.DB.QueryRowContext(ctx, `SELECT max(year) FROM data.vehicle_county`).Scan(&latest); err != nil {
		return res, err
	}
	if latest.Valid {
		res.ObserveTime(time.Date(int(latest.Int64), 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	}
	return res, nil
}
