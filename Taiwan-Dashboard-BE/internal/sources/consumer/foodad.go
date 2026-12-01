// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package consumer

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultFoodAdURL = "https://data.fda.gov.tw/data/opendata/export/22/csv"

type FoodAd struct {
	Date                                  time.Time
	County, Authority, Product, MediaType string
	Media, Status                         string
}

// unzipFirst 回傳壓縮檔裡第一個檔案。不是 zip 就原樣回傳。
func unzipFirst(body []byte) ([]byte, error) {
	if !bytes.HasPrefix(body, []byte("PK")) {
		return body, nil
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(io.LimitReader(rc, 200<<20))
	}
	return nil, errors.New("壓縮檔是空的")
}

// FoodAdDate 讀「11  9 2026 12:00AM」這種月日年格式。
func FoodAdDate(s string) (time.Time, bool) {
	f := strings.Fields(s)
	if len(f) < 3 {
		return time.Time{}, false
	}
	m, err1 := strconv.Atoi(f[0])
	d, err2 := strconv.Atoi(f[1])
	y, err3 := strconv.Atoi(f[2])
	if err1 != nil || err2 != nil || err3 != nil || y < 2000 || m < 1 || m > 12 || d < 1 || d > 31 {
		return time.Time{}, false
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, pipeline.Taipei)
	if t.Day() != d {
		return time.Time{}, false
	}
	return t, true
}

func ParseFoodAd(body []byte, counties *pipeline.Counties) ([]FoodAd, error) {
	b, err := unzipFirst(body)
	if err != nil {
		return nil, fmt.Errorf("違規食品廣告：%w", err)
	}
	col, rows, err := readCSV(b)
	if err != nil {
		return nil, fmt.Errorf("違規食品廣告：%w", err)
	}
	for _, need := range []string{"違規產品名稱", "處分機關", "處分日期", "刊播媒體類別", "刊播媒體", "查處情形"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("違規食品廣告少了欄位 %s", need)
		}
	}
	var out []FoodAd
	for _, rec := range rows {
		d, ok := FoodAdDate(field(rec, col, "處分日期"))
		if !ok {
			continue
		}
		x := FoodAd{Date: d, Authority: field(rec, col, "處分機關"), Product: pipeline.Truncate(field(rec, col, "違規產品名稱"), 200),
			MediaType: pipeline.Truncate(field(rec, col, "刊播媒體類別"), 50), Media: pipeline.Truncate(field(rec, col, "刊播媒體"), 100),
			Status: pipeline.Truncate(field(rec, col, "查處情形"), 50)}
		if x.Product == "" || x.Authority == "" || x.Status == "未違規結案" {
			continue
		}
		if c, ok := counties.CodeFromAddress(x.Authority); ok {
			x.County = c
		}
		out = append(out, x)
	}
	return out, nil
}

type FoodAdPipeline struct{ URL string }

func (p *FoodAdPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "food_ad_violation",
		Name:         "違規食品廣告",
		SourceAgency: "衛生福利部食品藥物管理署",
		SourceURL:    "https://data.gov.tw/dataset/6949",
		UpdateFreq:   24 * time.Hour,
		StaleAfter:   30 * 24 * time.Hour,
	}
}

func (p *FoodAdPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	list, err := ParseFoodAd(body, counties)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	var have int
	if err := env.DB.QueryRowContext(ctx, `SELECT count(*) FROM data.food_ad_violation`).Scan(&have); err != nil {
		return res, err
	}
	if len(list) == 0 || len(list) < have/2 {
		return res, fmt.Errorf("違規食品廣告只有 %d 筆，資料庫有 %d 筆", len(list), have)
	}
	now := env.Now()
	rows := make([][]any, 0, len(list))
	for _, x := range list {
		rows = append(rows, []any{x.Date.Format(time.DateOnly), pipeline.NullIfEmpty(x.County), x.Authority, x.Product,
			pipeline.NullIfEmpty(x.MediaType), pipeline.NullIfEmpty(x.Media), pipeline.NullIfEmpty(x.Status)})
		if !x.Date.After(now) {
			res.ObserveTime(x.Date)
		}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.food_ad_violation`); err != nil {
		return res, err
	}
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.food_ad_violation (punished_on, county_code, authority, product, media_type, media, status) VALUES`,
		rows, "")
	if err != nil {
		return res, fmt.Errorf("insert data.food_ad_violation: %w", err)
	}
	return res, tx.Commit()
}
