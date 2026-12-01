// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package migrant 抓勞動部的產業及社福移工人數。
package migrant

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DataGovBase = "https://data.gov.tw/api/v2/rest/dataset/"

const (
	countyNID = 41881
	sectorNID = 41880
	day       = 24 * time.Hour
)

func distributions(ctx context.Context, env pipeline.Env, base string, nid int) ([]string, error) {
	u := fmt.Sprintf("%s%d", base, nid)
	b, err := env.Fetch.Get(ctx, u, u)
	if err != nil {
		return nil, err
	}
	var d struct {
		Result struct {
			Distribution []struct {
				Format string `json:"resourceFormat"`
				URL    string `json:"resourceDownloadUrl"`
			} `json:"distribution"`
		} `json:"result"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &d); err != nil {
		return nil, fmt.Errorf("decode dataset %d: %w", nid, err)
	}
	seen := map[string]bool{}
	var out []string
	for _, x := range d.Result.Distribution {
		url := strings.TrimSpace(x.URL)
		if strings.ToUpper(strings.TrimSpace(x.Format)) != "CSV" || url == "" || seen[url] {
			continue
		}
		seen[url] = true
		out = append(out, url)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("資料集 %d 沒有 CSV", nid)
	}
	return out, nil
}

func readCSV(b []byte) ([]string, [][]string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	all, err := r.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(all) == 0 {
		return nil, nil, errors.New("CSV 是空的")
	}
	hdr := make([]string, len(all[0]))
	for i, h := range all[0] {
		hdr[i] = strings.TrimSpace(h)
	}
	return hdr, all[1:], nil
}

func number(s string) (int, bool) {
	v, err := pipeline.ParseNumber(s)
	if err != nil || v == nil || *v < 0 {
		return 0, false
	}
	return int(*v), true
}

// rocYear 把民國年轉成西元年。
func rocYear(s string) (int, bool) {
	y, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || y < 80 || y > 300 {
		return 0, false
	}
	return y + 1911, true
}

func indexOf(hdr []string, name string) int {
	for i, h := range hdr {
		if h == name {
			return i
		}
	}
	return -1
}

func cell(rec []string, i int) string {
	if i < 0 || i >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[i])
}

func countyCodes(ctx context.Context, env pipeline.Env) (map[string]bool, error) {
	rows, err := env.DB.QueryContext(ctx, `SELECT code FROM ref.county`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out[c] = true
	}
	return out, rows.Err()
}

func latestYear(years map[int]bool) int {
	m := 0
	for y := range years {
		if y > m {
			m = y
		}
	}
	return m
}

func yearEnd(y int) time.Time {
	return time.Date(y, 12, 31, 0, 0, 0, 0, pipeline.Taipei)
}
