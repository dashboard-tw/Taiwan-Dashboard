// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/screen"
)

const (
	WeatherChangeKey = "weather-change"
	weatherChangeAt  = 20

	coldLimit   = 10
	dryLimit    = 30
	rainLimit   = 60
	changeLimit = 5
)

// ForecastSource 給縣市預報的所有時段
type ForecastSource interface {
	CountyForecast(ctx context.Context, county string) ([]screen.WeatherPeriod, error)
}

// DayCompare 是今天和明天要比較的預報數字
type DayCompare struct {
	TodayMax    *int
	TodayPop    *int
	TomorrowMin *int
	TomorrowMax *int
	TomorrowPop *int
	TomorrowWx  string
}

func minPtr(a, b *int) *int {
	if b != nil && (a == nil || *b < *a) {
		return b
	}
	return a
}

func maxPtr(a, b *int) *int {
	if b != nil && (a == nil || *b > *a) {
		return b
	}
	return a
}

// CompareDays 從縣市預報取出今天和明天的數字
func CompareDays(periods []screen.WeatherPeriod, now time.Time) DayCompare {
	now = now.In(pipeline.Taipei)
	at := func(days, hour int) time.Time {
		return time.Date(now.Year(), now.Month(), now.Day()+days, hour, 0, 0, 0, pipeline.Taipei)
	}
	today0, today6, today18 := at(0, 0), at(0, 6), at(0, 18)
	tomorrow0, tomorrow6, tomorrow18 := at(1, 0), at(1, 6), at(1, 18)
	after0 := at(2, 0)
	var out DayCompare
	var wxStart time.Time
	for _, p := range periods {
		s, e := p.Start.In(pipeline.Taipei), p.End.In(pipeline.Taipei)
		if !s.Before(today6) && !e.After(today18) {
			out.TodayMax = maxPtr(out.TodayMax, p.MaxT)
		}
		if !s.Before(today0) && s.Before(tomorrow0) {
			out.TodayPop = maxPtr(out.TodayPop, p.Pop)
		}
		if !s.Before(today18) && e.After(tomorrow0) && !e.After(tomorrow18) {
			out.TomorrowMin = minPtr(out.TomorrowMin, p.MinT)
		}
		if !s.Before(tomorrow6) && !e.After(tomorrow18) {
			out.TomorrowMax = maxPtr(out.TomorrowMax, p.MaxT)
			if p.Wx != nil && *p.Wx != "" && (out.TomorrowWx == "" || s.Before(wxStart)) {
				out.TomorrowWx, wxStart = *p.Wx, s
			}
		}
		if !s.Before(tomorrow6) && s.Before(after0) {
			out.TomorrowPop = maxPtr(out.TomorrowPop, p.Pop)
		}
	}
	return out
}

// WeatherChangeText 照順序挑第一個成立的條件，都不成立時 ok 是 false
func WeatherChangeText(county string, d DayCompare) (title, body string, ok bool) {
	if d.TomorrowMin != nil && *d.TomorrowMin <= coldLimit {
		return "明天很冷", fmt.Sprintf("%s明天最低 %d°。", county, *d.TomorrowMin), true
	}
	if d.TodayPop != nil && *d.TodayPop < dryLimit && d.TomorrowPop != nil && *d.TomorrowPop >= rainLimit {
		return "明天可能下雨", fmt.Sprintf("%s明天降雨機率 %d%%。", county, *d.TomorrowPop), true
	}
	if d.TodayMax == nil || d.TomorrowMax == nil {
		return "", "", false
	}
	diff := *d.TomorrowMax - *d.TodayMax
	body = fmt.Sprintf("%s明天最高 %d°", county, *d.TomorrowMax)
	if d.TomorrowWx != "" {
		body += "，" + d.TomorrowWx
	}
	body += "。"
	switch {
	case diff >= changeLimit:
		return fmt.Sprintf("明天比今天熱 %d 度", diff), body, true
	case diff <= -changeLimit:
		return fmt.Sprintf("明天比今天冷 %d 度", -diff), body, true
	}
	return "", "", false
}

const (
	ChangeSend        = "send"
	ChangeNone        = "none"
	ChangeUnavailable = "unavailable"
)

// WeatherChange 是一個縣市的天氣變化結果，只有 send 有標題和內文
type WeatherChange struct {
	County string `json:"county"`
	Status string `json:"status"`
	Title  string `json:"title,omitempty"`
	Body   string `json:"body,omitempty"`
}

func (d DayCompare) complete() bool {
	return d.TodayMax != nil && d.TodayPop != nil && d.TomorrowMin != nil && d.TomorrowMax != nil && d.TomorrowPop != nil
}

type weatherChangeDevice struct{ id, county string }

