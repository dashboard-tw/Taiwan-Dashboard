// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package ems 抓內政部消防署的消防緊急救護服務統計（按區域別分，每月）。
package ems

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

// data.gov.tw 12096，ym、ymt 是民國年月
const DefaultURL = "https://statis.moi.gov.tw/micst/webMain.aspx?sys=220&kind=21&type=1&funid=c0750101&cycle=41" +
	"&outmode=12&utf=1&compmode=0&outkind=3&fldspc=0,25,&codspc0=0,2,3,2,6,1,9,1,12,1,15,20,"

// 抓最近五年
const years = 5

const (
	KindService   = "service"   // 出勤、送醫、急救人數合計
	KindNonTrauma = "nontrauma" // 非創傷類急救人數的細項
	KindTrauma    = "trauma"    // 創傷類急救人數的細項
)

type Row struct {
	Month  time.Time
	Region string
	Kind   string
	Item   string
	Value  int
}

var monthRe = regexp.MustCompile(`^(\d+)年\s*(\d+)月$`)

// Parse keeps the monthly rows; yearly totals and 區域別總計 are skipped.
func Parse(body []byte) ([]Row, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 16 || strings.TrimSpace(header[1]) != "救護出勤次數" {
		return nil, errors.New("消防緊急救護服務的欄位格式改變了")
	}
	kinds := make([]string, len(header))
	kind := KindService
	for i := 1; i < len(header); i++ {
		switch strings.TrimSpace(header[i]) {
		case "非創傷類急救人數":
			kinds[i], kind = KindService, KindNonTrauma
		case "創傷類急救人數":
			kinds[i], kind = KindService, KindTrauma
		default:
			kinds[i] = kind
		}
	}
	if kind != KindTrauma {
		return nil, errors.New("消防緊急救護服務找不到創傷類欄位")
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
		region := strings.TrimSpace(parts[1])
		if m == nil || region == "區域別總計" {
			continue
		}
		roc, _ := strconv.Atoi(m[1])
		mon, _ := strconv.Atoi(m[2])
		if mon < 1 || mon > 12 {
			continue
		}
		month := time.Date(roc+1911, time.Month(mon), 1, 0, 0, 0, 0, pipeline.Taipei)
		for i := 1; i < len(rec) && i < len(header); i++ {
			v, err := pipeline.ParseNumber(rec[i])
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", rec[0], header[i], err)
			}
			n := 0
			if v != nil {
				n = int(*v)
			}
			out = append(out, Row{Month: month, Region: region, Kind: kinds[i], Item: strings.TrimSpace(header[i]), Value: n})
		}
	}
	return out, nil
}

type Pipeline struct {
	URL string
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "ems_month",
		Name:         "各縣市每月消防緊急救護服務",
		SourceAgency: "內政部消防署",
		SourceURL:    "https://statis.moi.gov.tw/micst/webMain.aspx?k=defjsp",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   120 * 24 * time.Hour,
	}
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	now := env.Now().In(pipeline.Taipei)
	url := fmt.Sprintf("%s&ym=%d01&ymt=%d%02d", p.URL, now.Year()-years-1911, now.Year()-1911, int(now.Month()))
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
		return res, errors.New("消防緊急救護服務是空的")
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var data [][]any
	var latest time.Time
	unknown := map[string]bool{}
	for _, r := range rows {
		code, ok := counties.Code(r.Region)
		if !ok {
			// 基隆港、臺中港等港務消防隊不屬於縣市
			if !strings.HasSuffix(r.Region, "港") && !unknown[r.Region] {
				unknown[r.Region] = true
				res.Warnf("區域「%s」對不到縣市代碼", r.Region)
			}
			continue
		}
		data = append(data, []any{r.Month.Format(time.DateOnly), code, r.Kind, r.Item, r.Value})
		if r.Month.After(latest) {
			latest = r.Month
		}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.ems_month (month, county_code, kind, item, value) VALUES`, data,
		`ON CONFLICT (month, county_code, kind, item) DO UPDATE SET value = EXCLUDED.value
		WHERE data.ems_month.value IS DISTINCT FROM EXCLUDED.value`)
	if err != nil {
		return res, fmt.Errorf("upsert ems: %w", err)
	}
	res.RowsInserted = n
	res.ObserveTime(latest.AddDate(0, 1, -1))
	return res, tx.Commit()
}
