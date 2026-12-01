// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package crime 抓內政部統計處的刑事案件發生件數（按機關別分，各縣市警察局）。
package crime

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// data.gov.tw 9603，ym、ymt 是民國年月
const DefaultURL = "https://statis.moi.gov.tw/micst/webMain.aspx?sys=220&kind=21&type=1&funid=c0620101&cycle=41" +
	"&outmode=12&utf=1&compmode=0&outkind=3&fldspc=0,2,4,3,9,3,14,4,22,1,25,4,34,4,40,31,&codspc0=0,2,3,2,6,1,9,1,12,1,15,17,"

type Row struct {
	Month    time.Time
	County   string
	Category string // 總計、竊盜、詐欺背信……
	Cases    int
}

var monthRe = regexp.MustCompile(`^(\d+)年\s*(\d+)月$`)

// Parse keeps the monthly rows of each county; period totals and 署所屬機關 are skipped.
func Parse(body []byte) ([]Row, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 3 || strings.TrimSpace(header[1]) != "總計" {
		return nil, errors.New("刑事案件發生件數的欄位格式改變了")
	}
	var out []Row
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		parts := strings.Split(rec[0], "/")
		if len(parts) != 2 {
			continue
		}
		m := monthRe.FindStringSubmatch(strings.TrimSpace(parts[0]))
		county := strings.TrimSpace(parts[1])
		if m == nil || county == "機關別總計" || strings.Contains(county, "署") {
			continue
		}
		roc, _ := strconv.Atoi(m[1])
		mon, _ := strconv.Atoi(m[2])
		if mon < 1 || mon > 12 {
			continue
		}
		month := time.Date(roc+1911, time.Month(mon), 1, 0, 0, 0, 0, pipeline.Taipei)
		for i := 1; i < len(rec) && i < len(header); i++ {
			v := strings.TrimSpace(rec[i])
			if v == "-" || v == "" {
				v = "0"
			}
			n, err := strconv.Atoi(strings.ReplaceAll(v, ",", ""))
			if err != nil {
				continue
			}
			out = append(out, Row{Month: month, County: county, Category: strings.TrimSpace(header[i]), Cases: n})
		}
	}
	return out, nil
}

type Pipeline struct {
	URL string
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "crime_month",
		Name:         "各縣市每月刑事案件發生件數",
		SourceAgency: "內政部統計處",
		SourceURL:    "https://data.gov.tw/dataset/9603",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   106 * 24 * time.Hour,
	}
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	// 最近兩年
	now := env.Now().In(pipeline.Taipei)
	from := now.AddDate(-2, 0, 0)
	url := fmt.Sprintf("%s&ym=%d%02d&ymt=%d%02d", p.URL, from.Year()-1911, int(from.Month()), now.Year()-1911, int(now.Month()))
	body, err := env.Fetch.Get(ctx, url, url)
	if err != nil {
		return res, err
	}
	rows, err := Parse(body)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(rows)
	if len(rows) == 0 {
		return res, errors.New("刑事案件發生件數是空的")
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var data [][]any
	var latest time.Time
	unknown := map[string]bool{}
	for _, r := range rows {
		code, ok := counties.Code(r.County)
		if !ok {
			if !unknown[r.County] {
				unknown[r.County] = true
				res.Warnf("機關「%s」對不到縣市代碼", r.County)
			}
			continue
		}
		data = append(data, []any{r.Month.Format(time.DateOnly), code, r.Category, r.Cases})
		if r.Month.After(latest) {
			latest = r.Month
		}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.crime_month (month, county_code, category, cases) VALUES`, data,
		`ON CONFLICT (month, county_code, category) DO UPDATE SET cases = EXCLUDED.cases
		WHERE data.crime_month.cases IS DISTINCT FROM EXCLUDED.cases`)
	if err != nil {
		return res, fmt.Errorf("upsert crime: %w", err)
	}
	res.RowsInserted = n
	res.ObserveTime(latest.AddDate(0, 1, -1))
	return res, tx.Commit()
}
