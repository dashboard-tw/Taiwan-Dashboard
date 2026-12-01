// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package population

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

// 內政部統計處「外僑居留人數─按區域別國籍別分」（data.gov.tw 13506），每年一筆，分縣市與國籍
const DefaultForeignURL = "https://statis.moi.gov.tw/micst/webMain.aspx?sys=220&kind=21&type=1&funid=c0930102&cycle=4" +
	"&outmode=12&utf=1&compmode=0&outkind=3&fldspc=0,29,&codspc0=0,2,3,2,6,1,9,1,12,1,15,16,&codlst1=111"

type ForeignRow struct {
	Year        int // 西元
	County      string
	Nationality string // 總計、越南、印尼……
	Count       int
}

// ParseForeign reads the CSV. Only the 性別總計 rows of each county are kept.
func ParseForeign(body []byte) ([]ForeignRow, []string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 3 || strings.TrimSpace(header[1]) != "總計" {
		return nil, nil, errors.New("外僑居留人數的欄位格式改變了")
	}
	var out []ForeignRow
	var warnings []string
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		parts := strings.Split(rec[0], "/")
		if len(parts) != 3 || strings.TrimSpace(parts[2]) != "性別總計" {
			continue
		}
		county := strings.TrimSpace(parts[1])
		if county == "區域別總計" {
			continue
		}
		yearText := strings.TrimSpace(parts[0])
		if !strings.HasSuffix(yearText, "年") || strings.Contains(yearText, "月") {
			continue
		}
		roc, err := strconv.Atoi(strings.TrimSuffix(yearText, "年"))
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("年份「%s」無法辨識", yearText))
			continue
		}
		for i := 1; i < len(rec) && i < len(header); i++ {
			v := strings.TrimSpace(rec[i])
			if v == "-" || v == "" {
				v = "0"
			}
			n, err := strconv.Atoi(strings.ReplaceAll(v, ",", ""))
			if err != nil {
				continue
			}
			out = append(out, ForeignRow{Year: roc + 1911, County: county, Nationality: strings.TrimSpace(header[i]), Count: n})
		}
	}
	return out, warnings, nil
}

type ForeignPipeline struct {
	URL string
}

func (p *ForeignPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "foreign_resident",
		Name:         "各縣市外僑居留人數（按國籍）",
		SourceAgency: "內政部統計處",
		SourceURL:    "https://data.gov.tw/dataset/13506",
		UpdateFreq:   365 * 24 * time.Hour,
		StaleAfter:   523 * 24 * time.Hour,
	}
}

func (p *ForeignPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	// 最近五年
	now := env.Now().In(pipeline.Taipei)
	from := now.Year() - 1911 - 5
	url := fmt.Sprintf("%s&ym=%d01&ymt=%d12", p.URL, from, now.Year()-1911)
	body, err := env.Fetch.Get(ctx, url, url)
	if err != nil {
		return res, err
	}
	rows, warnings, err := ParseForeign(body)
	if err != nil {
		return res, err
	}
	res.Warnings = warnings
	res.RowsFetched = len(rows)
	if len(rows) == 0 {
		return res, errors.New("外僑居留人數是空的")
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var data [][]any
	latest := 0
	unknown := map[string]bool{}
	for _, r := range rows {
		code, ok := counties.Code(r.County)
		if !ok {
			if !unknown[r.County] {
				unknown[r.County] = true
				res.Warnf("縣市「%s」對不到縣市代碼", r.County)
			}
			continue
		}
		data = append(data, []any{r.Year, code, r.Nationality, r.Count})
		latest = max(latest, r.Year)
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.foreign_resident (year, county_code, nationality, residents) VALUES`,
		data, `ON CONFLICT (year, county_code, nationality) DO UPDATE SET residents = EXCLUDED.residents
		WHERE data.foreign_resident.residents IS DISTINCT FROM EXCLUDED.residents`)
	if err != nil {
		return res, fmt.Errorf("upsert foreign residents: %w", err)
	}
	res.RowsInserted = n
	res.ObserveTime(time.Date(latest, 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	return res, tx.Commit()
}
