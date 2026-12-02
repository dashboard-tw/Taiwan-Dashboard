// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package population

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultMigrationURL = "https://www.ris.gov.tw/rs-opendata/api/v1/datastore/ODRP011/%d?page=%d"

type Migration struct {
	Code                string
	In, Out             int
	InWithin, OutWithin int
}

func ParseMigrationPage(body []byte) ([]Migration, int, error) {
	var doc struct {
		Code      string              `json:"responseCode"`
		Message   string              `json:"responseMessage"`
		TotalPage string              `json:"totalPage"`
		Data      []map[string]string `json:"responseData"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(body), &doc); err != nil {
		return nil, 0, fmt.Errorf("decode migration statistics: %w", err)
	}
	if !strings.HasSuffix(doc.Code, "-S") {
		return nil, 0, fmt.Errorf("戶政司回應 %s %s", doc.Code, doc.Message)
	}
	pages, _ := strconv.Atoi(doc.TotalPage)
	pair := func(r map[string]string, k string) (int, error) {
		sum := 0
		for _, s := range []string{"_m", "_f"} {
			v, err := pipeline.ParseNumber(r[k+s])
			if err != nil || v == nil || *v < 0 {
				return 0, fmt.Errorf("欄位 %s%s 不是數字：%q", k, s, r[k+s])
			}
			sum += int(*v)
		}
		return sum, nil
	}
	var out []Migration
	for _, r := range doc.Data {
		code := strings.TrimSpace(r["district_code"])
		if len(code) < 5 {
			continue
		}
		m := Migration{Code: code[:5]}
		var err error
		for _, f := range []struct {
			key string
			dst *int
		}{{"in_total", &m.In}, {"out_total", &m.Out}, {"in_other_town", &m.InWithin}, {"out_other_town", &m.OutWithin}} {
			if *f.dst, err = pair(r, f.key); err != nil {
				return nil, 0, err
			}
		}
		out = append(out, m)
	}
	return out, pages, nil
}

type MigrationPipeline struct {
	URL string
}

func (p *MigrationPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "migration_month",
		Name:         "各縣市每月遷入與遷出人數",
		SourceAgency: "內政部戶政司",
		SourceURL:    "https://data.gov.tw/dataset/77144",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   81 * 24 * time.Hour,
	}
}

const (
	migrationMonths   = 36
	migrationBackfill = 6
)

func (p *MigrationPipeline) fetchMonth(ctx context.Context, env pipeline.Env, month time.Time) (map[string]*Migration, error) {
	url := p.URL
	if url == "" {
		url = DefaultMigrationURL
	}
	out := map[string]*Migration{}
	for page, total := 1, 1; page <= total && page <= maxPages; page++ {
		u := fmt.Sprintf(url, rocMonth(month), page)
		body, err := env.Fetch.Get(ctx, u, u)
		var he *pipeline.HTTPError
		if errors.As(err, &he) && he.Status == 404 && page == 1 {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		rows, pages, err := ParseMigrationPage(body)
		if err != nil {
			return nil, fmt.Errorf("%d 第 %d 頁：%w", rocMonth(month), page, err)
		}
		total = pages
		for _, r := range rows {
			c := out[r.Code]
			if c == nil {
				c = &Migration{Code: r.Code}
				out[r.Code] = c
			}
			c.In += r.In - r.InWithin
			c.Out += r.Out - r.OutWithin
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func (p *MigrationPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	known, err := countyCodes(ctx, env)
	if err != nil {
		return res, err
	}
	have := map[string]bool{}
	rows, err := env.DB.QueryContext(ctx, `SELECT DISTINCT month FROM data.migration_month`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var m time.Time
		if err := rows.Scan(&m); err != nil {
			rows.Close()
			return res, err
		}
		have[m.Format("2006-01")] = true
		res.ObserveTime(time.Date(m.Year(), m.Month(), 1, 0, 0, 0, 0, pipeline.Taipei))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}

	now := env.Now().In(pipeline.Taipei)
	this := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, pipeline.Taipei)
	var months []time.Time
	for i := 1; i <= migrationMonths && len(months) < migrationBackfill; i++ {
		if m := this.AddDate(0, -i, 0); !have[m.Format("2006-01")] {
			months = append(months, m)
		}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	stored := 0
	for _, m := range months {
		counties, err := p.fetchMonth(ctx, env, m)
		if err != nil {
			return res, err
		}
		if counties == nil {
			continue
		}
		stored++
		for code, v := range counties {
			if !known[code] {
				res.Warnf("%s 有對不到的縣市代碼 %s", m.Format("2006-01"), code)
				continue
			}
			res.RowsFetched++
			r, err := tx.ExecContext(ctx, `
				INSERT INTO data.migration_month (month, county_code, moved_in, moved_out)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (month, county_code) DO UPDATE SET
					moved_in = EXCLUDED.moved_in, moved_out = EXCLUDED.moved_out, ingested_at = now()
				WHERE (data.migration_month.moved_in, data.migration_month.moved_out)
				      IS DISTINCT FROM (EXCLUDED.moved_in, EXCLUDED.moved_out)`,
				m, code, v.In, v.Out)
			if err != nil {
				return res, fmt.Errorf("upsert migration %s %s: %w", m.Format("2006-01"), code, err)
			}
			n, _ := r.RowsAffected()
			res.RowsInserted += int(n)
		}
		res.ObserveTime(m)
	}
	if stored == 0 && len(have) == 0 {
		return res, errors.New("找不到最近幾個月的遷入遷出資料")
	}
	return res, tx.Commit()
}
