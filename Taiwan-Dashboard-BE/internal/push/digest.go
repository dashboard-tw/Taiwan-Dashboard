// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/screen"
)

// Digest 是一台裝置的每日早報設定
type Digest struct {
	Enabled bool     `json:"enabled"`
	Time    string   `json:"time"`
	Items   []string `json:"items"`
}

type DigestItem struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// DigestItems 是早報能放的項目，照顯示順序
var DigestItems = []DigestItem{
	{"temp", "氣溫"}, {"weather", "天氣"}, {"rain", "降雨機率"}, {"aqi", "空氣品質"}, {"uv", "紫外線"},
}

const digestKey = "digest"

// DigestTimes 是可以選的時間，05:00 到 10:00 每 30 分鐘一個
func DigestTimes() []string {
	var out []string
	for m := 5 * 60; m <= 10*60; m += 30 {
		out = append(out, minuteText(m))
	}
	return out
}

func minuteText(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

func (e *Engine) deviceExists(ctx context.Context, tx *sql.Tx, device string) error {
	var ok bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM app.push_device WHERE id = $1)`, device).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return ErrNoDevice
	}
	return nil
}

// SaveDigest 存早報設定
func (e *Engine) SaveDigest(ctx context.Context, device string, d Digest) error {
	if !ValidDeviceID(device) {
		return ErrNoDevice
	}
	at := -1
	for _, t := range DigestTimes() {
		if t == d.Time {
			h, _ := strconv.Atoi(t[:2])
			m, _ := strconv.Atoi(t[3:])
			at = h*60 + m
		}
	}
	if at < 0 {
		return fieldErr("time", "時間只能是 05:00 到 10:00 的整點或半點")
	}
	if len(d.Items) == 0 {
		return fieldErr("items", "至少要選一項")
	}
	chosen := map[string]bool{}
	for _, k := range d.Items {
		known := false
		for _, it := range DigestItems {
			known = known || it.Key == k
		}
		if !known {
			return fieldErr("items", "不支援這個項目："+k)
		}
		chosen[k] = true
	}
	items := []string{}
	for _, it := range DigestItems {
		if chosen[it.Key] {
			items = append(items, it.Key)
		}
	}
	return e.sys(ctx, func(tx *sql.Tx) error {
		if err := e.deviceExists(ctx, tx, device); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO app.push_digest (device_id, enabled, at_minute, items) VALUES ($1, $2, $3, $4)
			ON CONFLICT (device_id) DO UPDATE SET enabled = EXCLUDED.enabled, at_minute = EXCLUDED.at_minute,
			       items = EXCLUDED.items, updated_at = now()`, device, d.Enabled, at, items)
		return err
	})
}

// TodayWeather 是縣市今天的預報
type TodayWeather struct {
	MinT, MaxT *int
	Wx         string
	Pop        *int
	UVI        *int
}

// WeatherSource 給早報縣市今天的預報
type WeatherSource interface {
	TodayWeather(ctx context.Context, county string) (TodayWeather, error)
}

func aqiLevel(v float64) string {
	v = math.Round(v)
	switch {
	case v <= 50:
		return "良好"
	case v <= 100:
		return "普通"
	case v <= 150:
		return "對敏感族群不健康"
	case v <= 200:
		return "對所有族群不健康"
	case v <= 300:
		return "非常不健康"
	}
	return "危害"
}

func uvLevel(v int) string {
	switch {
	case v <= 2:
		return "低量"
	case v <= 5:
		return "中量"
	case v <= 7:
		return "高量"
	case v <= 10:
		return "過量"
	}
	return "危險"
}

// DigestBody 照勾選的項目組出早報內文。aqi 是 nil 時略過空氣品質
func DigestBody(items []string, w *TodayWeather, aqi *float64) string {
	chosen := map[string]bool{}
	for _, k := range items {
		chosen[k] = true
	}
	var b strings.Builder
	if w != nil {
		temp := chosen["temp"] && w.MinT != nil && w.MaxT != nil
		wx := chosen["weather"] && w.Wx != ""
		switch {
		case temp && wx:
			fmt.Fprintf(&b, "今天 %d 到 %d 度，%s。", *w.MinT, *w.MaxT, w.Wx)
		case temp:
			fmt.Fprintf(&b, "今天 %d 到 %d 度。", *w.MinT, *w.MaxT)
		case wx:
			fmt.Fprintf(&b, "今天%s。", w.Wx)
		}
		if chosen["rain"] && w.Pop != nil {
			fmt.Fprintf(&b, "降雨機率 %d%%。", *w.Pop)
		}
	}
	if chosen["aqi"] && aqi != nil {
		fmt.Fprintf(&b, "空氣品質%s。", aqiLevel(*aqi))
	}
	if chosen["uv"] && w != nil && w.UVI != nil {
		fmt.Fprintf(&b, "紫外線%s。", uvLevel(*w.UVI))
	}
	return b.String()
}

