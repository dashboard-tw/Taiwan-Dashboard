// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package laborins 抓勞動部勞工保險局的勞工保險投保人數，按縣市、月投保薪資等級與性別。
package laborins

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DataGovBase = "https://data.gov.tw/api/v2/rest/dataset/"

const datasetNID = 119861

const day = 24 * time.Hour

type Pipeline struct{ Base string }

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "labor_insurance", Name: "勞工保險投保人數（按縣市、投保薪資與性別）",
		SourceAgency: "勞動部勞工保險局", SourceURL: "https://data.gov.tw/dataset/119861",
		UpdateFreq: 365 * day, StaleAfter: 600 * day}
}

type Row struct {
	Year    int
	County  string
	Sex     string
	Grade   int
	Insured int
}

// Parse 讀一個年度的檔案。地區別對不到縣市的列略過並回傳名稱。
func Parse(b []byte, counties *pipeline.Counties) ([]Row, []string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	all, err := r.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(all) == 0 {
		return nil, nil, errors.New("勞保投保人數 CSV 是空的")
	}
	hdr := map[string]int{}
	for i, h := range all[0] {
		hdr[strings.TrimSpace(h)] = i
	}
	for _, h := range []string{"年度", "地區別", "月投保薪資等級", "性別", "投保人數"} {
		if _, ok := hdr[h]; !ok {
			return nil, nil, fmt.Errorf("勞保投保人數少了欄位 %s", h)
		}
	}
	col := func(rec []string, name string) string {
		i := hdr[name]
		if i >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[i])
	}
	type key struct {
		county, sex string
		grade       int
	}
	idx := map[key]int{}
	var out []Row
	var unknown []string
	seenUnknown := map[string]bool{}
	for _, rec := range all[1:] {
		y, err := strconv.Atoi(col(rec, "年度"))
		if err != nil {
			continue
		}
		if y < 1911 {
			y += 1911
		}
		name := col(rec, "地區別")
		code, ok := counties.Code(name)
		if !ok {
			if name != "" && !seenUnknown[name] {
				seenUnknown[name] = true
				unknown = append(unknown, name)
			}
			continue
		}
		sex := strings.ToUpper(col(rec, "性別"))
		if sex != "F" && sex != "M" {
			continue
		}
		g, _ := pipeline.ParseNumber(col(rec, "月投保薪資等級"))
		n, _ := pipeline.ParseNumber(col(rec, "投保人數"))
		if g == nil || n == nil || *g <= 0 {
			continue
		}
		k := key{code, sex, int(*g)}
		if i, ok := idx[k]; ok {
			if out[i].Year != y {
				return nil, nil, fmt.Errorf("同一個檔案出現 %d 和 %d 年", out[i].Year, y)
			}
			out[i].Insured += int(*n)
			continue
		}
		idx[k] = len(out)
		out = append(out, Row{y, code, sex, int(*g), int(*n)})
	}
	if len(out) == 0 {
		return nil, unknown, errors.New("勞保投保人數沒有資料列")
	}
	return out, unknown, nil
}

var yearRe = regexp.MustCompile(`^(\d{2,3})年$`)

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	files, err := yearFiles(ctx, env, p.Base)
	if err != nil {
		return res, err
	}
	var years []int
	for y := range files {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))

	have := map[int]bool{}
	rows, err := env.DB.QueryContext(ctx, `SELECT DISTINCT year FROM data.labor_insurance`)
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
	data := map[int][][]any{}
	for i, y := range years {
		if i > 0 && have[y] {
			continue
		}
		u := files[y]
		b, err := env.Fetch.Get(ctx, u, u)
		if err != nil {
			return res, err
		}
		list, unknown, err := Parse(b, counties)
		if err != nil {
			return res, fmt.Errorf("%d 年: %w", y, err)
		}
		if len(unknown) > 0 {
			res.Warnf("%d 年有對不到縣市的地區別：%s", y, strings.Join(unknown, "、"))
		}
		for _, r := range list {
			if r.Year != y {
				return res, fmt.Errorf("%d 年的檔案出現 %d 年", y, r.Year)
			}
			data[y] = append(data[y], []any{r.Year, r.County, r.Sex, r.Grade, r.Insured})
		}
		res.RowsFetched += len(list)
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for y, d := range data {
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.labor_insurance WHERE year = $1`, y); err != nil {
			return res, err
		}
		n, err := pipeline.InsertRows(ctx, tx,
			`INSERT INTO data.labor_insurance (year, county_code, sex, wage_grade, insured) VALUES`, d, ``)
		if err != nil {
			return res, fmt.Errorf("insert data.labor_insurance: %w", err)
		}
		res.RowsInserted += n
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var last sql.NullInt64
	if err := env.DB.QueryRowContext(ctx, `SELECT max(year) FROM data.labor_insurance`).Scan(&last); err != nil {
		return res, err
	}
	if last.Valid {
		res.ObserveTime(time.Date(int(last.Int64), 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	}
	return res, nil
}

func yearFiles(ctx context.Context, env pipeline.Env, base string) (map[int]string, error) {
	u := fmt.Sprintf("%s%d", base, datasetNID)
	b, err := env.Fetch.Get(ctx, u, u)
	if err != nil {
		return nil, err
	}
	var d struct {
		Result struct {
			Distribution []struct {
				Format string `json:"resourceFormat"`
				URL    string `json:"resourceDownloadUrl"`
				Desc   string `json:"resourceDescription"`
			} `json:"distribution"`
		} `json:"result"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &d); err != nil {
		return nil, fmt.Errorf("decode dataset %d: %w", datasetNID, err)
	}
	out := map[int]string{}
	for _, x := range d.Result.Distribution {
		if !strings.EqualFold(x.Format, "CSV") {
			continue
		}
		m := yearRe.FindStringSubmatch(strings.TrimSpace(x.Desc))
		if m == nil {
			continue
		}
		y, _ := strconv.Atoi(m[1])
		out[y+1911] = x.URL
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("資料集 %d 找不到年度檔", datasetNID)
	}
	return out, nil
}
