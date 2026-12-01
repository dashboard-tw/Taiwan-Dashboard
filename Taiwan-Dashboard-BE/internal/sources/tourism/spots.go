// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package tourism

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultSpotURL = "https://media.taiwan.net.tw/od/01_PRD/%E6%AD%B7%E5%B9%B4%E5%9C%8B%E5%85%A7%E4%B8%BB%E8%A6%81%E8%A7%80%E5%85%89%E9%81%8A%E6%86%A9%E6%93%9A%E9%BB%9E%E9%81%8A%E5%AE%A2%E4%BA%BA%E6%95%B8%E6%9C%88%E5%88%A5%E7%B5%B1%E8%A8%88.csv"

type SpotVisit struct {
	Year, Month                  int
	Area, Spot, Category, County string
	Visitors                     float64
}

type spotKey struct {
	year, month int
	area, spot  string
}

func ParseSpotVisits(b []byte, counties *pipeline.Counties) ([]SpotVisit, int, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	head, err := r.Read()
	if err != nil {
		return nil, 0, fmt.Errorf("遊憩據點表頭：%w", err)
	}
	idx := map[string]int{}
	for i, h := range head {
		idx[strings.TrimSpace(h)] = i
	}
	for _, h := range []string{"年別", "類型", "觀光遊憩區", "細分", "縣市", "1月", "12月"} {
		if _, ok := idx[h]; !ok {
			return nil, 0, fmt.Errorf("遊憩據點少了欄位 %s", h)
		}
	}
	get := func(rec []string, h string) string {
		if i := idx[h]; i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	sums := map[spotKey]*SpotVisit{}
	var order []spotKey
	unknown := 0
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, fmt.Errorf("遊憩據點：%w", err)
		}
		year, err := strconv.Atoi(get(rec, "年別"))
		if err != nil || year < 1990 || year > 2200 {
			continue
		}
		spot := strings.Join(strings.Fields(get(rec, "細分")), " ")
		if spot == "" || spot == "-" {
			continue
		}
		area := strings.Join(strings.Fields(get(rec, "觀光遊憩區")), " ")
		if area == "-" {
			area = ""
		}
		name, _, _ := strings.Cut(get(rec, "縣市"), "\n")
		county, ok := counties.Code(name)
		if !ok {
			unknown++
			continue
		}
		for m := 1; m <= 12; m++ {
			v, err := pipeline.ParseNumber(get(rec, strconv.Itoa(m)+"月"))
			if err != nil || v == nil || *v < 0 {
				continue
			}
			k := spotKey{year, m, area, spot}
			if s, ok := sums[k]; ok {
				s.Visitors += *v
				continue
			}
			sums[k] = &SpotVisit{Year: year, Month: m, Area: area, Spot: spot,
				Category: get(rec, "類型"), County: county, Visitors: *v}
			order = append(order, k)
		}
	}
	out := make([]SpotVisit, 0, len(order))
	for _, k := range order {
		out = append(out, *sums[k])
	}
	return out, unknown, nil
}

type SpotPipeline struct {
	URL string
}

func (p *SpotPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "tourism_spot_visitors",
		Name:         "主要觀光遊憩據點遊客人次（每月）",
		SourceAgency: "交通部觀光署",
		SourceURL:    "https://data.gov.tw/dataset/8116",
		UpdateFreq:   365 * 24 * time.Hour,
		StaleAfter:   900 * 24 * time.Hour,
	}
}

func (p *SpotPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	list, unknown, err := ParseSpotVisits(body, counties)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	if len(list) == 0 {
		return res, fmt.Errorf("遊憩據點遊客人次是空的")
	}
	rows := make([][]any, len(list))
	for i, s := range list {
		rows[i] = []any{s.Year, s.Month, s.Area, s.Spot, s.Category, s.County, s.Visitors}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.tourism_spot_visitors`); err != nil {
		return res, err
	}
	n, err := pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.tourism_spot_visitors (year, month, area, spot, category, county_code, visitors) VALUES`, rows, "")
	if err != nil {
		return res, fmt.Errorf("insert spot visitors: %w", err)
	}
	res.RowsInserted = n
	if unknown > 0 {
		res.Warnf("%d 個遊憩據點對不到縣市", unknown)
	}
	latestYear, latestMonth := 0, 0
	for _, v := range list {
		if v.Year > latestYear || (v.Year == latestYear && v.Month > latestMonth) {
			latestYear, latestMonth = v.Year, v.Month
		}
	}
	res.ObserveTime(time.Date(latestYear, time.Month(latestMonth)+1, 0, 0, 0, 0, 0, pipeline.Taipei))
	return res, tx.Commit()
}
