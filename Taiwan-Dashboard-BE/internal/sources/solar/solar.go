// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package solar

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 台電各縣市再生能源別購入情形，每年 12 月底累計。
const DefaultURL = "https://service.taipower.com.tw/data/opendata/apply/file/d007011/001.csv"

const day = 24 * time.Hour

var sources = []struct{ id, prefix string }{
	{"solar", "太陽光電"},
	{"wind", "風力"},
	{"other", "其他(含水力)"},
}

type Row struct {
	Year       int
	County     string
	Source     string
	Cases      int
	CapacityKW float64
	KWh        int64
}

func countyName(s string) string {
	if i := strings.IndexAny(s, "(（"); i >= 0 {
		s = s[:i]
	}
	return pipeline.NormalizeCountyText(s)
}

// Parse 讀台電的 CSV。縣市對不到的名稱放在 unknown。
func Parse(b []byte, counties *pipeline.Counties) (rows []Row, unknown []string, err error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	head, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("read renewable county header: %w", err)
	}
	idx := map[string]int{}
	for i, h := range head {
		idx[strings.TrimSpace(h)] = i
	}
	need := []string{"年度", "縣市"}
	for _, s := range sources {
		need = append(need, s.prefix+"件數", s.prefix+"躉購容量(KW)", s.prefix+"本年累計購電度數(度)")
	}
	for _, h := range need {
		if _, ok := idx[h]; !ok {
			return nil, nil, fmt.Errorf("各縣市再生能源購入情形少了欄位 %s", h)
		}
	}
	seen := map[string]bool{}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("read renewable county: %w", err)
		}
		get := func(h string) string {
			if i := idx[h]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		roc, err := strconv.Atoi(get("年度"))
		if err != nil || roc < 90 {
			continue
		}
		name := countyName(get("縣市"))
		code, ok := counties.Code(name)
		if !ok && name == "臺中縣" {
			code, ok = counties.Code("臺中市")
		}
		if !ok {
			if !seen[name] {
				seen[name] = true
				unknown = append(unknown, name)
			}
			continue
		}
		for _, s := range sources {
			cases, err := num(get(s.prefix + "件數"))
			if err != nil {
				return nil, nil, fmt.Errorf("%d 年 %s %s件數：%w", roc+1911, name, s.prefix, err)
			}
			kw, err := num(get(s.prefix + "躉購容量(KW)"))
			if err != nil {
				return nil, nil, fmt.Errorf("%d 年 %s %s容量：%w", roc+1911, name, s.prefix, err)
			}
			kwh, err := num(get(s.prefix + "本年累計購電度數(度)"))
			if err != nil {
				return nil, nil, fmt.Errorf("%d 年 %s %s度數：%w", roc+1911, name, s.prefix, err)
			}
			rows = append(rows, Row{Year: roc + 1911, County: code, Source: s.id,
				Cases: int(cases), CapacityKW: kw, KWh: int64(math.Round(kwh))})
		}
	}
	return rows, unknown, nil
}

func num(s string) (float64, error) {
	v, err := pipeline.ParseNumber(s)
	if err != nil {
		return 0, err
	}
	if v == nil {
		return 0, nil
	}
	if *v < 0 {
		return 0, fmt.Errorf("負數 %q", s)
	}
	return *v, nil
}

type Pipeline struct{ URL string }

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "renewable_county",
		Name:         "各縣市再生能源躉購容量與購電量（每年）",
		SourceAgency: "台灣電力公司",
		SourceURL:    "https://data.gov.tw/dataset/29936",
		UpdateFreq:   365 * day,
		StaleAfter:   900 * day,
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
	latest := 0
	perYear := map[int]int{}
	for _, r := range rows {
		perYear[r.Year]++
		latest = max(latest, r.Year)
	}
	if latest == 0 {
		return res, errors.New("各縣市再生能源購入情形是空的")
	}
	if n := perYear[latest] / len(sources); n < 20 {
		return res, fmt.Errorf("%d 年只有 %d 個縣市", latest, n)
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for _, r := range rows {
		x, err := tx.ExecContext(ctx, `
			INSERT INTO data.renewable_county (year, county_code, source, cases, capacity_kw, purchased_kwh)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (year, county_code, source) DO UPDATE SET cases = EXCLUDED.cases,
			    capacity_kw = EXCLUDED.capacity_kw, purchased_kwh = EXCLUDED.purchased_kwh, ingested_at = now()
			WHERE (data.renewable_county.cases, data.renewable_county.capacity_kw, data.renewable_county.purchased_kwh)
			      IS DISTINCT FROM (EXCLUDED.cases, EXCLUDED.capacity_kw, EXCLUDED.purchased_kwh)`,
			r.Year, r.County, r.Source, r.Cases, r.CapacityKW, r.KWh)
		if err != nil {
			return res, fmt.Errorf("upsert renewable_county %d %s %s: %w", r.Year, r.County, r.Source, err)
		}
		n, _ := x.RowsAffected()
		res.RowsInserted += int(n)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var y sql.NullInt64
	if err := env.DB.QueryRowContext(ctx, `SELECT max(year) FROM data.renewable_county`).Scan(&y); err != nil {
		return res, err
	}
	if y.Valid {
		res.ObserveTime(time.Date(int(y.Int64), 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	}
	return res, nil
}
