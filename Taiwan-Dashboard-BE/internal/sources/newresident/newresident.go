// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package newresident 抓教育部統計處的新住民子女就讀國中小學生數。
package newresident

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

const (
	DataGovBase = "https://data.gov.tw/api/v2/rest/dataset/"
	datasetNID  = 46320
	day         = 24 * time.Hour
)

// 一列：縣市或國籍的國小、國中男女人數
type Row struct {
	SchoolYear int
	Kind       string // county 或 nationality
	Name       string
	Level      string // elementary 或 junior
	Male       int
	Female     int
}

// Parse 讀「國籍別/縣市別」的 CSV。幼兒園欄位不讀。
func Parse(b []byte) ([]Row, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	all, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(all) < 2 {
		return nil, errors.New("新住民子女學生數是空的")
	}
	col := map[string]int{}
	for i, h := range all[0] {
		col[strings.TrimSpace(h)] = i
	}
	need := []string{"學年度", "國籍別/縣市別", "國小男小計", "國小女小計", "國中男小計", "國中女小計"}
	for _, n := range need {
		if _, ok := col[n]; !ok {
			return nil, errors.New("新住民子女學生數的欄位格式改變了")
		}
	}
	cell := func(rec []string, name string) string {
		i := col[name]
		if i >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[i])
	}
	num := func(s string) (int, bool) {
		v, err := pipeline.ParseNumber(s)
		if err != nil || v == nil || *v < 0 {
			return 0, false
		}
		return int(*v), true
	}
	var out []Row
	for _, rec := range all[1:] {
		year, err := strconv.Atoi(cell(rec, "學年度"))
		if err != nil || year < 80 || year > 300 {
			continue
		}
		label := cell(rec, "國籍別/縣市別")
		var kind, name string
		if n, ok := strings.CutPrefix(label, "縣市別"); ok {
			kind, name = "county", n
		} else if n, ok := strings.CutPrefix(label, "國籍別"); ok {
			kind, name = "nationality", n
		} else {
			continue
		}
		if name == "" {
			continue
		}
		for _, lv := range []struct{ level, prefix string }{{"elementary", "國小"}, {"junior", "國中"}} {
			m, ok1 := num(cell(rec, lv.prefix+"男小計"))
			f, ok2 := num(cell(rec, lv.prefix+"女小計"))
			if !ok1 || !ok2 {
				continue
			}
			out = append(out, Row{year, kind, name, lv.level, m, f})
		}
	}
	return out, nil
}

type Pipeline struct{ Base string }

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "new_resident_students",
		Name:         "新住民子女就讀國中小學生數",
		SourceAgency: "教育部統計處",
		SourceURL:    "https://data.gov.tw/dataset/46320",
		UpdateFreq:   365 * day,
		StaleAfter:   550 * day,
	}
}

func csvURL(ctx context.Context, env pipeline.Env, base string) (string, error) {
	u := fmt.Sprintf("%s%d", base, datasetNID)
	b, err := env.Fetch.Get(ctx, u, u)
	if err != nil {
		return "", err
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
		return "", fmt.Errorf("decode dataset %d: %w", datasetNID, err)
	}
	for _, x := range d.Result.Distribution {
		if strings.ToUpper(strings.TrimSpace(x.Format)) == "CSV" && strings.TrimSpace(x.URL) != "" {
			return strings.TrimSpace(x.URL), nil
		}
	}
	return "", fmt.Errorf("資料集 %d 沒有 CSV", datasetNID)
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	u, err := csvURL(ctx, env, p.Base)
	if err != nil {
		return res, err
	}
	b, err := env.Fetch.Get(ctx, u, u)
	if err != nil {
		return res, err
	}
	rows, err := Parse(b)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(rows)
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var byCounty, byNat [][]any
	years := map[int]bool{}
	countyYears := map[int]map[string]bool{}
	unknown := map[string]bool{}
	for _, r := range rows {
		years[r.SchoolYear] = true
		if r.Kind == "nationality" {
			byNat = append(byNat, []any{r.SchoolYear, r.Name, r.Level, r.Male, r.Female})
			continue
		}
		code, ok := counties.Code(r.Name)
		if !ok {
			if !unknown[r.Name] {
				unknown[r.Name] = true
				res.Warnf("縣市「%s」對不到縣市代碼", r.Name)
			}
			continue
		}
		if countyYears[r.SchoolYear] == nil {
			countyYears[r.SchoolYear] = map[string]bool{}
		}
		countyYears[r.SchoolYear][code] = true
		byCounty = append(byCounty, []any{r.SchoolYear, code, r.Level, r.Male, r.Female})
	}
	if len(byCounty) == 0 || len(byNat) == 0 {
		return res, errors.New("新住民子女學生數是空的")
	}
	latest := 0
	for y := range years {
		latest = max(latest, y)
	}
	if n := len(countyYears[latest]); n < 20 {
		return res, fmt.Errorf("新住民子女學生數 %d 學年度只有 %d 個縣市", latest, n)
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for y := range years {
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.new_resident_county WHERE school_year = $1`, y); err != nil {
			return res, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.new_resident_nationality WHERE school_year = $1`, y); err != nil {
			return res, err
		}
	}
	n1, err := pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.new_resident_county (school_year, county_code, level, male, female) VALUES`, byCounty,
		`ON CONFLICT (school_year, county_code, level) DO UPDATE SET male = EXCLUDED.male, female = EXCLUDED.female`)
	if err != nil {
		return res, fmt.Errorf("insert data.new_resident_county: %w", err)
	}
	n2, err := pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.new_resident_nationality (school_year, nationality, level, male, female) VALUES`, byNat,
		`ON CONFLICT (school_year, nationality, level) DO UPDATE SET male = EXCLUDED.male, female = EXCLUDED.female`)
	if err != nil {
		return res, fmt.Errorf("insert data.new_resident_nationality: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	res.RowsInserted = n1 + n2
	// 學年度從 8 月開始
	res.ObserveTime(time.Date(latest+1911, 9, 1, 0, 0, 0, 0, pipeline.Taipei))
	return res, nil
}
