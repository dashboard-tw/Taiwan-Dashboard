// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package moenvstat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const (
	DefaultRecyclingURL = "https://data.moenv.gov.tw/api/v2/stat_p_132"
	DefaultAQIDaysURL   = "https://data.moenv.gov.tw/api/v2/stat_p_115"
	DefaultTrophicURL   = "https://data.moenv.gov.tw/api/v2/stat_p_124"
)

const day = 24 * time.Hour

var pageSize = 1000

const maxPages = 30

// Decode 讀環境部 API v2 的 JSON，可以是陣列或 {"records": [...]}。
func Decode(body []byte) ([]map[string]string, error) {
	body = bytes.TrimSpace(pipeline.StripBOM(body))
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		if strings.Contains(string(body), "查無資料") {
			return nil, nil
		}
		return nil, fmt.Errorf("decode moenv response: %w", err)
	}
	var list []any
	switch v := raw.(type) {
	case []any:
		list = v
	case map[string]any:
		r, ok := v["records"].([]any)
		if !ok {
			return nil, fmt.Errorf("moenv response has no records")
		}
		list = r
	default:
		return nil, fmt.Errorf("unexpected moenv response")
	}
	out := make([]map[string]string, 0, len(list))
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		rec := make(map[string]string, len(m))
		for k, v := range m {
			if v != nil {
				rec[strings.ToLower(k)] = strings.TrimSpace(fmt.Sprint(v))
			}
		}
		out = append(out, rec)
	}
	return out, nil
}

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
		recs, err := Decode(body)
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

// Period：Month 為 0 代表全年。
type Period struct{ Year, Month int }

var rePeriod = regexp.MustCompile(`^(\d{2,3})\s*年\s*(?:(\d{1,2})\s*月)?$`)

// ParsePeriod 讀「115年 8月」或「114年」。
func ParsePeriod(s string) (Period, bool) {
	m := rePeriod.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return Period{}, false
	}
	y, _ := strconv.Atoi(m[1])
	p := Period{Year: y + 1911}
	if m[2] != "" {
		p.Month, _ = strconv.Atoi(m[2])
		if p.Month < 1 || p.Month > 12 {
			return Period{}, false
		}
	}
	return p, true
}

func (p Period) Kind() string {
	if p.Month == 0 {
		return "year"
	}
	return "month"
}

// Start 是該年 1 月 1 日或該月 1 日。
func (p Period) Start() time.Time {
	return time.Date(p.Year, time.Month(max(p.Month, 1)), 1, 0, 0, 0, 0, pipeline.Taipei)
}

// End 是該期最後一天。
func (p Period) End() time.Time {
	if p.Month == 0 {
		return p.Start().AddDate(1, 0, -1)
	}
	return p.Start().AddDate(0, 1, -1)
}

func isTotal(name string) bool {
	name = pipeline.NormalizeCountyText(name)
	return name == "總計" || name == "全國" || name == "合計"
}

// values 讀 value1..valueN，第一個值必填，其餘可以是空的。
func values(rec map[string]string, n int) ([]*float64, error) {
	out := make([]*float64, n)
	for i := range out {
		v, err := pipeline.ParseNumber(rec["value"+strconv.Itoa(i+1)])
		if err != nil {
			return nil, fmt.Errorf("value%d：%w", i+1, err)
		}
		if v != nil && *v < 0 {
			return nil, fmt.Errorf("value%d 是負數", i+1)
		}
		out[i] = v
	}
	if out[0] == nil {
		return nil, fmt.Errorf("value1 是空的")
	}
	return out, nil
}

func upsert(ctx context.Context, env pipeline.Env, table string, keys, cols []string, rows [][]any) (int, error) {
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
	rows = uniq
	all := append(append([]string{}, keys...), cols...)
	target := make([]string, len(cols))
	src := make([]string, len(cols))
	for i, c := range cols {
		target[i] = table + "." + c
		src[i] = "EXCLUDED." + c
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx,
		`INSERT INTO `+table+` (`+strings.Join(all, ", ")+`) VALUES`, rows,
		`ON CONFLICT (`+strings.Join(keys, ", ")+`) DO UPDATE SET `+pipeline.SetExcluded(cols)+`, ingested_at = now()
		 WHERE (`+strings.Join(target, ", ")+`) IS DISTINCT FROM (`+strings.Join(src, ", ")+`)`)
	if err != nil {
		return 0, fmt.Errorf("upsert %s: %w", table, err)
	}
	return n, tx.Commit()
}

// countyCodes 把縣市名稱換成代碼，總計列略過，對不到的縣市回報一次。
func countyCodes(ctx context.Context, env pipeline.Env, res *pipeline.Result, names []string) (map[string]string, error) {
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, n := range names {
		if _, done := out[n]; done || isTotal(n) {
			continue
		}
		code, ok := counties.Code(n)
		if !ok {
			res.Warnf("對不到的縣市：%s", n)
		}
		out[n] = code
	}
	return out, nil
}
