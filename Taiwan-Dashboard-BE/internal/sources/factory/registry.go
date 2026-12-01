// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package factory 抓經濟部的工廠統計：登記工廠名錄彙總成縣市×行業家數，和工廠校正營運調查的各縣市家數。
package factory

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"dashboard.tw/backend/internal/pipeline"
)

// 產業發展署登記工廠名錄的下載清單，裡面是 ZIP 的連結。
const DefaultRegistryIndexURL = "https://www.ida.gov.tw/opendata/02/SDD6569.csv"

const day = 24 * time.Hour

// 解壓後的 CSV 上限
const maxCSVBytes = 200 << 20

type IndustryCount struct {
	County string
	Code   string
	Name   string
	Count  int
}

// RegistryZipURL 從下載清單找 ZIP 連結。
func RegistryZipURL(b []byte) (string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	all, err := r.ReadAll()
	if err != nil {
		return "", fmt.Errorf("read registry index: %w", err)
	}
	if len(all) < 2 {
		return "", errors.New("登記工廠名錄下載清單是空的")
	}
	idx := map[string]int{}
	for i, h := range all[0] {
		idx[strings.TrimSpace(h)] = i
	}
	fi, ok1 := idx["檔案格式"]
	li, ok2 := idx["下載連結"]
	if !ok1 || !ok2 {
		return "", errors.New("登記工廠名錄下載清單少了欄位")
	}
	for _, rec := range all[1:] {
		if fi >= len(rec) || li >= len(rec) {
			continue
		}
		u := strings.TrimSpace(rec[li])
		if strings.EqualFold(strings.TrimSpace(rec[fi]), "ZIP") && strings.HasPrefix(u, "https://") {
			return u, nil
		}
	}
	return "", errors.New("登記工廠名錄下載清單沒有 ZIP 連結")
}

var monthFileRe = regexp.MustCompile(`^(\d{2,3})(\d{2})\.csv$`)

// RegistryMonth 讀 ZIP 內的檔名「11510.csv」，回傳該月 1 日。
func RegistryMonth(name string) (string, bool) {
	m := monthFileRe.FindStringSubmatch(strings.ToLower(strings.TrimSpace(name)))
	if m == nil {
		return "", false
	}
	y, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	if y < 100 || mo < 1 || mo > 12 {
		return "", false
	}
	return time.Date(y+1911, time.Month(mo), 1, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly), true
}

// UnzipRegistry 取出 ZIP 裡唯一的 CSV。
func UnzipRegistry(b []byte) (name string, data []byte, err error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return "", nil, fmt.Errorf("open registry zip: %w", err)
	}
	var f *zip.File
	for _, x := range z.File {
		if strings.HasSuffix(strings.ToLower(x.Name), ".csv") {
			if f != nil {
				return "", nil, errors.New("登記工廠名錄 ZIP 裡有多個 CSV")
			}
			f = x
		}
	}
	if f == nil {
		return "", nil, errors.New("登記工廠名錄 ZIP 裡沒有 CSV")
	}
	rc, err := f.Open()
	if err != nil {
		return "", nil, err
	}
	defer rc.Close()
	data, err = io.ReadAll(io.LimitReader(rc, maxCSVBytes+1))
	if err != nil {
		return "", nil, fmt.Errorf("unzip %s: %w", f.Name, err)
	}
	if len(data) > maxCSVBytes {
		return "", nil, fmt.Errorf("登記工廠名錄 %s 超過 %d bytes", f.Name, maxCSVBytes)
	}
	return f.Name, data, nil
}

var industryRe = regexp.MustCompile(`^\s*(\d{2})\s*(.*?)\s*(?:、\s*\d{2}|$)`)

// FirstIndustry 取產業類別欄的第一個行業，「29機械設備製造業、27電腦、電子產品及光學製品製造業」回傳 29、機械設備製造業。
func FirstIndustry(s string) (code, name string, ok bool) {
	m := industryRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return "", "", false
	}
	return m[1], strings.TrimSpace(m[2]), true
}

func countyOf(c *pipeline.Counties, place, addr string) (string, bool) {
	for _, s := range []string{place, addr} {
		if code, ok := c.CodeFromAddress(s); ok {
			return code, true
		}
	}
	for _, s := range []string{place, addr} {
		s = pipeline.NormalizeCountyText(s)
		if utf8.RuneCountInString(s) >= 2 {
			if code, ok := c.Code(string([]rune(s)[:2])); ok {
				return code, true
			}
		}
	}
	return "", false
}

