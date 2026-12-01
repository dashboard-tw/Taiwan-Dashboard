// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package eduresource

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 幼兒園名錄（data.gov.tw 6086），含 104 學年度起的每一學年
const DefaultKindergartenURL = "https://stats.moe.gov.tw/files/opendata/k1_new.csv"

type KindergartenCount struct {
	SchoolYear    int
	County        string
	Operator      string // public、nonprofit、private
	Kindergartens int
}

// ParseKindergartens counts kindergartens by school year, county and operator.
// Non-profit kindergartens are listed as private and are found by name.
func ParseKindergartens(body []byte) ([]KindergartenCount, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read kindergarten header: %w", err)
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.TrimSpace(h)] = i
	}
	for _, need := range []string{"學年度", "學校名稱", "公/私立", "縣市名稱"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("幼兒園名錄少了欄位 %s", need)
		}
	}
	type key struct {
		year             int
		county, operator string
	}
	counts := map[key]int{}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read kindergartens: %w", err)
		}
		get := func(name string) string {
			if i := col[name]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		year, err := strconv.Atoi(get("學年度"))
		if err != nil || year == 0 {
			continue
		}
		county := get("縣市名稱")
		if i := strings.Index(county, "]"); i >= 0 {
			county = strings.TrimSpace(county[i+1:])
		}
		if county == "" {
			continue
		}
		var op string
		switch {
		case get("公/私立") == "公立":
			op = "public"
		case strings.Contains(get("學校名稱"), "非營利"):
			op = "nonprofit"
		default:
			op = "private"
		}
		counts[key{year, county, op}]++
	}
	if len(counts) == 0 {
		return nil, errors.New("幼兒園名錄是空的")
	}
	out := make([]KindergartenCount, 0, len(counts))
	for k, n := range counts {
		out = append(out, KindergartenCount{SchoolYear: k.year, County: k.county, Operator: k.operator, Kindergartens: n})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.SchoolYear != b.SchoolYear {
			return a.SchoolYear < b.SchoolYear
		}
		if a.County != b.County {
			return a.County < b.County
		}
		return a.Operator < b.Operator
	})
	return out, nil
}

type KindergartenPipeline struct{ URL string }

func (p *KindergartenPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "kindergarten",
		Name:         "各縣市公立、非營利與私立幼兒園家數",
		SourceAgency: "教育部統計處",
		SourceURL:    "https://data.gov.tw/dataset/6086",
		UpdateFreq:   365 * 24 * time.Hour,
		StaleAfter:   523 * 24 * time.Hour,
	}
}

func (p *KindergartenPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	list, err := ParseKindergartens(body)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	type key struct {
		year           int
		code, operator string
	}
	sums := map[key]int{}
	unknown := map[string]bool{}
	latest := 0
	for _, c := range list {
		res.RowsFetched += c.Kindergartens
		code, ok := counties.Code(c.County)
		if !ok {
			if !unknown[c.County] {
				unknown[c.County] = true
				res.Warnf("縣市「%s」對不到縣市代碼", c.County)
			}
			continue
		}
		sums[key{c.SchoolYear, code, c.Operator}] += c.Kindergartens
		latest = max(latest, c.SchoolYear)
	}
	rows := make([][]any, 0, len(sums))
	for k, n := range sums {
		rows = append(rows, []any{k.year, k.code, k.operator, n})
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.kindergarten_county (school_year, county_code, operator,
		kindergartens) VALUES`, rows, `ON CONFLICT (school_year, county_code, operator) DO UPDATE SET
		kindergartens = EXCLUDED.kindergartens
		WHERE data.kindergarten_county.kindergartens IS DISTINCT FROM EXCLUDED.kindergartens`)
	if err != nil {
		return res, fmt.Errorf("upsert kindergartens: %w", err)
	}
	res.RowsInserted = n
	// 學年度從 8 月開始
	res.ObserveTime(time.Date(latest+1911, 9, 1, 0, 0, 0, 0, pipeline.Taipei))
	return res, tx.Commit()
}
