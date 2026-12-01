// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package moenvcase

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/sources/moenvstat"
)

const (
	DefaultComplaintURL  = "https://data.moenv.gov.tw/api/v2/stat_p_134"
	DefaultFineCountURL  = "https://data.moenv.gov.tw/api/v2/stat_p_136"
	DefaultFineAmountURL = "https://data.moenv.gov.tw/api/v2/stat_p_138"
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

func isTotal(name string) bool {
	name = pipeline.NormalizeCountyText(name)
	return name == "總計" || name == "全國" || name == "合計"
}

// numbers 讀指定的欄位，第一個欄位必填。
func numbers(rec map[string]string, keys []string) ([]*float64, error) {
	out := make([]*float64, len(keys))
	for i, k := range keys {
		v, err := pipeline.ParseNumber(rec[k])
		if err != nil {
			return nil, fmt.Errorf("%s：%w", k, err)
		}
		if v != nil && *v < 0 {
			return nil, fmt.Errorf("%s 是負數", k)
		}
		out[i] = v
	}
	if out[0] == nil {
		return nil, fmt.Errorf("%s 是空的", keys[0])
	}
	return out, nil
}

func valueKeys(nums ...int) []string {
	out := make([]string, len(nums))
	for i, n := range nums {
		out[i] = "value" + strconv.Itoa(n)
	}
	return out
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

// Row 是一個縣市一個統計期的數字，Values[0] 是總計。
type Row struct {
	moenvstat.Period
	County string
	Values []*float64
}

func parseRows(recs []map[string]string, keys []string) ([]Row, []string) {
	var out []Row
	var warnings []string
	for i, rec := range recs {
		p, ok := moenvstat.ParsePeriod(rec["item1"])
		if !ok {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆的統計期看不懂：%s", i+1, rec["item1"]))
			continue
		}
		county := rec["item2"]
		v, err := numbers(rec, keys)
		if err == nil && county == "" {
			err = fmt.Errorf("沒有縣市")
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆（%s %s）：%v", i+1, rec["item1"], county, err))
			continue
		}
		out = append(out, Row{Period: p, County: county, Values: v})
	}
	return out, warnings
}

func rowCodes(ctx context.Context, env pipeline.Env, res *pipeline.Result, list []Row) (map[string]string, error) {
	names := make([]string, len(list))
	for i, r := range list {
		names[i] = r.County
	}
	return countyCodes(ctx, env, res, names)
}
