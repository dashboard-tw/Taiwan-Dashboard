// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// ---------- 公司登記家數異動（經濟部商業發展署，每月、各縣市） ----------

const companyNID = 9348

// 保留最近三年
const companyMonths = 36

type CompanyPipeline struct{ Base string }

func (p *CompanyPipeline) Dataset() pipeline.Dataset {
	return ds("company_county", "公司登記家數異動（各縣市每月）", "經濟部商業發展署", "https://data.gov.tw/dataset/9348", 30*day, 75*day)
}

var companyMonthRe = regexp.MustCompile(`^(\d{4})年(\d{1,2})月`)

// CompanyMonth 讀資源說明「2026年10月」，回傳該月 1 日。
func CompanyMonth(desc string) (string, bool) {
	m := companyMonthRe.FindStringSubmatch(strings.TrimSpace(desc))
	if m == nil {
		return "", false
	}
	y, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	if mo < 1 || mo > 12 {
		return "", false
	}
	return time.Date(y, time.Month(mo), 1, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly), true
}

// ParseCompany：一個月份的檔案，每列一個縣市，總計列存成 TW。
func ParseCompany(b []byte, month string, counties *pipeline.Counties) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	for _, h := range []string{"縣市別", "新設立家數", "新設立資本額", "解散撤銷及廢止家數", "解散撤銷及廢止資本額", "本月底家數", "本月底資本額"} {
		if _, ok := hdr[h]; !ok {
			return nil, fmt.Errorf("公司登記統計少了欄位 %s", h)
		}
	}
	var out [][]any
	hasTotal := false
	for _, rec := range rows {
		name := col(rec, hdr, "縣市別")
		area := ""
		if name == "總計" {
			area = "TW"
			hasTotal = true
		} else if c, ok := countyCode(counties, name); ok {
			area = c
		}
		if area == "" {
			continue
		}
		out = append(out, []any{month, area,
			numOr0(col(rec, hdr, "新設立家數")), numOr0(col(rec, hdr, "新設立資本額")),
			numOr0(col(rec, hdr, "解散撤銷及廢止家數")), numOr0(col(rec, hdr, "解散撤銷及廢止資本額")),
			numOr0(col(rec, hdr, "本月底家數")), numOr0(col(rec, hdr, "本月底資本額"))})
	}
	if !hasTotal {
		return nil, fmt.Errorf("公司登記統計 %s 沒有總計列", month)
	}
	return out, nil
}

func (p *CompanyPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	list, err := distributions(ctx, env, p.Base, companyNID)
	if err != nil {
		return res, err
	}
	now := env.Now().In(pipeline.Taipei)
	since := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, pipeline.Taipei).AddDate(0, -companyMonths, 0).Format(time.DateOnly)
	urls := map[string]string{}
	for _, d := range list {
		if d.Format != "CSV" {
			continue
		}
		if m, ok := CompanyMonth(d.Desc); ok && m >= since {
			urls[m] = d.URL
		}
	}
	if len(urls) == 0 {
		return res, fmt.Errorf("資料集 %d 找不到最近的月份檔", companyNID)
	}

	have := map[string]bool{}
	rows, err := env.DB.QueryContext(ctx, `SELECT DISTINCT to_char(month, 'YYYY-MM-DD') FROM data.company_county`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			rows.Close()
			return res, err
		}
		have[m] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}

	var months []string
	for m := range urls {
		if !have[m] {
			months = append(months, m)
		}
	}
	sort.Strings(months)

	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var data [][]any
	for _, m := range months {
		b, err := get(ctx, env, urls[m])
		if err != nil {
			return res, err
		}
		r, err := ParseCompany(b, m, counties)
		if err != nil {
			return res, err
		}
		if len(r) < 20 {
			return res, fmt.Errorf("公司登記統計 %s 只有 %d 個縣市", m, len(r))
		}
		data = append(data, r...)
	}
	res.RowsFetched = len(data)

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.company_county WHERE month < $1`, since); err != nil {
		return res, err
	}
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.company_county (month, area, new_count, new_capital, closed_count, closed_capital, total_count, total_capital) VALUES`,
		data, `ON CONFLICT (month, area) DO UPDATE SET new_count = EXCLUDED.new_count, new_capital = EXCLUDED.new_capital,
		closed_count = EXCLUDED.closed_count, closed_capital = EXCLUDED.closed_capital,
		total_count = EXCLUDED.total_count, total_capital = EXCLUDED.total_capital`)
	if err != nil {
		return res, fmt.Errorf("insert data.company_county: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var latest sql.NullTime
	if err := env.DB.QueryRowContext(ctx, `SELECT max(month)::timestamp FROM data.company_county`).Scan(&latest); err != nil {
		return res, err
	}
	if latest.Valid {
		t := latest.Time
		res.ObserveTime(time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, pipeline.Taipei).AddDate(0, 1, -1))
	}
	return res, nil
}
