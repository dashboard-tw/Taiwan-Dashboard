// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package jobs

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

type YearSources struct {
	OccupationSeekers, OfficeSeekers, OccupationOpenings, OfficeOpenings string
}

var DefaultYearSources = YearSources{
	OccupationSeekers:  "https://apiservice.mol.gov.tw/OdService/download/A17000000J-030279-oiP",
	OfficeSeekers:      "https://apiservice.mol.gov.tw/OdService/download/A17000000J-030280-BS5",
	OccupationOpenings: "https://apiservice.mol.gov.tw/OdService/download/A17000000J-030281-tXL",
	OfficeOpenings:     "https://apiservice.mol.gov.tw/OdService/download/A17000000J-030282-u2q",
}

type YearPipeline struct{ Sources YearSources }

func (p *YearPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "job_service_year", Name: "公立就業服務機構求職求才人數（按職業、辦理單位，每年）",
		SourceAgency: "勞動部", SourceURL: "https://data.gov.tw/dataset/146549",
		UpdateFreq: 365 * day, StaleAfter: 560 * day}
}

type YearRow struct {
	Year     int
	Kind     string
	Item     string
	Seekers  *float64
	Openings *float64
	Placed   *float64
	Hired    *float64
}

type yearKey struct {
	year       int
	kind, item string
}

var rocYearRe = regexp.MustCompile(`^(\d{2,3})年`)

func rocYear(s string) (int, bool) {
	m := rocYearRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, false
	}
	y, _ := strconv.Atoi(m[1])
	return y + 1911, true
}

// ParseSeekers 讀求職檔，項目別是「114年/ 專業人員」。
func ParseSeekers(b []byte, kind string) ([]YearRow, error) {
	hdr, rows, err := readCSV(b)
	if err != nil {
		return nil, err
	}
	for _, h := range []string{"項目別", "新登記求職人數", "新登記求職推介就業人數"} {
		if _, ok := hdr[h]; !ok {
			return nil, fmt.Errorf("求職統計少了欄位 %s", h)
		}
	}
	var out []YearRow
	for _, rec := range rows {
		label := col(rec, hdr, "項目別")
		y, ok := rocYear(label)
		_, item, found := strings.Cut(label, "/")
		item = strings.TrimSpace(item)
		if !ok || !found || item == "" {
			continue
		}
		s, _ := pipeline.ParseNumber(col(rec, hdr, "新登記求職人數"))
		pl, _ := pipeline.ParseNumber(col(rec, hdr, "新登記求職推介就業人數"))
		out = append(out, YearRow{Year: y, Kind: kind, Item: item, Seekers: s, Placed: pl})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("求職統計（%s）沒有資料列", kind)
	}
	return out, nil
}

// ParseOpenings 讀求才檔，統計期是「114年」。
func ParseOpenings(b []byte, kind string) ([]YearRow, error) {
	hdr, rows, err := readCSV(b)
	if err != nil {
		return nil, err
	}
	itemCol := "職業別"
	if kind == "office" {
		itemCol = "辦理單位別"
	}
	for _, h := range []string{"統計期", itemCol, "新登記求才人數", "新登記求才僱用人數"} {
		if _, ok := hdr[h]; !ok {
			return nil, fmt.Errorf("求才統計少了欄位 %s", h)
		}
	}
	var out []YearRow
	for _, rec := range rows {
		y, ok := rocYear(col(rec, hdr, "統計期"))
		item := col(rec, hdr, itemCol)
		if !ok || item == "" {
			continue
		}
		o, _ := pipeline.ParseNumber(col(rec, hdr, "新登記求才人數"))
		h, _ := pipeline.ParseNumber(col(rec, hdr, "新登記求才僱用人數"))
		out = append(out, YearRow{Year: y, Kind: kind, Item: item, Openings: o, Hired: h})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("求才統計（%s）沒有資料列", kind)
	}
	return out, nil
}

func (p *YearPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	files := []struct {
		url, kind string
		parse     func([]byte, string) ([]YearRow, error)
	}{
		{p.Sources.OccupationSeekers, "occupation", ParseSeekers},
		{p.Sources.OfficeSeekers, "office", ParseSeekers},
		{p.Sources.OccupationOpenings, "occupation", ParseOpenings},
		{p.Sources.OfficeOpenings, "office", ParseOpenings},
	}
	merged := map[yearKey]*YearRow{}
	for _, f := range files {
		b, err := env.Fetch.Get(ctx, f.url, f.url)
		if err != nil {
			return res, err
		}
		list, err := f.parse(b, f.kind)
		if err != nil {
			return res, err
		}
		for _, r := range list {
			k := yearKey{r.Year, r.Kind, r.Item}
			m := merged[k]
			if m == nil {
				m = &YearRow{Year: r.Year, Kind: r.Kind, Item: r.Item}
				merged[k] = m
			}
			if r.Seekers != nil {
				m.Seekers, m.Placed = r.Seekers, r.Placed
			}
			if r.Openings != nil {
				m.Openings, m.Hired = r.Openings, r.Hired
			}
		}
	}
	keys := make([]yearKey, 0, len(merged))
	latest := 0
	for k := range merged {
		keys = append(keys, k)
		latest = max(latest, k.year)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.year != b.year {
			return a.year < b.year
		}
		if a.kind != b.kind {
			return a.kind < b.kind
		}
		return a.item < b.item
	})
	var data [][]any
	both := map[string]int{}
	for _, k := range keys {
		r := merged[k]
		data = append(data, []any{r.Year, r.Kind, r.Item, r.Seekers, r.Openings, r.Placed, r.Hired})
		if r.Year == latest && r.Seekers != nil && r.Openings != nil {
			both[r.Kind]++
		}
	}
	if both["occupation"] < 8 || both["office"] < 8 {
		return res, fmt.Errorf("%d 年求職與求才對不起來：職業 %d 項、辦理單位 %d 項", latest, both["occupation"], both["office"])
	}
	res.RowsFetched = len(data)

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.job_service_year`); err != nil {
		return res, err
	}
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.job_service_year (year, kind, item, seekers, openings, placed, hired) VALUES`, data, "")
	if err != nil {
		return res, fmt.Errorf("insert data.job_service_year: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	res.ObserveTime(time.Date(latest, 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	return res, nil
}
