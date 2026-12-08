// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package crime

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DataGovBase = "https://data.gov.tw/api/v2/rest/dataset/"

const townDatasetNID = 14200

const maxQuarters = 12

// TownKey 是一季裡某鄉鎮某案類。Town 是來源寫的名稱，沒寫時是空字串。
type TownKey struct {
	County, Town, Crime string
}

type TownQuarter struct {
	Quarter time.Time
	Cases   map[TownKey]int
	Unknown []string
}

var crimeNames = map[string]string{
	"組織犯罪防制條例": "組織犯罪",
}

// ParseTown 讀一季的犯罪資料。一列是一件案件。
func ParseTown(r io.Reader, quarter time.Time, counties *pipeline.Counties) (*TownQuarter, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	head, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read crime header: %w", err)
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF"))] = i
	}
	for _, n := range []string{"type", "oc_county", "oc_region"} {
		if _, ok := col[n]; !ok {
			return nil, fmt.Errorf("犯罪資料少了欄位 %s", n)
		}
	}
	out := &TownQuarter{Quarter: quarter, Cases: map[TownKey]int{}}
	seen := map[string]bool{}
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read crime: %w", err)
		}
		get := func(name string) string {
			if i := col[name]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		kind := get("type")
		if kind == "" || kind == "案類" {
			continue
		}
		if n, ok := crimeNames[kind]; ok {
			kind = n
		}
		county := get("oc_county")
		if county == "" || strings.Trim(county, "0123456789") == "" {
			continue
		}
		code, ok := counties.Code(county)
		if !ok {
			if !seen[county] {
				seen[county] = true
				out.Unknown = append(out.Unknown, county)
			}
			continue
		}
		town := pipeline.NormalizeCountyText(get("oc_region"))
		out.Cases[TownKey{code, town, kind}]++
	}
	if len(out.Cases) == 0 {
		return nil, errors.New("犯罪資料沒有案件")
	}
	return out, nil
}

type TownPipeline struct {
	Base    string
	Refresh int
}

func (p *TownPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "crime_town",
		Name:         "各鄉鎮市區每季刑案",
		SourceAgency: "內政部警政署",
		SourceURL:    "https://data.gov.tw/dataset/14200",
		UpdateFreq:   90 * 24 * time.Hour,
		StaleAfter:   200 * 24 * time.Hour,
	}
}

type quarterFile struct {
	quarter time.Time
	url     string
}

var quarterRe = regexp.MustCompile(`^(\d{3})(\d{2})-(\d{3})(\d{2})犯罪資料$`)

func quarterFiles(ctx context.Context, env pipeline.Env, base string) ([]quarterFile, error) {
	u := fmt.Sprintf("%s%d", base, townDatasetNID)
	b, err := env.Fetch.Get(ctx, u, u)
	if err != nil {
		return nil, err
	}
	var d struct {
		Result struct {
			Distribution []struct {
				URL  string `json:"resourceDownloadUrl"`
				Desc string `json:"resourceDescription"`
			} `json:"distribution"`
		} `json:"result"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &d); err != nil {
		return nil, fmt.Errorf("decode dataset %d: %w", townDatasetNID, err)
	}
	seen := map[time.Time]bool{}
	var out []quarterFile
	for _, x := range d.Result.Distribution {
		m := quarterRe.FindStringSubmatch(strings.TrimSpace(x.Desc))
		if m == nil || m[1] != m[3] {
			continue
		}
		y, _ := strconv.Atoi(m[1])
		from, _ := strconv.Atoi(m[2])
		to, _ := strconv.Atoi(m[4])
		if from < 1 || from > 10 || (from-1)%3 != 0 || to != from+2 {
			continue
		}
		t := time.Date(y+1911, time.Month(from), 1, 0, 0, 0, 0, pipeline.Taipei)
		if seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, quarterFile{t, x.URL})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("資料集 %d 找不到季別檔", townDatasetNID)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].quarter.After(out[j].quarter) })
	if len(out) > maxQuarters {
		out = out[:maxQuarters]
	}
	return out, nil
}

func (p *TownPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	refresh := p.Refresh
	if refresh <= 0 {
		refresh = 2
	}
	files, err := quarterFiles(ctx, env, p.Base)
	if err != nil {
		return res, err
	}
	have := map[string]bool{}
	rows, err := env.DB.QueryContext(ctx, `SELECT DISTINCT quarter FROM data.crime_town`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var q time.Time
		if err := rows.Scan(&q); err != nil {
			rows.Close()
			return res, err
		}
		have[q.Format(time.DateOnly)] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var quarters []*TownQuarter
	for i, f := range files {
		label := f.quarter.Format("2006-01")
		if i >= refresh && have[f.quarter.Format(time.DateOnly)] {
			continue
		}
		body, err := env.Fetch.Get(ctx, f.url, f.url)
		if err != nil {
			return res, fmt.Errorf("%s: %w", label, err)
		}
		q, err := ParseTown(bytes.NewReader(pipeline.StripBOM(body)), f.quarter, counties)
		if err != nil {
			return res, fmt.Errorf("%s: %w", label, err)
		}
		if len(q.Unknown) > 0 {
			res.Warnf("%s 有對不到的縣市：%s", label, strings.Join(q.Unknown, "、"))
		}
		for _, n := range q.Cases {
			res.RowsFetched += n
		}
		quarters = append(quarters, q)
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for _, q := range quarters {
		quarter := q.Quarter.Format(time.DateOnly)
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.crime_town WHERE quarter = $1`, quarter); err != nil {
			return res, err
		}
		var data [][]any
		for k, n := range q.Cases {
			data = append(data, []any{quarter, k.County, k.Town, k.Crime, n})
		}
		n, err := pipeline.InsertRows(ctx, tx,
			`INSERT INTO data.crime_town (quarter, county_code, town, crime, cases) VALUES`, data, ``)
		if err != nil {
			return res, fmt.Errorf("insert data.crime_town: %w", err)
		}
		res.RowsInserted += n
		if _, err := tx.ExecContext(ctx, `
			UPDATE data.crime_town c SET town_code = t.code
			FROM ref.town t
			WHERE c.quarter = $1 AND t.county_code = c.county_code AND t.name = c.town`, quarter); err != nil {
			return res, fmt.Errorf("set crime towns: %w", err)
		}
		var missing []string
		r, err := tx.QueryContext(ctx, `
			SELECT DISTINCT co.name || c.town FROM data.crime_town c JOIN ref.county co ON co.code = c.county_code
			WHERE c.quarter = $1 AND c.town <> '' AND c.town_code IS NULL ORDER BY 1`, quarter)
		if err != nil {
			return res, err
		}
		for r.Next() {
			var s string
			if err := r.Scan(&s); err != nil {
				r.Close()
				return res, err
			}
			missing = append(missing, s)
		}
		r.Close()
		if len(missing) > 0 {
			res.Warnf("%s 有對不到的鄉鎮：%s", q.Quarter.Format("2006-01"), strings.Join(missing, "、"))
		}
	}
	if len(files) > 0 {
		oldest := files[len(files)-1].quarter.Format(time.DateOnly)
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.crime_town WHERE quarter < $1`, oldest); err != nil {
			return res, err
		}
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	res.ObserveTime(files[0].quarter.AddDate(0, 3, -1))
	return res, nil
}
