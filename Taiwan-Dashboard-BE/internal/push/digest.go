// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/pipeline"
)

// Digest 是一台裝置的每日早報設定
type Digest struct {
	Enabled bool     `json:"enabled"`
	Time    string   `json:"time"`
	Slugs   []string `json:"slugs"`
}

const (
	maxDigestSlugs  = 5
	digestKey       = "digest"
	defaultDigestAt = 7*60 + 30
)

var digestTimeRe = regexp.MustCompile(`^([01][0-9]|2[0-3]):(00|30)$`)

// DigestSlugs 是早報能寫成一句話的首頁元件
var DigestSlugs = map[string]bool{
	"county-forecast": true, "aqi-by-county": true, "reservoir-by-county": true, "weather-warning-by-county": true,
	"quake-max-intensity-by-county": true, "water-outage-by-county": true, "power-load-today": true, "rail-alert-list": true,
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

func (e *Engine) GetDigest(ctx context.Context, device string) (Digest, error) {
	d := Digest{Time: minuteText(defaultDigestAt), Slugs: []string{}}
	if !ValidDeviceID(device) {
		return d, fieldErr("device_id", "裝置代碼格式不對")
	}
	err := e.sys(ctx, func(tx *sql.Tx) error {
		if err := e.deviceExists(ctx, tx, device); err != nil {
			return err
		}
		var at int
		var slugs []string
		err := tx.QueryRowContext(ctx, `SELECT enabled, at_minute, slugs FROM app.push_digest WHERE device_id = $1`, device).
			Scan(&d.Enabled, &at, pgArray(&slugs))
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		d.Time, d.Slugs = minuteText(at), slugs
		if d.Slugs == nil {
			d.Slugs = []string{}
		}
		return nil
	})
	return d, err
}

// SaveDigest 存早報設定。allowed 回報元件是否在首頁
func (e *Engine) SaveDigest(ctx context.Context, device string, d Digest, allowed func(string) bool) error {
	if !ValidDeviceID(device) {
		return fieldErr("device_id", "裝置代碼格式不對")
	}
	if !digestTimeRe.MatchString(d.Time) {
		return fieldErr("time", "時間只能是整點或半點，例如 07:30")
	}
	if len(d.Slugs) > maxDigestSlugs {
		return fieldErr("slugs", "最多選 5 個主題")
	}
	seen := map[string]bool{}
	slugs := []string{}
	for _, s := range d.Slugs {
		if !DigestSlugs[s] || (allowed != nil && !allowed(s)) {
			return fieldErr("slugs", "不支援這個主題："+s)
		}
		if !seen[s] {
			seen[s] = true
			slugs = append(slugs, s)
		}
	}
	h, _ := strconv.Atoi(d.Time[:2])
	m, _ := strconv.Atoi(d.Time[3:])
	return e.sys(ctx, func(tx *sql.Tx) error {
		if err := e.deviceExists(ctx, tx, device); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO app.push_digest (device_id, enabled, at_minute, slugs) VALUES ($1, $2, $3, $4)
			ON CONFLICT (device_id) DO UPDATE SET enabled = EXCLUDED.enabled, at_minute = EXCLUDED.at_minute,
			       slugs = EXCLUDED.slugs, updated_at = now()`, device, d.Enabled, h*60+m, pgArray(slugs))
		return err
	})
}

// NowWeather 是早報開頭的天氣
type NowWeather struct {
	Temp *float64
	Wx   string
}

// WeatherSource 給早報縣市目前的氣溫和天氣
type WeatherSource interface {
	NowWeather(ctx context.Context, county string) (NowWeather, error)
}

func greeting(minute int) string {
	switch {
	case minute < 11*60:
		return "早安"
	case minute < 18*60:
		return "午安"
	}
	return "晚安"
}

// DigestTitle 是早報的標題
func DigestTitle(countyName string, minute int) string {
	return countyName + greeting(minute)
}

func formatNum(v float64, decimals int) string {
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if decimals > 0 {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if v >= 10000 && decimals == 0 {
		var b strings.Builder
		for i, r := range s {
			if i > 0 && (len(s)-i)%3 == 0 {
				b.WriteByte(',')
			}
			b.WriteRune(r)
		}
		s = b.String()
	}
	return s
}

func aqiLevel(v float64) string {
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

// countyValue 取縣市的數值。county 是空字串時用 agg 算全台
func countyValue(rows component.Rows, county string, agg string) (float64, bool) {
	data, cc := column(rows, "data"), column(rows, "county_code")
	if data < 0 || cc < 0 {
		return 0, false
	}
	var sum, max float64
	n := 0
	for _, r := range rows.Values {
		v, ok := num(r[data])
		if !ok {
			continue
		}
		if county != "" {
			if strings.TrimSpace(cell(r[cc])) == county {
				return v, true
			}
			continue
		}
		if n == 0 || v > max {
			max = v
		}
		sum += v
		if agg == "count" && v > 0 {
			n++
			continue
		}
		if agg != "count" {
			n++
		}
	}
	if county != "" {
		return 0, false
	}
	switch agg {
	case "sum":
		return sum, true
	case "max":
		return max, n > 0
	case "avg":
		if n == 0 {
			return 0, false
		}
		return sum / float64(n), true
	case "count":
		return float64(n), true
	}
	return 0, false
}

// DigestLine 把一個主題寫成一句話。寫不出來時回傳空字串
func DigestLine(slug string, rows component.Rows, county string, w *NowWeather) string {
	switch slug {
	case "county-forecast":
		if w == nil || county == "" {
			return ""
		}
		switch {
		case w.Temp != nil && w.Wx != "":
			return fmt.Sprintf("現在 %s 度，%s。", formatNum(math.Round(*w.Temp), 0), w.Wx)
		case w.Temp != nil:
			return fmt.Sprintf("現在 %s 度。", formatNum(math.Round(*w.Temp), 0))
		case w.Wx != "":
			return w.Wx + "。"
		}
		return ""
	case "aqi-by-county":
		v, ok := countyValue(rows, county, "avg")
		if !ok {
			return ""
		}
		v = math.Round(v)
		if county == "" {
			return fmt.Sprintf("全台空氣品質平均 %s，%s。", formatNum(v, 0), aqiLevel(v))
		}
		return fmt.Sprintf("空氣品質 %s，%s。", formatNum(v, 0), aqiLevel(v))
	case "reservoir-by-county":
		if county == "" {
			return ""
		}
		v, ok := countyValue(rows, county, "")
		if !ok {
			return ""
		}
		return fmt.Sprintf("水庫蓄水 %s%%。", formatNum(v, 1))
	case "weather-warning-by-county":
		if county == "" {
			n, ok := countyValue(rows, "", "count")
			if !ok {
				return ""
			}
			if n == 0 {
				return "各縣市都沒有天氣特報。"
			}
			return fmt.Sprintf("%s 個縣市有天氣特報。", formatNum(n, 0))
		}
		v, ok := countyValue(rows, county, "")
		if !ok {
			return ""
		}
		if v == 0 {
			return "沒有天氣特報。"
		}
		return fmt.Sprintf("有 %s 項天氣特報。", formatNum(v, 0))
	case "quake-max-intensity-by-county":
		v, ok := countyValue(rows, county, "max")
		if !ok {
			return ""
		}
		if v == 0 {
			return "近 7 天沒有有感地震。"
		}
		return fmt.Sprintf("近 7 天最大震度 %s 級。", formatNum(v, 0))
	case "water-outage-by-county":
		v, ok := countyValue(rows, county, "sum")
		if !ok {
			return ""
		}
		if v == 0 {
			return "目前沒有停水。"
		}
		if county == "" {
			return fmt.Sprintf("全台目前停水 %s 件。", formatNum(v, 0))
		}
		return fmt.Sprintf("目前停水 %s 件。", formatNum(v, 0))
	case "power-load-today":
		data, series := column(rows, "data"), column(rows, "y_axis")
		if data < 0 || series < 0 {
			return ""
		}
		for i := len(rows.Values) - 1; i >= 0; i-- {
			r := rows.Values[i]
			if cell(r[series]) != "用電量" {
				continue
			}
			if v, ok := num(r[data]); ok {
				return fmt.Sprintf("目前用電 %s MW。", formatNum(math.Round(v), 0))
			}
		}
		return ""
	case "rail-alert-list":
		if column(rows, "x_axis") < 0 {
			return ""
		}
		if n := len(rows.Values); n > 0 {
			return fmt.Sprintf("臺鐵和高鐵有 %d 則通阻公告。", n)
		}
		return "臺鐵和高鐵正常行駛。"
	}
	return ""
}

type digestDevice struct {
	id     string
	county string
	slugs  []string
}

// RunDigest 把這個半小時要發的早報排進送出佇列
func (e *Engine) RunDigest(ctx context.Context) (int, error) {
	now := e.now().In(pipeline.Taipei)
	slot := now.Hour()*60 + now.Minute()/30*30
	event := digestKey + ":" + now.Format(time.DateOnly)
	var due []digestDevice
	err := e.sys(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
			SELECT d.id, coalesce(d.county_code, ''), g.slugs
			  FROM app.push_digest g JOIN app.push_device d ON d.id = g.device_id
			 WHERE g.enabled AND g.at_minute = $1 AND cardinality(g.slugs) > 0
			   AND NOT EXISTS (SELECT 1 FROM app.push_delivery x WHERE x.device_id = d.id AND x.event_key = $2)`, slot, event)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d digestDevice
			if err := rows.Scan(&d.id, &d.county, pgArray(&d.slugs)); err != nil {
				return err
			}
			due = append(due, d)
		}
		return rows.Err()
	})
	if err != nil || len(due) == 0 {
		return 0, err
	}

	type loaded struct {
		rows component.Rows
		meta Meta
		ok   bool
	}
	cache := map[string]loaded{}
	load := func(slug string) loaded {
		if l, ok := cache[slug]; ok {
			return l
		}
		rows, meta, err := e.Source.Rows(ctx, slug)
		l := loaded{rows: rows, meta: meta, ok: err == nil}
		cache[slug] = l
		return l
	}
	weather := map[string]*NowWeather{}
	nowWeather := func(county string) *NowWeather {
		if w, ok := weather[county]; ok {
			return w
		}
		var w *NowWeather
		if ws, ok := e.Source.(WeatherSource); ok && county != "" {
			if v, err := ws.NowWeather(ctx, county); err == nil {
				w = &v
			}
		}
		weather[county] = w
		return w
	}
	counties := map[string]string{}
	queued := 0
	for _, d := range due {
		var lines []string
		for _, slug := range d.slugs {
			l := load(slug)
			if !l.ok {
				continue
			}
			for code, name := range l.meta.Counties {
				counties[code] = name
			}
			var w *NowWeather
			if slug == "county-forecast" {
				w = nowWeather(d.county)
			}
			if line := DigestLine(slug, l.rows, d.county, w); line != "" {
				lines = append(lines, line)
			}
		}
		if len(lines) == 0 {
			continue
		}
		title := DigestTitle(counties[d.county], slot)
		err := e.sys(ctx, func(tx *sql.Tx) error {
			res, err := tx.ExecContext(ctx, `
				INSERT INTO app.push_delivery (device_id, template_key, event_key, county_code, title, body)
				VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (device_id, event_key) DO NOTHING`,
				d.id, digestKey, event, d.county, title, strings.Join(lines, ""))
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

// pgArray 讓 text[] 欄位可以掃進 []string
func pgArray(v any) any {
	if p, ok := v.(*[]string); ok {
		return pgtype.NewMap().SQLScanner(p)
	}
	return v
}
