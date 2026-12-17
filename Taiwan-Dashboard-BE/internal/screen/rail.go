// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

type RailAlert struct {
	ID          string     `json:"id"`
	Operator    string     `json:"operator"`
	Line        *string    `json:"line"`
	Section     *string    `json:"section"`
	Summary     string     `json:"summary"`
	Severity    string     `json:"severity"` // major 重大、caution 需要注意
	Reason      *string    `json:"reason"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	PublishedAt *time.Time `json:"published_at"`
}

var railDatasets = []string{"rail_alert"}

func (s *Service) RailAlerts(ctx context.Context) ([]RailAlert, error) {
	list, _, err := s.railAlerts.Get(ctx, "rail", railDatasets, 5*time.Minute,
		func(ctx context.Context) ([]RailAlert, error) {
			rows, err := s.App.QueryContext(ctx, `
				SELECT operator, alert_id, title, description, reason, lines, starts_at, ends_at, published_at
				FROM data.rail_alert_active`)
			if err != nil {
				return nil, err
			}
			defer rows.Close()
			out := []RailAlert{}
			m := pgtype.NewMap()
			for rows.Next() {
				var (
					op, id string
					lines  []string
					a      RailAlert
				)
				if err := rows.Scan(&op, &id, &a.Title, &a.Description, &a.Reason, m.SQLScanner(&lines),
					&a.StartsAt, &a.EndsAt, &a.PublishedAt); err != nil {
					return nil, err
				}
				desc := ""
				if a.Description != nil {
					desc = *a.Description
				}
				a.ID = op + ":" + id
				a.Operator = railOperator(op)
				a.Line = railLine(lines)
				a.Section = railSection(desc)
				a.Summary, a.Severity = ClassifyRailAlert(a.Title, desc)
				out = append(out, a)
			}
			if err := rows.Err(); err != nil {
				return nil, err
			}
			SortRailAlerts(out)
			return out, nil
		})
	return list, err
}

func railOperator(op string) string {
	if op == "THSR" {
		return "高鐵"
	}
	return "臺鐵"
}

func railLine(lines []string) *string {
	if len(lines) == 0 {
		return nil
	}
	l := strings.Join(lines, "、")
	return &l
}

var railSectionRe = regexp.MustCompile(`^\s*([^:：<>=\s]+)\s*(?:<-->\s*([^:：<>=\s]+)\s*)?[:：]`)

func railSection(desc string) *string {
	m := railSectionRe.FindStringSubmatch(desc)
	if m == nil {
		return nil
	}
	s := m[1]
	if m[2] != "" && m[2] != m[1] {
		s += "至" + m[2]
	}
	return &s
}

func railBody(desc string) string {
	if i := strings.IndexAny(desc, ":："); i >= 0 && railSectionRe.MatchString(desc) {
		return strings.TrimSpace(desc[i+1:])
	}
	return strings.TrimSpace(desc)
}

type railRule struct {
	keywords []string
	summary  string
}

var (
	railMajor = []railRule{
		{[]string{"不通"}, "路線不通"},
		{[]string{"全線停止", "停止營運"}, "停止營運"},
		{[]string{"中斷"}, "中斷營運"},
		{[]string{"停駛"}, "停駛"},
	}
	railCaution = []railRule{
		{[]string{"單線雙向"}, "單線雙向行車"},
		{[]string{"慢行"}, "列車慢行"},
		{[]string{"延誤"}, "列車延誤"},
	}
)

// ClassifyRailAlert 回傳簡短狀態與嚴重程度，網站和 App 共用同一套規則
func ClassifyRailAlert(title, desc string) (summary, severity string) {
	body := railBody(desc)
	text := title + " " + body
	for _, r := range railMajor {
		for _, k := range r.keywords {
			if strings.Contains(text, k) {
				return r.summary, "major"
			}
		}
	}
	for _, r := range railCaution {
		for _, k := range r.keywords {
			if strings.Contains(text, k) {
				return r.summary, "caution"
			}
		}
	}
	switch {
	case strings.HasPrefix(body, "正常行駛"):
		return "正常行駛", "caution"
	case strings.Contains(body, "恢復行駛") && !strings.Contains(body, "俟"):
		return "已恢復行駛", "caution"
	case title != "" && utf8.RuneCountInString(title) <= 10:
		return title, "caution"
	}
	return "營運異動", "caution"
}

func SortRailAlerts(list []RailAlert) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if (a.Severity == "major") != (b.Severity == "major") {
			return a.Severity == "major"
		}
		switch {
		case a.PublishedAt == nil:
			return false
		case b.PublishedAt == nil:
			return true
		}
		return a.PublishedAt.After(*b.PublishedAt)
	})
}