// ParseRegistry 把工廠名錄彙總成縣市×行業家數，每家工廠只算第一個行業。
func ParseRegistry(b []byte, counties *pipeline.Counties) (rows []IndustryCount, skipped int, err error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	r.ReuseRecord = true
	head, err := r.Read()
	if err != nil {
		return nil, 0, fmt.Errorf("read registry header: %w", err)
	}
	idx := map[string]int{}
	for i, h := range head {
		idx[strings.TrimSpace(h)] = i
	}
	for _, h := range []string{"工廠地址", "工廠市鎮鄉村里", "產業類別"} {
		if _, ok := idx[h]; !ok {
			return nil, 0, fmt.Errorf("登記工廠名錄少了欄位 %s", h)
		}
	}
	type key struct{ county, code string }
	counts := map[key]int{}
	names := map[string]string{}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, 0, fmt.Errorf("read registry: %w", err)
		}
		get := func(h string) string {
			if i := idx[h]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		county, ok := countyOf(counties, get("工廠市鎮鄉村里"), get("工廠地址"))
		if !ok {
			skipped++
			continue
		}
		code, name, ok := FirstIndustry(get("產業類別"))
		if !ok {
			skipped++
			continue
		}
		if _, ok := names[code]; !ok && name != "" {
			names[code] = name
		}
		counts[key{county, code}]++
	}
	for k, n := range counts {
		rows = append(rows, IndustryCount{County: k.county, Code: k.code, Name: names[k.code], Count: n})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].County != rows[j].County {
			return rows[i].County < rows[j].County
		}
		return rows[i].Code < rows[j].Code
	})
	return rows, skipped, nil
}

type RegistryPipeline struct{ IndexURL string }

func (p *RegistryPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "factory_industry_county",
		Name:         "登記工廠家數（各縣市各行業）",
		SourceAgency: "經濟部產業發展署",
		SourceURL:    "https://data.gov.tw/dataset/6569",
		UpdateFreq:   30 * day,
		StaleAfter:   120 * day,
	}
}

func (p *RegistryPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	index, err := env.Fetch.Get(ctx, p.IndexURL, p.IndexURL)
	if err != nil {
		return res, err
	}
	zipURL, err := RegistryZipURL(index)
	if err != nil {
		return res, err
	}
	body, err := env.Fetch.Get(ctx, zipURL, zipURL)
	if err != nil {
		return res, err
	}
	name, data, err := UnzipRegistry(body)
	if err != nil {
		return res, err
	}
	month, ok := RegistryMonth(name)
	if !ok {
		return res, fmt.Errorf("登記工廠名錄檔名 %q 看不出月份", name)
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	rows, skipped, err := ParseRegistry(data, counties)
	if err != nil {
		return res, err
	}
	total := 0
	perCounty := map[string]bool{}
	for _, r := range rows {
		total += r.Count
		perCounty[r.County] = true
	}
	res.RowsFetched = total + skipped
	if len(perCounty) < 20 {
		return res, fmt.Errorf("登記工廠名錄 %s 只有 %d 個縣市", month, len(perCounty))
	}
	if skipped > 0 {
		res.Warnf("%d 家工廠對不到縣市或行業", skipped)
	}

	vals := make([][]any, 0, len(rows))
	for _, r := range rows {
		vals = append(vals, []any{month, r.County, r.Code, r.Name, r.Count})
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.factory_industry_county WHERE month = $1`, month); err != nil {
		return res, err
	}
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.factory_industry_county (month, county_code, industry_code, industry_name, factories) VALUES`,
		vals, "")
	if err != nil {
		return res, fmt.Errorf("insert data.factory_industry_county: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var latest sql.NullTime
	if err := env.DB.QueryRowContext(ctx, `SELECT max(month)::timestamp FROM data.factory_industry_county`).Scan(&latest); err != nil {
		return res, err
	}
	if latest.Valid {
		t := latest.Time
		res.ObserveTime(time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, pipeline.Taipei).AddDate(0, 1, -1))
	}
	return res, nil
}
