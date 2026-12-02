// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package drinkwater

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/sources/moenvstat"
)

const (
	DefaultTapURL      = "https://data.moenv.gov.tw/api/v2/stat_p_122"
	DefaultPackagedURL = "https://data.moenv.gov.tw/api/v2/dws_p_06"
)

const day = 24 * time.Hour

var pageSize = 1000

const maxPages = 30

func fetchAll(ctx context.Context, env pipeline.Env, base, key string) ([]map[string]string, error) {
	if key == "" {
		return nil, fmt.Errorf("%w：未設定 MOENV_API_KEY", pipeline.ErrNotConfigured)
	}
	limit := strconv.Itoa(pageSize)
	var all []map[string]string
	for page := 0; page < maxPages; page++ {
		offset := strconv.Itoa(page * pageSize)
		q := url.Values{"format": {"JSON"}, "limit": {limit}, "offset": {offset}, "api_key": {key}}
		body, err := env.Fetch.Get(ctx, base+"?"+q.Encode(), base+"?format=JSON&limit="+limit+"&offset="+offset+"&api_key=***")
		if err != nil {
			return nil, err
		}
		recs, err := moenvstat.Decode(body)
		if err != nil {
			return nil, err
		}
		all = append(all, recs...)
		if len(recs) < pageSize {
			return all, nil
		}
	}
	return nil, fmt.Errorf("%s 超過 %d 頁", base, maxPages)
}

// count 讀非負整數。
func count(s string) (int, error) {
	v, err := pipeline.ParseNumber(s)
	if err != nil {
		return 0, err
	}
	if v == nil {
		return 0, fmt.Errorf("是空的")
	}
	if *v < 0 || *v != float64(int(*v)) {
		return 0, fmt.Errorf("不是非負整數：%s", s)
	}
	return int(*v), nil
}

// ParseROCDate 讀「1150521」這種民國日期。
func ParseROCDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 6 || len(s) > 7 {
		return time.Time{}, false
	}
	y, err1 := strconv.Atoi(s[:len(s)-4])
	m, err2 := strconv.Atoi(s[len(s)-4 : len(s)-2])
	d, err3 := strconv.Atoi(s[len(s)-2:])
	if err1 != nil || err2 != nil || err3 != nil || y < 1 {
		return time.Time{}, false
	}
	t := time.Date(y+1911, time.Month(m), d, 0, 0, 0, 0, pipeline.Taipei)
	if t.Month() != time.Month(m) || t.Day() != d {
		return time.Time{}, false
	}
	return t, true
}

func upsert(ctx context.Context, tx *sql.Tx, table string, keys, cols []string, rows [][]any) (int, error) {
	seen := map[string]int{}
	var uniq [][]any
	for _, r := range rows {
		k := fmt.Sprint(r[:len(keys)]...)
		if i, ok := seen[k]; ok {
			uniq[i] = r
			continue
		}
		seen[k] = len(uniq)
		uniq = append(uniq, r)
	}
	all := append(append([]string{}, keys...), cols...)
	target := make([]string, len(cols))
	src := make([]string, len(cols))
	for i, c := range cols {
		target[i] = table + "." + c
		src[i] = "EXCLUDED." + c
	}
	n, err := pipeline.InsertRows(ctx, tx,
		`INSERT INTO `+table+` (`+strings.Join(all, ", ")+`) VALUES`, uniq,
		`ON CONFLICT (`+strings.Join(keys, ", ")+`) DO UPDATE SET `+pipeline.SetExcluded(cols)+`, ingested_at = now()
		 WHERE (`+strings.Join(target, ", ")+`) IS DISTINCT FROM (`+strings.Join(src, ", ")+`)`)
	if err != nil {
		return 0, fmt.Errorf("upsert %s: %w", table, err)
	}
	return n, nil
}