func countyValue(rows component.Rows, county string) *float64 {
	data, cc := column(rows, "data"), column(rows, "county_code")
	if data < 0 || cc < 0 {
		return nil
	}
	for _, r := range rows.Values {
		if strings.TrimSpace(cell(r[cc])) == county {
			if v, ok := num(r[data]); ok {
				return &v
			}
		}
	}
	return nil
}

type digestDevice struct {
	id, county string
	items      []string
}

// RunDigest 把這個半小時要發的早報排進送出佇列
func (e *Engine) RunDigest(ctx context.Context) (int, error) {
	now := e.now().In(pipeline.Taipei)
	slot := now.Hour()*60 + now.Minute()/30*30
	event := digestKey + ":" + now.Format(time.DateOnly)
	var due []digestDevice
	err := e.sys(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
			SELECT d.id, d.county_code, g.items
			  FROM app.push_digest g JOIN app.push_device d ON d.id = g.device_id
			 WHERE g.enabled AND g.at_minute = $1 AND cardinality(g.items) > 0 AND d.county_code IS NOT NULL
			   AND NOT EXISTS (SELECT 1 FROM app.push_delivery x WHERE x.device_id = d.id AND x.event_key = $2)`, slot, event)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d digestDevice
			if err := rows.Scan(&d.id, &d.county, pgtype.NewMap().SQLScanner(&d.items)); err != nil {
				return err
			}
			due = append(due, d)
		}
		return rows.Err()
	})
	if err != nil || len(due) == 0 {
		return 0, err
	}

	var aqiRows component.Rows
	var meta Meta
	aqiOK := false
	if e.Source != nil {
		var err error
		aqiRows, meta, err = e.Source.Rows(ctx, "aqi-by-county")
		aqiOK = err == nil
	}
	weather := map[string]*TodayWeather{}
	today := func(county string) *TodayWeather {
		if w, ok := weather[county]; ok {
			return w
		}
		var w *TodayWeather
		if ws, ok := e.Source.(WeatherSource); ok {
			if v, err := ws.TodayWeather(ctx, county); err == nil {
				w = &v
			}
		}
		weather[county] = w
		return w
	}
	queued := 0
	for _, d := range due {
		var aqi *float64
		if aqiOK {
			aqi = countyValue(aqiRows, d.county)
		}
		body := DigestBody(d.items, today(d.county), aqi)
		if body == "" {
			continue
		}
		title := meta.Counties[d.county] + "早安"
		err := e.sys(ctx, func(tx *sql.Tx) error {
			if title == "早安" {
				if err := tx.QueryRowContext(ctx, `SELECT name || '早安' FROM ref.county WHERE code = $1`, d.county).Scan(&title); err != nil {
					return err
				}
			}
			res, err := tx.ExecContext(ctx, `
				INSERT INTO app.push_delivery (device_id, template_key, event_key, county_code, title, body)
				VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (device_id, event_key) DO NOTHING`,
				d.id, digestKey, event, d.county, title, body)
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

// TodayFrom 從天氣 API 的回應取出今天的預報。白天是包含今天中午的時段
func TodayFrom(w *screen.Weather, now time.Time) TodayWeather {
	var out TodayWeather
	day := now.Format(time.DateOnly)
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	for _, p := range w.Periods {
		if !p.End.After(now) || p.Start.After(noon) {
			continue
		}
		if p.MinT != nil && (out.MinT == nil || *p.MinT < *out.MinT) {
			out.MinT = p.MinT
		}
		if p.MaxT != nil && (out.MaxT == nil || *p.MaxT > *out.MaxT) {
			out.MaxT = p.MaxT
		}
		if !p.Start.After(noon) && p.End.After(noon) {
			if p.Wx != nil {
				out.Wx = *p.Wx
			}
			out.Pop = p.Pop
		}
	}
	for _, d := range w.Daily {
		if d.Date == day {
			out.UVI = d.UVI
		}
	}
	return out
}
