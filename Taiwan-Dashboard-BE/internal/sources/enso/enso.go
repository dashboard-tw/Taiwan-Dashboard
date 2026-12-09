// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package enso 讀美國 NOAA 氣候預測中心的 Niño 3.4 每月海溫。
package enso

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultURL = "https://www.cpc.ncep.noaa.gov/data/indices/sstoi.indices"

const DatasetID = "enso_month"

type Pipeline struct {
	URL string
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           DatasetID,
		Name:         "聖嬰監測 Niño 3.4 海溫",
		SourceAgency: "美國國家海洋暨大氣總署 氣候預測中心（NOAA CPC）",
		SourceURL:    "https://www.cpc.ncep.noaa.gov/data/indices/",
		License:      "美國政府著作，公共領域",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   75 * 24 * time.Hour,
	}
}

type Row struct {
	Month   time.Time
	SST     float64
	Anomaly float64
}

// Parse 讀 sstoi.indices。欄位依序是年、月，再來是 Niño 1+2、3、4、3.4 的海溫與距平
func Parse(body []byte) ([]Row, error) {
	var rows []Row
	for i, line := range strings.Split(string(body), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || f[0] == "YR" {
			continue
		}
		if len(f) != 10 {
			return nil, fmt.Errorf("第 %d 行有 %d 欄", i+1, len(f))
		}
		y, err1 := strconv.Atoi(f[0])
		m, err2 := strconv.Atoi(f[1])
		sst, err3 := strconv.ParseFloat(f[8], 64)
		anom, err4 := strconv.ParseFloat(f[9], 64)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil || m < 1 || m > 12 || sst < 15 || sst > 35 {
			return nil, fmt.Errorf("第 %d 行格式不對：%q", i+1, line)
		}
		rows = append(rows, Row{time.Date(y, time.Month(m), 1, 0, 0, 0, 0, time.UTC), sst, anom})
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("沒有資料")
	}
	return rows, nil
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	url := p.URL
	if url == "" {
		url = DefaultURL
	}
	body, err := env.Fetch.Get(ctx, url, url)
	if err != nil {
		return res, err
	}
	rows, err := Parse(body)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(rows)
	last := rows[len(rows)-1].Month
	res.ObserveTime(time.Date(last.Year(), last.Month()+1, 0, 12, 0, 0, 0, pipeline.Taipei))
	data := make([][]any, 0, len(rows))
	for _, r := range rows {
		data = append(data, []any{r.Month.Format(time.DateOnly), r.SST, r.Anomaly})
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.enso_month (month, sst_c, anomaly_c) VALUES`, data,
		`ON CONFLICT (month) DO UPDATE SET sst_c = EXCLUDED.sst_c, anomaly_c = EXCLUDED.anomaly_c, ingested_at = now()
		WHERE (data.enso_month.sst_c, data.enso_month.anomaly_c) IS DISTINCT FROM (EXCLUDED.sst_c, EXCLUDED.anomaly_c)`)
	if err != nil {
		return res, fmt.Errorf("insert enso: %w", err)
	}
	res.RowsInserted = n
	return res, tx.Commit()
}
