// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package jobs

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

const day = 24 * time.Hour

const monthNID = 61116

// 保留最近三個年度
const monthKeepYears = 3

type MonthPipeline struct{ Base string }

func (p *MonthPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "job_service_month", Name: "公立就業服務機構求職求才人數（全國每月）",
		SourceAgency: "勞動部勞動力發展署", SourceURL: "https://data.gov.tw/dataset/61116",
		UpdateFreq: 30 * day, StaleAfter: 75 * day}
}

type MonthRow struct {
	Month    time.Time
	Seekers  float64
	Openings float64
	Ratio    *float64
}

// ParseMonth 讀一個年度的檔案，每列一個月份。
func ParseMonth(b []byte) ([]MonthRow, error) {
	hdr, rows, err := readCSV(b)
	if err != nil {
		return nil, err
	}
	for _, h := range []string{"年度", "月份", "新登記求職人數", "新登記求才人數", "求供倍數"} {
		if _, ok := hdr[h]; !ok {
			return nil, fmt.Errorf("就業服務人數統計少了欄位 %s", h)
		}
	}
	var out []MonthRow
	for _, rec := range rows {
		y, err1 := strconv.Atoi(col(rec, hdr, "年度"))
		m, err2 := strconv.Atoi(col(rec, hdr, "月份"))
		if err1 != nil || err2 != nil || m < 1 || m > 12 {
			continue
		}
		if y < 1911 {
			y += 1911
		}
		seekers, _ := pipeline.ParseNumber(col(rec, hdr, "新登記求職人數"))
		openings, _ := pipeline.ParseNumber(col(rec, hdr, "新登記求才人數"))
		if seekers == nil || openings == nil {
			continue
		}
		ratio, _ := pipeline.ParseNumber(col(rec, hdr, "求供倍數"))
		out = append(out, MonthRow{time.Date(y, time.Month(m), 1, 0, 0, 0, 0, pipeline.Taipei), *seekers, *openings, ratio})
	}
	if len(out) == 0 {
		return nil, errors.New("就業服務人數統計沒有資料列")
	}
	return out, nil
}

var monthFileRe = regexp.MustCompile(`(\d{2,3})年(\d{1,2})月\s*$`)

func (p *MonthPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	list, err := distributions(ctx, env, p.Base, monthNID)
	if err != nil {
		return res, err
	}
	type file struct {
		month int
		url   string
	}
	latest := map[int]file{}
	for _, d := range list {
		if d.Format != "CSV" {
			continue
		}
		m := monthFileRe.FindStringSubmatch(d.Desc)
		if m == nil {
			continue
		}
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		y += 1911
		if f, ok := latest[y]; !ok || mo > f.month {
			latest[y] = file{mo, d.URL}
		}
	}
	if len(latest) == 0 {
		return res, fmt.Errorf("資料集 %d 找不到月份檔", monthNID)
	}
	var years []int
	for y := range latest {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))
	if len(years) > monthKeepYears {
		years = years[:monthKeepYears]
	}

	have := map[int]int{}
	rows, err := env.DB.QueryContext(ctx, `SELECT extract(year FROM month)::int, count(*) FROM data.job_service_month GROUP BY 1`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var y, n int
		if err := rows.Scan(&y, &n); err != nil {
			rows.Close()
			return res, err
		}
		have[y] = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}

	var data [][]any
	for i, y := range years {
		f := latest[y]
		if i > 0 && f.month == 12 && have[y] >= 12 {
			continue
		}
		b, err := env.Fetch.Get(ctx, f.url, f.url)
		if err != nil {
			return res, err
		}
		list, err := ParseMonth(b)
		if err != nil {
			return res, fmt.Errorf("%d 年: %w", y, err)
		}
		for _, r := range list {
			if r.Month.Year() != y {
				return res, fmt.Errorf("%d 年的檔案出現 %s", y, r.Month.Format("2006-01"))
			}
			data = append(data, []any{r.Month.Format(time.DateOnly), r.Seekers, r.Openings, r.Ratio})
		}
	}
	res.RowsFetched = len(data)

	since := fmt.Sprintf("%d-01-01", years[len(years)-1])
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.job_service_month WHERE month < $1`, since); err != nil {
		return res, err
	}
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.job_service_month (month, seekers, openings, ratio) VALUES`, data,
		`ON CONFLICT (month) DO UPDATE SET seekers = EXCLUDED.seekers, openings = EXCLUDED.openings, ratio = EXCLUDED.ratio`)
	if err != nil {
		return res, fmt.Errorf("insert data.job_service_month: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var last sql.NullTime
	if err := env.DB.QueryRowContext(ctx, `SELECT max(month)::timestamp FROM data.job_service_month`).Scan(&last); err != nil {
		return res, err
	}
	if last.Valid {
		t := last.Time
		res.ObserveTime(time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, pipeline.Taipei).AddDate(0, 1, -1))
	}
	return res, nil
}

type dist struct {
	Format, URL, Desc string
}

func distributions(ctx context.Context, env pipeline.Env, base string, nid int) ([]dist, error) {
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
				Desc   string `json:"resourceDescription"`
			} `json:"distribution"`
		} `json:"result"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &d); err != nil {
		return nil, fmt.Errorf("decode dataset %d: %w", nid, err)
	}
	var out []dist
	for _, x := range d.Result.Distribution {
		out = append(out, dist{strings.ToUpper(x.Format), x.URL, strings.TrimSpace(x.Desc)})
	}
	return out, nil
}

// readCSV 回傳表頭位置與資料列。表頭去掉「（人次）」這類註記。
func readCSV(b []byte) (map[string]int, [][]string, error) {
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
	hdr := map[string]int{}
	for i, h := range all[0] {
		h = strings.TrimSpace(h)
		if j := strings.Index(h, "（"); j > 0 {
			h = h[:j]
		}
		hdr[h] = i
	}
	return hdr, all[1:], nil
}

func col(rec []string, hdr map[string]int, name string) string {
	i, ok := hdr[name]
	if !ok || i >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[i])
}
