// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package ltcstat 抓衛生福利部社會及家庭署的老人福利機構統計。
package ltcstat

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DataGovBase = "https://data.gov.tw/api/v2/rest/dataset/"

const (
	elderHomeNID = 8572
	historyNID   = 161626
	day          = 24 * time.Hour
)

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
		out = append(out, dist{strings.ToUpper(strings.TrimSpace(x.Format)), strings.TrimSpace(x.URL), strings.TrimSpace(x.Desc)})
	}
	return out, nil
}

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
		hdr[strings.TrimSpace(h)] = i
	}
	return hdr, all[1:], nil
}

func cell(rec []string, hdr map[string]int, name string) string {
	if i, ok := hdr[name]; ok && i < len(rec) {
		return strings.TrimSpace(rec[i])
	}
	return ""
}

func count(s string) int {
	v, err := pipeline.ParseNumber(s)
	if err != nil || v == nil || *v < 0 {
		return 0
	}
	return int(*v)
}

var periodRe = regexp.MustCompile(`截至(\d{2,3})年(\d{1,2})月`)

// ElderHomePeriod 從檔名「…(截至115年6月).csv」取出統計截止日，回傳該月最後一天。
func ElderHomePeriod(rawURL string) (string, bool) {
	s, err := url.PathUnescape(rawURL)
	if err != nil {
		s = rawURL
	}
	m := periodRe.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	y, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	if mo < 1 || mo > 12 {
		return "", false
	}
	return time.Date(y+1911, time.Month(mo)+1, 0, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly), true
}

type ElderHome struct {
	Homes, Beds, LTC, Nursing, Tube, Dementia, Settle, Residents int
}

func (e ElderHome) row(period, area string) []any {
	return []any{period, area, e.Homes, e.Beds, e.LTC, e.Nursing, e.Tube, e.Dementia, e.Settle, e.Residents}
}

// ParseElderHome 把一個縣市的老人福利機構名冊加總成一筆。只讀床位與收容人數。
func ParseElderHome(b []byte, counties *pipeline.Counties, desc string) (string, ElderHome, error) {
	var out ElderHome
	hdr, rows, err := readCSV(b)
	if err != nil {
		return "", out, err
	}
	for _, h := range []string{"機構名稱", "區域別", "核定總床位數", "長照床數", "一般養護床數", "管路養護床數", "失智床數", "安養床數", "實際收容總人數"} {
		if _, ok := hdr[h]; !ok {
			return "", out, fmt.Errorf("老人福利機構名冊少了欄位 %s", h)
		}
	}
	area, _ := counties.Code(desc)
	for _, rec := range rows {
		name := cell(rec, hdr, "機構名稱")
		if name == "" || strings.Contains(name, "合計") || strings.Contains(name, "總計") {
			continue
		}
		if area == "" {
			if c, ok := counties.CodeFromAddress(cell(rec, hdr, "區域別")); ok {
				area = c
			}
		}
		out.Homes++
		out.Beds += count(cell(rec, hdr, "核定總床位數"))
		out.LTC += count(cell(rec, hdr, "長照床數"))
		out.Nursing += count(cell(rec, hdr, "一般養護床數"))
		out.Tube += count(cell(rec, hdr, "管路養護床數"))
		out.Dementia += count(cell(rec, hdr, "失智床數"))
		out.Settle += count(cell(rec, hdr, "安養床數"))
		out.Residents += count(cell(rec, hdr, "實際收容總人數"))
	}
	if area == "" {
		return "", out, fmt.Errorf("老人福利機構名冊 %s 對不到縣市", desc)
	}
	if out.Homes == 0 {
		return "", out, fmt.Errorf("老人福利機構名冊 %s 沒有機構", desc)
	}
	return area, out, nil
}

type ElderHomePipeline struct{ Base string }

func (p *ElderHomePipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "elder_home_county",
		Name:         "老人福利機構床位與收容人數（各縣市）",
		SourceAgency: "衛生福利部社會及家庭署",
		SourceURL:    "https://data.gov.tw/dataset/8572",
		UpdateFreq:   182 * day,
		StaleAfter:   460 * day,
	}
}

const upsertElderHome = `ON CONFLICT (period, area) DO UPDATE SET homes = EXCLUDED.homes, beds = EXCLUDED.beds,
	ltc_beds = EXCLUDED.ltc_beds, nursing_beds = EXCLUDED.nursing_beds, tube_beds = EXCLUDED.tube_beds,
	dementia_beds = EXCLUDED.dementia_beds, settle_beds = EXCLUDED.settle_beds, residents = EXCLUDED.residents,
	ingested_at = now()`

func (p *ElderHomePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	list, err := distributions(ctx, env, p.Base, elderHomeNID)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}

	have := map[string]bool{}
	rows, err := env.DB.QueryContext(ctx, `SELECT to_char(period, 'YYYY-MM-DD') || area FROM data.elder_home_county WHERE area <> 'TW'`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			rows.Close()
			return res, err
		}
		have[k] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}

	files := map[string]string{}
	var data [][]any
	for _, d := range list {
		if d.Format != "CSV" {
			continue
		}
		period, ok := ElderHomePeriod(d.URL)
		if !ok {
			res.Warnf("老人福利機構名冊 %s 的檔名看不出統計時間", d.Desc)
			continue
		}
		code, _ := counties.Code(d.Desc)
		if code != "" {
			files[code] = period
			if have[period+code] {
				continue
			}
		}
		b, err := env.Fetch.Get(ctx, d.URL, d.URL)
		if err != nil {
			return res, err
		}
		area, e, err := ParseElderHome(b, counties, d.Desc)
		if err != nil {
			return res, err
		}
		files[area] = period
		data = append(data, e.row(period, area))
	}
	if len(files) == 0 {
		return res, fmt.Errorf("資料集 %d 找不到縣市名冊", elderHomeNID)
	}
	if len(files) < 20 {
		res.Warnf("老人福利機構名冊只有 %d 個縣市", len(files))
	}
	res.RowsFetched = len(data)

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if len(data) > 0 {
		res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
			`INSERT INTO data.elder_home_county (period, area, homes, beds, ltc_beds, nursing_beds, tube_beds, dementia_beds, settle_beds, residents) VALUES`,
			data, upsertElderHome)
		if err != nil {
			return res, fmt.Errorf("insert data.elder_home_county: %w", err)
		}
	}

	latest := ""
	same := true
	for _, period := range files {
		if latest != "" && period != latest {
			same = false
		}
		if period > latest {
			latest = period
		}
	}
	if same {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO data.elder_home_county (period, area, homes, beds, ltc_beds, nursing_beds, tube_beds, dementia_beds, settle_beds, residents)
			SELECT period, 'TW', sum(homes), sum(beds), sum(ltc_beds), sum(nursing_beds), sum(tube_beds), sum(dementia_beds), sum(settle_beds), sum(residents)
			FROM data.elder_home_county
			WHERE period = $1 AND area <> 'TW'
			GROUP BY period
			`+upsertElderHome, latest); err != nil {
			return res, fmt.Errorf("全國加總: %w", err)
		}
	} else {
		res.Warnf("各縣市名冊的統計時間不一致，最新的是 %s", latest)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}

	var last sql.NullTime
	if err := env.DB.QueryRowContext(ctx, `SELECT max(period)::timestamp FROM data.elder_home_county WHERE ltc_beds IS NOT NULL`).Scan(&last); err != nil {
		return res, err
	}
	if last.Valid {
		t := last.Time
		res.ObserveTime(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, pipeline.Taipei))
	}
	return res, nil
}
