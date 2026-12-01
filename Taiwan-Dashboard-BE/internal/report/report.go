// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package report summarises site and API usage for a date range, for monthly reports and partner reports.
package report

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"dashboard.tw/backend/internal/db"
)

type Dataset struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Agency   string `json:"agency"`
	TDX      bool   `json:"tdx"`
	Requests int64  `json:"requests"`
}

type Pipeline struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Runs    int64  `json:"runs"`
	Success int64  `json:"success"`
	Partial int64  `json:"partial"`
	Failed  int64  `json:"failed"`
}

// TDXPage is a dashboard that shows TDX data.
type TDXPage struct {
	Slug     string   `json:"slug"`
	Name     string   `json:"name"`
	Datasets []string `json:"datasets"`
}

type Tool struct {
	Name  string `json:"name"`
	Calls int64  `json:"calls"`
}

type Report struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`

	Visits      int64      `json:"visits"`
	PeakDay     string     `json:"peak_day"`
	PeakVisits  int64      `json:"peak_visits"`
	Users       int64      `json:"users"`
	NewUsers    int64      `json:"new_users"`
	APIRequests int64      `json:"api_requests"`
	APIBytes    int64      `json:"api_bytes"`
	APIRejected int64      `json:"api_rejected"`
	ActiveKeys  int64      `json:"active_keys"`
	Datasets    []Dataset  `json:"datasets"`
	TDXRequests int64      `json:"tdx_requests"`
	MCPCalls    int64      `json:"mcp_calls"`
	MCPUsers    int64      `json:"mcp_users"`
	MCPTools    []Tool     `json:"mcp_tools"`
	Showcase    int64      `json:"showcase"`
	Pipelines   []Pipeline `json:"pipelines"`
	RunsSince   string     `json:"runs_since"`
	TDXPages    []TDXPage  `json:"tdx_pages"`
}

// Build reads the usage tables for the Taipei dates from and to, both inclusive.
func Build(ctx context.Context, conn *sql.DB, from, to time.Time) (*Report, error) {
	r := &Report{From: from, To: to}
	f, t := from.Format(time.DateOnly), to.Format(time.DateOnly)
	end := to.AddDate(0, 0, 1)
	err := db.AsSystem(ctx, conn, func(tx *sql.Tx) error {
		row := func(q string, dest ...any) error { return tx.QueryRowContext(ctx, q, f, t).Scan(dest...) }
		if err := row(`SELECT coalesce(sum(visits), 0) FROM app.site_visit_daily WHERE day BETWEEN $1 AND $2`, &r.Visits); err != nil {
			return err
		}
		var peak sql.NullTime
		if err := tx.QueryRowContext(ctx, `
			SELECT day, visits FROM app.site_visit_daily WHERE day BETWEEN $1 AND $2 ORDER BY visits DESC, day LIMIT 1`, f, t).
			Scan(&peak, &r.PeakVisits); err != nil && err != sql.ErrNoRows {
			return err
		}
		if peak.Valid {
			r.PeakDay = peak.Time.Format(time.DateOnly)
		}
		if err := tx.QueryRowContext(ctx, `
			SELECT count(*), count(*) FILTER (WHERE created_at >= $1 AND created_at < $2)
			  FROM app.users WHERE status = 'active' AND NOT is_dev AND created_at < $2`, from, end).
			Scan(&r.Users, &r.NewUsers); err != nil {
			return err
		}
		if err := row(`
			SELECT coalesce(sum(requests), 0), coalesce(sum(bytes), 0), coalesce(sum(rejected), 0),
			       count(DISTINCT api_key_id) FILTER (WHERE requests > 0)
			  FROM app.api_usage_daily WHERE day BETWEEN $1 AND $2`,
			&r.APIRequests, &r.APIBytes, &r.APIRejected, &r.ActiveKeys); err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, `
			SELECT u.dataset, coalesce(d.name, u.dataset), coalesce(d.source_agency, ''),
			       coalesce(d.source_url ILIKE '%tdx%', false), sum(u.requests)
			  FROM app.api_usage_dataset_daily u LEFT JOIN app.dataset d ON d.id = u.dataset
			 WHERE u.day BETWEEN $1 AND $2
			 GROUP BY 1, 2, 3, 4 ORDER BY 5 DESC, 1`, f, t)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d Dataset
			if err := rows.Scan(&d.ID, &d.Name, &d.Agency, &d.TDX, &d.Requests); err != nil {
				rows.Close()
				return err
			}
			if d.TDX {
				r.TDXRequests += d.Requests
			}
			if strings.HasPrefix(d.ID, "_") {
				d.Name, d.Agency = "資料集清單與說明", "本站"
			}
			r.Datasets = append(r.Datasets, d)
		}
		rows.Close()
		if err := row(`
			SELECT coalesce(sum(calls), 0), count(DISTINCT user_id) FROM app.mcp_usage_daily WHERE day BETWEEN $1 AND $2`,
			&r.MCPCalls, &r.MCPUsers); err != nil {
			return err
		}
		rows, err = tx.QueryContext(ctx, `
			SELECT tool, sum(calls) FROM app.mcp_usage_daily WHERE day BETWEEN $1 AND $2 GROUP BY 1 ORDER BY 2 DESC, 1`, f, t)
		if err != nil {
			return err
		}
		for rows.Next() {
			var m Tool
			if err := rows.Scan(&m.Name, &m.Calls); err != nil {
				rows.Close()
				return err
			}
			r.MCPTools = append(r.MCPTools, m)
		}
		rows.Close()
		if err := tx.QueryRowContext(ctx, `
			SELECT count(*) FROM app.showcase_app WHERE published IS NOT NULL AND published_at < $1`, end).
			Scan(&r.Showcase); err != nil {
			return err
		}
		rows, err = tx.QueryContext(ctx, `
			SELECT d.slug, d.name, array_agg(DISTINCT x.name ORDER BY x.name)
			  FROM app.dashboard d
			  JOIN app.dashboard_component dc ON dc.dashboard_id = d.id
			  JOIN app.component c ON c.id = dc.component_id
			  JOIN app.dataset x ON x.id = ANY (c.dataset_ids)
			 WHERE x.source_url ILIKE '%tdx%'
			 GROUP BY d.slug, d.name, d.sort_order ORDER BY d.sort_order, d.slug`)
		if err != nil {
			return err
		}
		m := pgtype.NewMap()
		for rows.Next() {
			var pg TDXPage
			if err := rows.Scan(&pg.Slug, &pg.Name, m.SQLScanner(&pg.Datasets)); err != nil {
				rows.Close()
				return err
			}
			r.TDXPages = append(r.TDXPages, pg)
		}
		rows.Close()
		var since sql.NullTime
		if err := tx.QueryRowContext(ctx, `
			SELECT min(started_at) FROM app.pipeline_run WHERE started_at >= $1 AND started_at < $2`, from, end).
			Scan(&since); err != nil {
			return err
		}
		if since.Valid {
			r.RunsSince = since.Time.In(from.Location()).Format(time.DateOnly)
		}
		rows, err = tx.QueryContext(ctx, `
			SELECT p.dataset_id, coalesce(d.name, p.dataset_id), count(*),
			       count(*) FILTER (WHERE p.status = 'success'),
			       count(*) FILTER (WHERE p.status = 'partial'),
			       count(*) FILTER (WHERE p.status = 'failed')
			  FROM app.pipeline_run p JOIN app.dataset d ON d.id = p.dataset_id
			 WHERE d.source_url ILIKE '%tdx%' AND p.started_at >= $1 AND p.started_at < $2 AND p.status <> 'running'
			 GROUP BY 1, 2 ORDER BY 1`, from, end)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p Pipeline
			if err := rows.Scan(&p.ID, &p.Name, &p.Runs, &p.Success, &p.Partial, &p.Failed); err != nil {
				return err
			}
			r.Pipelines = append(r.Pipelines, p)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return r, nil
}

func n(v int64) string {
	s := fmt.Sprint(v)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func pct(a, b int64) string {
	if b == 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f%%", float64(a)*100/float64(b))
}

// Markdown writes the report as Markdown. Visits come from the site's own counter.
// Page views by topic come from Google Analytics and are not part of this report.
func (r *Report) Markdown(w io.Writer) error {
	var b strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	p("# 臺灣儀表板使用統計")
	p("")
	p("期間：%s 至 %s", r.From.Format(time.DateOnly), r.To.Format(time.DateOnly))
	p("")
	p("## 網站")
	p("")
	p("| 項目 | 數值 |")
	p("|---|---|")
	p("| 瀏覽人次 | %s |", n(r.Visits))
	if r.PeakDay != "" {
		p("| 單日最高 | %s（%s） |", n(r.PeakVisits), r.PeakDay)
	}
	p("| 註冊帳號 | %s |", n(r.Users))
	p("| 期間新註冊 | %s |", n(r.NewUsers))
	p("| 應用活化上架作品 | %s |", n(r.Showcase))
	p("")
	p("## 開放資料 API")
	p("")
	p("| 項目 | 數值 |")
	p("|---|---|")
	p("| 請求次數 | %s |", n(r.APIRequests))
	p("| 傳輸量 | %.1f MB |", float64(r.APIBytes)/(1<<20))
	p("| 超過額度被拒 | %s |", n(r.APIRejected))
	p("| 有使用的憑證 | %s |", n(r.ActiveKeys))
	p("| TDX 資料集請求次數 | %s |", n(r.TDXRequests))
	p("| MCP 呼叫次數 | %s |", n(r.MCPCalls))
	p("| MCP 使用帳號 | %s |", n(r.MCPUsers))
	if len(r.Datasets) > 0 {
		p("")
		p("### 各資料集請求次數")
		p("")
		p("| 資料集 | 提供機關 | 請求次數 |")
		p("|---|---|---|")
		for _, d := range r.Datasets {
			name := d.Name
			if d.TDX {
				name += "（TDX）"
			}
			p("| %s | %s | %s |", name, d.Agency, n(d.Requests))
		}
	}
	if len(r.MCPTools) > 0 {
		p("")
		p("### MCP 工具呼叫次數")
		p("")
		p("| 工具 | 次數 |")
		p("|---|---|")
		for _, m := range r.MCPTools {
			p("| %s | %s |", m.Name, n(m.Calls))
		}
	}
	if len(r.Pipelines) > 0 {
		p("")
		p("## TDX 資料更新")
		p("")
		if r.RunsSince != "" && r.RunsSince > r.From.Format(time.DateOnly) {
			p("執行紀錄自 %s 起。紀錄保留 90 天，較早的期間請以當月的月報為準。", r.RunsSince)
			p("")
		}
		p("| 資料集 | 更新次數 | 成功 | 部分成功 | 失敗 | 成功率 |")
		p("|---|---|---|---|---|---|")
		for _, x := range r.Pipelines {
			p("| %s | %s | %s | %s | %s | %s |", x.Name, n(x.Runs), n(x.Success), n(x.Partial), n(x.Failed), pct(x.Success, x.Runs))
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}
