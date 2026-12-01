// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package library 抓國立公共資訊圖書館的公共圖書館統計。
package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// DefaultURL 的 %d 是西元年。
const DefaultURL = "https://publibstat.nlpi.edu.tw/api/API/ConsolidationData?Year=%d"

const DefaultFirstYear = 2011

const day = 24 * time.Hour

// 最近幾年每次都重抓
const refreshYears = 2

// 新北市、臺中市、南投縣另有不含國立圖書館的列，改用這一列
const nationalExcluded = "(不含國立館)"

var ErrNotPublished = errors.New("公共圖書館統計該年資料尚未開放")

type Pipeline struct {
	URL       string
	FirstYear int
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "library_county",
		Name:         "公共圖書館統計（各縣市每年）",
		SourceAgency: "國立公共資訊圖書館",
		SourceURL:    "https://data.gov.tw/dataset/6425",
		UpdateFreq:   365 * day,
		StaleAfter:   640 * day,
	}
}

func text(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return ""
}

func num(rec map[string]any, key string) *int64 {
	v, err := pipeline.ParseNumber(text(rec[key]))
	if err != nil || v == nil || *v < 0 {
		return nil
	}
	n := int64(*v)
	return &n
}

func sum(vs ...*int64) *int64 {
	var out *int64
	for _, v := range vs {
		if v == nil {
			continue
		}
		if out == nil {
			out = new(int64)
		}
		*out += *v
	}
	return out
}

// Parse 讀一年的資料。回傳 year, county_code, libraries, population, books, borrowers, loans, ebook_loans, events, event_attendance。
func Parse(b []byte, year int, counties *pipeline.Counties) ([][]any, []string, error) {
	b = pipeline.StripBOM(b)
	var recs []map[string]any
	if err := json.Unmarshal(b, &recs); err != nil {
		var msg string
		if json.Unmarshal(b, &msg) == nil {
			return nil, nil, ErrNotPublished
		}
		return nil, nil, fmt.Errorf("decode 公共圖書館統計 %d: %w", year, err)
	}
	if len(recs) == 0 {
		return nil, nil, ErrNotPublished
	}
	for _, k := range []string{"縣市別", "服務轄區人口數", "全年圖書資訊借閱冊數"} {
		if _, ok := recs[0][k]; !ok {
			return nil, nil, fmt.Errorf("公共圖書館統計少了欄位 %s", k)
		}
	}
	prefix := strconv.Itoa(year) + "-"
	names := make([]string, len(recs))
	excluded := map[string]bool{}
	for i, rec := range recs {
		name, ok := strings.CutPrefix(text(rec["縣市別"]), prefix)
		if !ok {
			return nil, nil, fmt.Errorf("公共圖書館統計 %d 年出現「%s」", year, text(rec["縣市別"]))
		}
		names[i] = name
		if base, ok := strings.CutSuffix(name, nationalExcluded); ok {
			excluded[base] = true
		} else if strings.ContainsAny(name, "(（") {
			return nil, nil, fmt.Errorf("公共圖書館統計 %d 年出現「%s」", year, name)
		}
	}
	var out [][]any
	var warnings []string
	var total *int64
	var counted int64
	for i, rec := range recs {
		name := names[i]
		loans := num(rec, "全年圖書資訊借閱冊數")
		if name == "全國" {
			total = loans
			continue
		}
		base, isExcluded := strings.CutSuffix(name, nationalExcluded)
		if !isExcluded {
			if loans != nil {
				counted += *loans
			}
			if excluded[name] {
				continue
			}
		}
		name = base
		code, ok := counties.Code(name)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("縣市「%s」無法辨識", name))
			continue
		}
		pop := num(rec, "服務轄區人口數")
		if pop == nil || *pop == 0 || loans == nil {
			warnings = append(warnings, fmt.Sprintf("%d 年 %s 沒有人口數或借閱冊數", year, name))
			continue
		}
		out = append(out, []any{year, code,
			sum(num(rec, "圖書館數 總館(所)"), num(rec, "分館(所)"), num(rec, "區館(所)")),
			*pop, num(rec, "圖書(冊數)"), num(rec, "全年圖書資訊借閱人次"), *loans,
			num(rec, "年度電子書刊借閱冊數"), num(rec, "全年推廣活動(場次)"), num(rec, "全年推廣活動(人次)")})
	}
	if total != nil && *total != counted {
		warnings = append(warnings, fmt.Sprintf("%d 年含國立館的各縣市借閱冊數加總 %d 和全國 %d 不同", year, counted, *total))
	}
	return out, warnings, nil
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	first := p.FirstYear
	if first == 0 {
		first = DefaultFirstYear
	}
	have := map[int]bool{}
	rows, err := env.DB.QueryContext(ctx, `SELECT DISTINCT year FROM data.library_county`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var y int
		if err := rows.Scan(&y); err != nil {
			rows.Close()
			return res, err
		}
		have[y] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}

	now := env.Now().In(pipeline.Taipei).Year()
	var data [][]any
	var years []int
	for y := first; y <= now; y++ {
		if have[y] && y < now-refreshYears {
			continue
		}
		u := fmt.Sprintf(p.URL, y)
		b, err := env.Fetch.Get(ctx, u, u)
		if err != nil {
			return res, err
		}
		r, warnings, err := Parse(b, y, counties)
		if errors.Is(err, ErrNotPublished) {
			if y < now-1 {
				res.Warnf("公共圖書館統計 %d 年沒有資料", y)
			}
			continue
		}
		if err != nil {
			return res, err
		}
		res.Warnings = append(res.Warnings, warnings...)
		if len(r) < 20 {
			return res, fmt.Errorf("公共圖書館統計 %d 年只有 %d 個縣市", y, len(r))
		}
		data = append(data, r...)
		years = append(years, y)
	}
	res.RowsFetched = len(data)
	if len(data) == 0 && len(have) == 0 {
		return res, fmt.Errorf("公共圖書館統計是空的")
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for _, y := range years {
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.library_county WHERE year = $1`, y); err != nil {
			return res, err
		}
	}
	if len(data) > 0 {
		res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
			`INSERT INTO data.library_county (year, county_code, libraries, population, books, borrowers, loans, ebook_loans, events, event_attendance) VALUES`,
			data, ``)
		if err != nil {
			return res, fmt.Errorf("insert data.library_county: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var latest *int
	if err := env.DB.QueryRowContext(ctx, `SELECT max(year) FROM data.library_county`).Scan(&latest); err != nil {
		return res, err
	}
	if latest != nil {
		res.ObserveTime(time.Date(*latest, 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	}
	return res, nil
}
