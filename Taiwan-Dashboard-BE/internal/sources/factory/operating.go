// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package factory

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 經濟部統計處 工廠校正營運（按縣市別），每年一次，工商普查年沒有資料。
const DefaultOperatingURL = "https://service.moea.gov.tw/EE520/opendata/g_city.csv"

type OperatingRow struct {
	Year      int
	County    string
	Factories int
}

// ParseOperating 只取縣市層級的「營運中工廠家數」。全國總計、科學園區和鄉鎮市區略過。
func ParseOperating(b []byte, counties *pipeline.Counties) ([]OperatingRow, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	head, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read factory operating header: %w", err)
	}
	idx := map[string]int{}
	for i, h := range head {
		idx[strings.TrimSpace(h)] = i
	}
	for _, h := range []string{"統計項目", "縣市代碼", "縣市別", "資料期(民國年)", "統計值(家)"} {
		if _, ok := idx[h]; !ok {
			return nil, fmt.Errorf("工廠校正營運少了欄位 %s", h)
		}
	}
	var out []OperatingRow
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read factory operating: %w", err)
		}
		get := func(h string) string {
			if i := idx[h]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		if get("統計項目") != "營運中工廠家數" || len(get("縣市代碼")) != 2 {
			continue
		}
		code, ok := counties.Code(get("縣市別"))
		if !ok {
			continue
		}
		roc, err := strconv.Atoi(get("資料期(民國年)"))
		if err != nil || roc < 80 {
			return nil, fmt.Errorf("工廠校正營運年份 %q", get("資料期(民國年)"))
		}
		v, err := pipeline.ParseNumber(get("統計值(家)"))
		if err != nil {
			return nil, fmt.Errorf("%d 年 %s 家數：%w", roc+1911, get("縣市別"), err)
		}
		if v == nil {
			continue
		}
		out = append(out, OperatingRow{Year: roc + 1911, County: code, Factories: int(*v)})
	}
	return out, nil
}

type OperatingPipeline struct{ URL string }

func (p *OperatingPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "factory_operating_county",
		Name:         "營運中工廠家數（各縣市每年）",
		SourceAgency: "經濟部統計處",
		SourceURL:    "https://data.gov.tw/dataset/6847",
		UpdateFreq:   365 * day,
		StaleAfter:   1000 * day,
	}
}

func (p *OperatingPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	rows, err := ParseOperating(body, counties)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(rows)
	latest := 0
	perYear := map[int]int{}
	for _, r := range rows {
		perYear[r.Year]++
		latest = max(latest, r.Year)
	}
	if latest == 0 {
		return res, errors.New("工廠校正營運沒有縣市資料")
	}
	if perYear[latest] < 20 {
		return res, fmt.Errorf("工廠校正營運 %d 年只有 %d 個縣市", latest, perYear[latest])
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for _, r := range rows {
		x, err := tx.ExecContext(ctx, `
			INSERT INTO data.factory_operating_county (year, county_code, factories) VALUES ($1, $2, $3)
			ON CONFLICT (year, county_code) DO UPDATE SET factories = EXCLUDED.factories
			WHERE data.factory_operating_county.factories IS DISTINCT FROM EXCLUDED.factories`,
			r.Year, r.County, r.Factories)
		if err != nil {
			return res, fmt.Errorf("upsert factory_operating_county %d %s: %w", r.Year, r.County, err)
		}
		n, _ := x.RowsAffected()
		res.RowsInserted += int(n)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var y sql.NullInt64
	if err := env.DB.QueryRowContext(ctx, `SELECT max(year) FROM data.factory_operating_county`).Scan(&y); err != nil {
		return res, err
	}
	if y.Valid {
		res.ObserveTime(time.Date(int(y.Int64), 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	}
	return res, nil
}
