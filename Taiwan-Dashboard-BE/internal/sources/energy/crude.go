// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package energy

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultCrudeURL = "https://www2.moeaea.gov.tw/oil111/csv/GlobalOilOpenData.csv"

var crudeColumns = []struct{ head, benchmark string }{
	{"西德州(美元/桶)", "wti"},
	{"杜拜(美元/桶)", "dubai"},
	{"布蘭特(美元/桶)", "brent"},
}

type CrudePrice struct {
	Day       time.Time
	Benchmark string
	USD       float64
}

func ParseCrude(body []byte) ([]CrudePrice, []string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	head, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("read crude header: %w", err)
	}
	cols := map[string]int{}
	for i, h := range head {
		cols[strings.TrimSpace(h)] = i
	}
	if c, ok := cols["日期"]; !ok || c != 0 {
		return nil, nil, fmt.Errorf("國際原油價格的欄位不符：%v", head)
	}
	for _, c := range crudeColumns {
		if _, ok := cols[c.head]; !ok {
			return nil, nil, fmt.Errorf("國際原油價格的欄位不符：%v", head)
		}
	}

	var out []CrudePrice
	var warnings []string
	seen := map[string]bool{}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("read crude: %w", err)
		}
		raw := strings.TrimSpace(rec[0])
		if raw == "" {
			continue
		}
		day, err := time.ParseInLocation("20060102", raw, pipeline.Taipei)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("看不懂的日期：%q", raw))
			continue
		}
		if seen[raw] {
			warnings = append(warnings, fmt.Sprintf("日期 %s 重複", raw))
			continue
		}
		seen[raw] = true
		for _, c := range crudeColumns {
			i := cols[c.head]
			if i >= len(rec) {
				continue
			}
			v, err := pipeline.ParseNumber(rec[i])
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("%s %s：%v", raw, c.head, err))
				continue
			}
			if v == nil {
				continue
			}
			if math.Abs(*v) >= 1e6 {
				warnings = append(warnings, fmt.Sprintf("%s %s 數值異常：%v", raw, c.head, *v))
				continue
			}
			out = append(out, CrudePrice{Day: day, Benchmark: c.benchmark, USD: *v})
		}
	}
	return out, warnings, nil
}

type CrudePipeline struct {
	URL string
}

func (p *CrudePipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "crude_oil",
		Name:         "國際原油價格",
		SourceAgency: "經濟部能源署",
		SourceURL:    "https://data.gov.tw/dataset/6029",
		UpdateFreq:   24 * time.Hour,
		StaleAfter:   14 * 24 * time.Hour,
	}
}

func (p *CrudePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	list, warnings, err := ParseCrude(body)
	if err != nil {
		return res, err
	}
	res.Warnings = warnings
	res.RowsFetched = len(list)
	if len(list) == 0 {
		return res, errors.New("國際原油價格是空的")
	}
	rows := make([][]any, 0, len(list))
	for _, c := range list {
		rows = append(rows, []any{pipeline.DateColumn(c.Day), c.Benchmark, math.Round(c.USD*100) / 100})
		res.ObserveTime(c.Day)
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if res.RowsInserted, err = pipeline.InsertRows(ctx, tx, `INSERT INTO data.crude_oil_price (day, benchmark, usd_per_barrel) VALUES`, rows,
		`ON CONFLICT (day, benchmark) DO UPDATE SET usd_per_barrel = EXCLUDED.usd_per_barrel, ingested_at = now()
		WHERE data.crude_oil_price.usd_per_barrel IS DISTINCT FROM EXCLUDED.usd_per_barrel`); err != nil {
		return res, fmt.Errorf("upsert crude prices: %w", err)
	}
	return res, tx.Commit()
}