func (e *Engine) countyNames(ctx context.Context) (map[string]string, error) {
	names := map[string]string{}
	err := e.sys(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT code, name FROM ref.county`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var code, name string
			if err := rows.Scan(&code, &name); err != nil {
				return err
			}
			names[code] = name
		}
		return rows.Err()
	})
	return names, err
}

// weatherChangeFor 算出一個縣市今晚要送的天氣變化通知
func (e *Engine) weatherChangeFor(ctx context.Context, county, name string, now time.Time) (WeatherChange, error) {
	out := WeatherChange{County: county, Status: ChangeNone}
	fs, ok := e.Source.(ForecastSource)
	if !ok {
		return out, errors.New("沒有縣市預報")
	}
	periods, err := fs.CountyForecast(ctx, county)
	if err != nil {
		return out, err
	}
	d := CompareDays(periods, now)
	if title, body, send := WeatherChangeText(name, d); send {
		out.Status, out.Title, out.Body = ChangeSend, title, body
	} else if !d.complete() {
		out.Status = ChangeUnavailable
	}
	return out, nil
}

// WeatherChange 查一個縣市現在的結果，不排送通知。通知停用時是 none
func (e *Engine) WeatherChange(ctx context.Context, county string) (WeatherChange, error) {
	names, err := e.countyNames(ctx)
	if err != nil {
		return WeatherChange{}, err
	}
	if names[county] == "" {
		return WeatherChange{}, fieldErr("county", "縣市代碼不存在")
	}
	var enabled bool
	err = e.sys(ctx, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM app.push_template WHERE key = $1 AND enabled AND trigger = $2)`,
			WeatherChangeKey, TriggerWeather).Scan(&enabled)
	})
	if err != nil || !enabled {
		return WeatherChange{County: county, Status: ChangeNone}, err
	}
	return e.weatherChangeFor(ctx, county, names[county], e.now())
}

// RunWeatherChange 每天 20 點把天氣變化通知排進送出佇列
func (e *Engine) RunWeatherChange(ctx context.Context) (int, error) {
	now := e.now().In(pipeline.Taipei)
	if now.Hour() != weatherChangeAt {
		return 0, nil
	}
	event := WeatherChangeKey + ":" + now.Format(time.DateOnly)
	var tmplID int64
	var due []weatherChangeDevice
	err := e.sys(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `SELECT id FROM app.push_template WHERE key = $1 AND enabled AND trigger = $2`,
			WeatherChangeKey, TriggerWeather).Scan(&tmplID)
		if err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, `
			SELECT d.id, d.county_code
			  FROM app.push_subscription s JOIN app.push_device d ON d.id = s.device_id
			 WHERE s.template_id = $1 AND d.county_code IS NOT NULL
			   AND NOT EXISTS (SELECT 1 FROM app.push_delivery x WHERE x.device_id = d.id AND x.event_key = $2)`, tmplID, event)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d weatherChangeDevice
			if err := rows.Scan(&d.id, &d.county); err != nil {
				return err
			}
			due = append(due, d)
		}
		return rows.Err()
	})
	if errors.Is(err, sql.ErrNoRows) || (err == nil && len(due) == 0) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	names, err := e.countyNames(ctx)
	if err != nil {
		return 0, err
	}
	type msg struct {
		title, body string
		ok          bool
	}
	byCounty := map[string]msg{}
	queued := 0
	for _, d := range due {
		m, seen := byCounty[d.county]
		if !seen {
			w, err := e.weatherChangeFor(ctx, d.county, names[d.county], now)
			if err != nil {
				return queued, err
			}
			m = msg{w.Title, w.Body, w.Status == ChangeSend && names[d.county] != ""}
			byCounty[d.county] = m
		}
		if !m.ok {
			continue
		}
		err := e.sys(ctx, func(tx *sql.Tx) error {
			res, err := tx.ExecContext(ctx, `
				INSERT INTO app.push_delivery (device_id, template_id, template_key, event_key, county_code, title, body)
				VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT (device_id, event_key) DO NOTHING`,
				d.id, tmplID, WeatherChangeKey, event, d.county, m.title, m.body)
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			queued += int(n)
			return nil
		})
		if err != nil {
			return queued, err
		}
	}
	if queued > 0 {
		e.poke()
	}
	return queued, nil
}

// previewWeatherChange 列出現在的預報會送出通知的縣市
func (e *Engine) previewWeatherChange(ctx context.Context) ([]PreviewItem, error) {
	names, err := e.countyNames(ctx)
	if err != nil {
		return nil, err
	}
	var codes []string
	for code := range names {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	out := []PreviewItem{}
	now := e.now()
	for _, code := range codes {
		w, err := e.weatherChangeFor(ctx, code, names[code], now)
		if err != nil {
			return nil, err
		}
		if w.Status == ChangeSend {
			out = append(out, PreviewItem{County: names[code], Title: w.Title, Body: w.Body})
		}
	}
	return out, nil
}
