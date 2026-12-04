// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package resources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 健保署資料開放平台：急診轉住院暫留急診超過 48 小時案件比率（每季、每家醫院）
const DefaultERURL = "https://info.nhi.gov.tw/api/iode0010/v1/rest/datastore/A21030000I-E3000Y-001"

const erPage = 1000

type ERRow struct {
	Quarter    string // 2026Q2
	HospID     string
	HospName   string
	CountyCode string
	Ratio      *float64 // 院所指標值（%）
	National   *float64
}

// 來源是比率（0.0478），存成百分比（4.78）
func erNum(s string) *float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return nil
	}
	v = float64(int64(v*100*10000+0.5)) / 10000
	return &v
}

func ParseERPage(body []byte) ([]ERRow, error) {
	var file struct {
		Success bool `json:"success"`
		Result  struct {
			Records []map[string]string `json:"records"`
		} `json:"result"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(body), &file); err != nil {
		return nil, fmt.Errorf("decode ER indicator: %w", err)
	}
	if !file.Success {
		return nil, errors.New("健保署回應 success 不是 true")
	}
	out := make([]ERRow, 0, len(file.Result.Records))
	for _, r := range file.Result.Records {
		q := strings.TrimSpace(r["YYQ_ID"])
		id := strings.TrimSpace(r["HOSP_ID"])
		if len(q) != 6 || id == "" {
			continue
		}
		out = append(out, ERRow{Quarter: q, HospID: id, HospName: strings.TrimSpace(r["HOSP_NAME"]),
			CountyCode: strings.TrimSpace(r["AREANUMBER"]), Ratio: erNum(r["INDEX1"]), National: erNum(r["INDEX3"])})
	}
	return out, nil
}

type ERPipeline struct {
	URL string
}

func (p *ERPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "er_crowding",
		Name:         "急診轉住院暫留急診超過 48 小時比率",
		SourceAgency: "衛生福利部中央健康保險署",
		SourceURL:    "https://info.nhi.gov.tw/IODE0000/IODE0000S09?id=A21030000I-E3000Y",
		UpdateFreq:   91 * 24 * time.Hour,
		StaleAfter:   323 * 24 * time.Hour, // 健保署約晚半年才公布一季
	}
}

func (p *ERPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	var rows []ERRow
	for offset := 0; offset < 200*erPage; offset += erPage {
		url := fmt.Sprintf("%s?limit=%d&offset=%d", p.URL, erPage, offset)
		body, err := env.Fetch.Get(ctx, url, url)
		if err != nil {
			return res, err
		}
		page, err := ParseERPage(body)
		if err != nil {
			return res, err
		}
		rows = append(rows, page...)
		if len(page) < erPage {
			break
		}
	}
	res.RowsFetched = len(rows)
	if len(rows) == 0 {
		return res, errors.New("急診指標是空的")
	}
	known := map[string]bool{}
	if err := func() error {
		r, err := env.DB.QueryContext(ctx, `SELECT code FROM ref.county`)
		if err != nil {
			return err
		}
		defer r.Close()
		for r.Next() {
			var c string
			if err := r.Scan(&c); err != nil {
				return err
			}
			known[c] = true
		}
		return r.Err()
	}(); err != nil {
		return res, err
	}
	var data [][]any
	latest := ""
	seen := map[[2]string]bool{}
	for _, r := range rows {
		k := [2]string{r.Quarter, r.HospID}
		if seen[k] {
			continue
		}
		seen[k] = true
		var county any
		if known[r.CountyCode] {
			county = r.CountyCode
		}
		data = append(data, []any{r.Quarter, r.HospID, r.HospName, county, r.Ratio, r.National})
		if r.Quarter > latest {
			latest = r.Quarter
		}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.er_crowding (quarter, hosp_id, hosp_name, county_code,
		ratio_pct, national_pct) VALUES`, data, `ON CONFLICT (quarter, hosp_id) DO UPDATE SET hosp_name = EXCLUDED.hosp_name,
		county_code = EXCLUDED.county_code, ratio_pct = EXCLUDED.ratio_pct, national_pct = EXCLUDED.national_pct
		WHERE (data.er_crowding.ratio_pct, data.er_crowding.national_pct, data.er_crowding.hosp_name)
		      IS DISTINCT FROM (EXCLUDED.ratio_pct, EXCLUDED.national_pct, EXCLUDED.hosp_name)`)
	if err != nil {
		return res, fmt.Errorf("upsert ER indicator: %w", err)
	}
	res.RowsInserted = n
	if y, err := strconv.Atoi(latest[:4]); err == nil {
		q := int(latest[5] - '0')
		res.ObserveTime(time.Date(y, time.Month(q*3), 1, 0, 0, 0, 0, pipeline.Taipei).AddDate(0, 1, -1))
	}
	return res, tx.Commit()
}

func (p *ERPipeline) MinGap() pipeline.Gap { return pipeline.NHIGap }
