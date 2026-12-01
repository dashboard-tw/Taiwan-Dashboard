// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package eduresource

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 全國立案短期補習班基本資料（data.gov.tw 16461），每個縣市一個檔案
const DefaultCramURL = "https://bsb.kh.edu.tw/afterschool/opendata/afterschool_json.jsp?city=%s"

var DefaultCramCities = []string{"24", "20", "21", "33", "35", "36", "37", "42", "47", "55", "49",
	"52", "53", "62", "70", "87", "39", "38", "89", "69", "82", "83"}

type CramCount struct {
	County   string
	Category string
	Schools  int
}

// ParseCram counts schools by county and category. Names, addresses and emails are dropped.
func ParseCram(body []byte) ([]CramCount, error) {
	body = bytes.TrimSpace(pipeline.StripBOM(body))
	if len(body) == 0 {
		return nil, errors.New("補習班資料是空的")
	}
	var list []map[string]any
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, fmt.Errorf("decode cram schools: %w", err)
	}
	type key struct{ county, category string }
	counts := map[key]int{}
	for _, r := range list {
		county, _ := r["地區縣市"].(string)
		category, _ := r["短期補習班類別"].(string)
		county = strings.TrimSuffix(strings.TrimSpace(county), "政府")
		category = strings.TrimSpace(category)
		if county == "" {
			continue
		}
		if category == "" {
			category = "其他"
		}
		counts[key{county, category}]++
	}
	out := make([]CramCount, 0, len(counts))
	for k, n := range counts {
		out = append(out, CramCount{County: k.county, Category: k.category, Schools: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].County != out[j].County {
			return out[i].County < out[j].County
		}
		return out[i].Category < out[j].Category
	})
	return out, nil
}

type CramPipeline struct {
	URL    string // 含一個 %s，填入縣市參數
	Cities []string
}

func (p *CramPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "cram_school",
		Name:         "各縣市立案短期補習班家數",
		SourceAgency: "教育部",
		SourceURL:    "https://data.gov.tw/dataset/16461",
		UpdateFreq:   7 * 24 * time.Hour,
		StaleAfter:   21 * 24 * time.Hour,
	}
}

func (p *CramPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	byCounty := map[string][][]any{}
	unknown := map[string]bool{}
	for _, city := range p.Cities {
		u := fmt.Sprintf(p.URL, city)
		body, err := env.Fetch.Get(ctx, u, u)
		if err != nil {
			res.Warnf("縣市 %s 的補習班資料抓不到：%v", city, err)
			continue
		}
		list, err := ParseCram(body)
		if err != nil {
			res.Warnf("縣市 %s 的補習班資料讀不到：%v", city, err)
			continue
		}
		for _, c := range list {
			res.RowsFetched += c.Schools
			code, ok := counties.Code(c.County)
			if !ok {
				if !unknown[c.County] {
					unknown[c.County] = true
					res.Warnf("縣市「%s」對不到縣市代碼", c.County)
				}
				continue
			}
			byCounty[code] = append(byCounty[code], []any{code, c.Category, c.Schools})
		}
	}
	if len(byCounty) < len(p.Cities)/2 {
		return res, fmt.Errorf("只抓到 %d 個縣市的補習班資料", len(byCounty))
	}
	codes := make([]string, 0, len(byCounty))
	var rows [][]any
	for code, r := range byCounty {
		codes = append(codes, code)
		rows = append(rows, r...)
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.cram_school_county WHERE county_code = ANY($1)`, codes); err != nil {
		return res, fmt.Errorf("clear cram schools: %w", err)
	}
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.cram_school_county (county_code, category, schools) VALUES`, rows, ``)
	if err != nil {
		return res, fmt.Errorf("insert cram schools: %w", err)
	}
	res.RowsInserted = n
	res.ObserveTime(env.Now())
	return res, tx.Commit()
}
