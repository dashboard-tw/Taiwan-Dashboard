// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package moenvcase

import (
	"context"
	"errors"

	"dashboard.tw/backend/internal/pipeline"
)

// ComplaintColumns 依序對應 value1 到 value8、value10 到 value15。來源沒有 value9。
var ComplaintColumns = []string{"total", "air", "odor", "noise", "water", "waste", "other_reason",
	"target_public", "target_commerce", "target_industry", "target_construction", "target_vehicle",
	"target_resident", "target_other"}

var complaintKeys = valueKeys(1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15)

func ParseComplaints(recs []map[string]string) ([]Row, []string) {
	return parseRows(recs, complaintKeys)
}

type ComplaintPipeline struct {
	URL    string
	APIKey string
}

func (p *ComplaintPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "pollution_complaint",
		Name:         "公害陳情案件數",
		SourceAgency: "環境部",
		SourceURL:    "https://data.gov.tw/dataset/89048",
		UpdateFreq:   30 * day,
		StaleAfter:   200 * day,
	}
}

func (p *ComplaintPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	recs, err := fetchAll(ctx, env, p.URL, p.APIKey)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(recs)
	list, warnings := ParseComplaints(recs)
	res.Warnings = warnings
	if len(list) == 0 {
		return res, errors.New("公害陳情案件數是空的")
	}
	codes, err := rowCodes(ctx, env, &res, list)
	if err != nil {
		return res, err
	}
	var rows [][]any
	for _, r := range list {
		code := codes[r.County]
		if code == "" {
			continue
		}
		row := []any{r.Kind(), r.Start().Format("2006-01-02"), code}
		for _, v := range r.Values {
			row = append(row, v)
		}
		rows = append(rows, row)
		if r.Month > 0 {
			res.ObserveTime(r.End())
		}
	}
	res.RowsInserted, err = upsert(ctx, env, "data.pollution_complaint",
		[]string{"period_type", "period", "county_code"}, ComplaintColumns, rows)
	return res, err
}
