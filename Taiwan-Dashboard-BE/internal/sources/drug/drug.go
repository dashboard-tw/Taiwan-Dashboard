// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package drug 抓法務部統計處的地方檢察署毒品案件偵查終結件數。
package drug

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// data.gov.tw 101326
const DefaultURL = "https://www.rjsd.moj.gov.tw/rjsdweb/OpenData.ashx?code=CA0072"

type Row struct {
	Month   time.Time
	Offense string // 罪名合計、第一級毒品、一級毒品施用……
	Outcome string // 偵查終結情形合計、起訴、緩起訴處分、不起訴處分、其他
	Cases   int
}

func Parse(body []byte) ([]Row, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	want := []string{"罪名別", "偵查終結情形", "民國年", "月份", "件"}
	if len(header) < len(want) {
		return nil, errors.New("毒品案件偵查終結件數的欄位格式改變了")
	}
	for i, h := range want {
		if strings.TrimSpace(header[i]) != h {
			return nil, errors.New("毒品案件偵查終結件數的欄位格式改變了")
		}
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
		if len(rec) < len(want) {
			continue
		}
		roc, err1 := strconv.Atoi(strings.TrimSpace(rec[2]))
		mon, err2 := strconv.Atoi(strings.TrimSpace(rec[3]))
		if err1 != nil || err2 != nil || roc < 1 || mon < 1 || mon > 12 {
			continue
		}
		v, err := pipeline.ParseNumber(rec[4])
		if err != nil {
			return nil, fmt.Errorf("%s %s %d-%d: %w", rec[0], rec[1], roc, mon, err)
		}
		n := 0
		if v != nil {
			n = int(*v)
		}
		out = append(out, Row{
			Month:   time.Date(roc+1911, time.Month(mon), 1, 0, 0, 0, 0, pipeline.Taipei),
			Offense: strings.TrimSpace(rec[0]),
			Outcome: strings.TrimSpace(rec[1]),
			Cases:   n,
		})
	}
	return out, nil
}

type Pipeline struct {
	URL string
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "drug_prosecution_month",
		Name:         "地方檢察署毒品案件偵查終結件數",
		SourceAgency: "法務部統計處",
		SourceURL:    "https://data.gov.tw/dataset/101326",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   106 * 24 * time.Hour,
	}
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	rows, err := Parse(body)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(rows)
	if len(rows) == 0 {
		return res, errors.New("毒品案件偵查終結件數是空的")
	}
	var data [][]any
	var latest time.Time
	for _, r := range rows {
		data = append(data, []any{r.Month.Format(time.DateOnly), r.Offense, r.Outcome, r.Cases})
		if r.Month.After(latest) {
			latest = r.Month
		}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.drug_prosecution_month (month, offense, outcome, cases) VALUES`, data,
		`ON CONFLICT (month, offense, outcome) DO UPDATE SET cases = EXCLUDED.cases
		WHERE data.drug_prosecution_month.cases IS DISTINCT FROM EXCLUDED.cases`)
	if err != nil {
		return res, fmt.Errorf("upsert drug prosecution: %w", err)
	}
	res.RowsInserted = n
	res.ObserveTime(latest.AddDate(0, 1, -1))
	return res, tx.Commit()
}
