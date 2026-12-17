// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// CountySeats 是各縣市政府所在的鄉鎮
var CountySeats = map[string]string{
	"63000": "信義區", "64000": "苓雅區", "65000": "板橋區", "66000": "西屯區", "67000": "安平區", "68000": "桃園區",
	"10002": "宜蘭市", "10004": "竹北市", "10005": "苗栗市", "10007": "彰化市", "10008": "南投市", "10009": "斗六市",
	"10010": "太保市", "10013": "屏東市", "10014": "臺東市", "10015": "花蓮市", "10016": "馬公市", "10017": "中正區",
	"10018": "北區", "10020": "東區", "09020": "金城鎮", "09007": "南竿鄉",
}

type WeatherNow struct {
	Temp       *float64   `json:"temp"`
	Pressure   *float64   `json:"pressure"`
	ObservedAt *time.Time `json:"observed_at"`
}

type WeatherPeriod struct {
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
	Wx     *string   `json:"wx"`
	WxCode *string   `json:"wx_code"`
	Pop    *int      `json:"pop"`
	MinT   *int      `json:"min_t"`
	MaxT   *int      `json:"max_t"`
	CI     *string   `json:"ci"`
}

type WeatherHour struct {
	Time         time.Time `json:"time"`
	Wx           *string   `json:"wx"`
	WxCode       *string   `json:"wx_code"`
	Temp         *int      `json:"temp"`
	ApparentTemp *int      `json:"apparent_temp"`
	Pop          *int      `json:"pop"`
	Humidity     *int      `json:"humidity"`
	WindSpeed    *int      `json:"wind_speed"`
	WindDir      *string   `json:"wind_dir"`
	end          time.Time
}

type WeatherDay struct {
	Date   string  `json:"date"`
	Wx     *string `json:"wx"`
	WxCode *string `json:"wx_code"`
	MinT   *int    `json:"min_t"`
	MaxT   *int    `json:"max_t"`
	Pop    *int    `json:"pop"`
	UVI    *int    `json:"uvi"`
}

type Weather struct {
	County     string          `json:"county"`
	CountyName string          `json:"county_name"`
	Town       string          `json:"town"`
	TownName   string          `json:"town_name"`
	Now        WeatherNow      `json:"now"`
	Periods    []WeatherPeriod `json:"periods"`
	Hourly     []WeatherHour   `json:"hourly"`
	Daily      []WeatherDay    `json:"daily"`
	UpdatedAt  *time.Time      `json:"-"`
}

// WeekPeriod 是鄉鎮一週預報的一個 12 小時時段
type WeekPeriod struct {
	Start, End time.Time
	Wx, WxCode *string
	Pop        *int
	MinT, MaxT *int
	UVI        *int
}

type weatherRaw struct {
	county, countyName, town, townName string
	now                                WeatherNow
	periods                            []WeatherPeriod
	hours                              []WeatherHour
	week                               []WeekPeriod
	updatedAt                          *time.Time
}

var weatherDatasets = []string{"weather_obs", "county_forecast", "town_forecast", "town_forecast_week"}

func (s *Service) Weather(ctx context.Context, county, town string) (*Weather, error) {
	cat, _, err := s.Catalog(ctx)
	if err != nil {
		return nil, err
	}
	if !cat.IsCounty(county) {
		return nil, badRequest("invalid_county", "縣市代碼不存在："+county)
	}
	towns, err := s.Towns(ctx)
	if err != nil {
		return nil, err
	}
	var picked *Town
	for i := range towns {
		t := &towns[i]
		if t.CountyCode != county {
			continue
		}
		if (town != "" && t.Geocode == town) || (town == "" && t.Name == CountySeats[county]) {
			picked = t
			break
		}
	}
	if picked == nil {
		if town != "" {
			return nil, badRequest("invalid_town", "鄉鎮代碼不存在或不在這個縣市："+town)
		}
		return nil, fmt.Errorf("no county seat for %s", county)
	}

	raw, _, err := s.weather.Get(ctx, county+"|"+picked.Geocode, weatherDatasets, 5*time.Minute,
		func(ctx context.Context) (*weatherRaw, error) {
			r := &weatherRaw{county: county, countyName: picked.County, town: picked.Geocode, townName: picked.Name}
			return r, s.loadWeather(ctx, r)
		})
	if err != nil {
		return nil, err
	}
	return BuildWeather(raw.county, raw.countyName, raw.town, raw.townName, raw.now, raw.periods, raw.hours, raw.week,
		raw.updatedAt, s.Now()), nil
}

func (s *Service) loadWeather(ctx context.Context, r *weatherRaw) error {
	latest := func(t sql.NullTime) {
		if t.Valid && (r.updatedAt == nil || t.Time.After(*r.updatedAt)) {
			v := t.Time
			r.updatedAt = &v
		}
	}
	var obsAt sql.NullTime
	if err := s.App.QueryRowContext(ctx, `
		SELECT round(avg(o.temp_c), 1)::float8, round(avg(o.pressure_hpa), 1)::float8, max(o.observed_at)
		FROM data.weather_obs_current o
		JOIN ref.weather_station s USING (station_id)
		WHERE s.county_code = $1 AND (o.temp_c IS NOT NULL OR o.pressure_hpa IS NOT NULL)
		  AND coalesce(s.altitude_m, 0) < 500 AND o.observed_at >= now() - interval '90 minutes'`, r.county).Scan(&r.now.Temp, &r.now.Pressure, &obsAt); err != nil {
		return err
	}
	if obsAt.Valid {
		r.now.ObservedAt = &obsAt.Time
	}

	rows, err := s.App.QueryContext(ctx, `
		SELECT starts_at, ends_at, weather, weather_code, rain_chance_pct, min_temp_c, max_temp_c, comfort, ingested_at
		FROM data.county_forecast
		WHERE county_code = $1 AND ends_at > now() - interval '12 hours'
		ORDER BY starts_at`, r.county)
	if err != nil {
		return err
	}
	for rows.Next() {
		var p WeatherPeriod
		var code sql.NullInt64
		var at sql.NullTime
		if err := rows.Scan(&p.Start, &p.End, &p.Wx, &code, &p.Pop, &p.MinT, &p.MaxT, &p.CI, &at); err != nil {
			rows.Close()
			return err
		}
		p.WxCode = wxCode(code)
		latest(at)
		r.periods = append(r.periods, p)
	}
	if err := closeRows(rows); err != nil {
		return err
	}

	rows, err = s.App.QueryContext(ctx, `
		SELECT starts_at, ends_at, weather, weather_code, temp_c, apparent_c, rain_chance_pct, humidity_pct,
		       wind_ms, wind_dir, ingested_at
		FROM data.town_forecast
		WHERE geocode = $1 AND ends_at > now() - interval '3 hours'
		ORDER BY starts_at`, r.town)
	if err != nil {
		return err
	}
	for rows.Next() {
		var h WeatherHour
		var code sql.NullInt64
		var at sql.NullTime
		if err := rows.Scan(&h.Time, &h.end, &h.Wx, &code, &h.Temp, &h.ApparentTemp, &h.Pop, &h.Humidity,
			&h.WindSpeed, &h.WindDir, &at); err != nil {
			rows.Close()
			return err
		}
		h.WxCode = wxCode(code)
		latest(at)
		r.hours = append(r.hours, h)
	}
	if err := closeRows(rows); err != nil {
		return err
	}

	rows, err = s.App.QueryContext(ctx, `
		SELECT starts_at, ends_at, weather, weather_code, rain_chance_pct, min_temp_c, max_temp_c, uvi, ingested_at
		FROM data.town_forecast_week
		WHERE geocode = $1 AND ends_at > now() - interval '2 days'
		ORDER BY starts_at`, r.town)
	if err != nil {
		return err
	}
	for rows.Next() {
		var w WeekPeriod
		var code sql.NullInt64
		var at sql.NullTime
		if err := rows.Scan(&w.Start, &w.End, &w.Wx, &code, &w.Pop, &w.MinT, &w.MaxT, &w.UVI, &at); err != nil {
			rows.Close()
			return err
		}
		w.WxCode = wxCode(code)
		latest(at)
		r.week = append(r.week, w)
	}
	return closeRows(rows)
}

func closeRows(rows *sql.Rows) error {
	err := rows.Err()
	if cerr := rows.Close(); err == nil {
		err = cerr
	}
	return err
}

func wxCode(c sql.NullInt64) *string {
	if !c.Valid {
		return nil
	}
	s := fmt.Sprintf("%02d", c.Int64)
	return &s
}

// BuildWeather 從資料表的時段整理出接下來的預報
func BuildWeather(county, countyName, town, townName string, now WeatherNow, periods []WeatherPeriod,
	hours []WeatherHour, week []WeekPeriod, updatedAt *time.Time, at time.Time) *Weather {
	inTaipei := func(t *time.Time) *time.Time {
		if t == nil {
			return nil
		}
		v := t.In(pipeline.Taipei)
		return &v
	}
	now.ObservedAt = inTaipei(now.ObservedAt)
	updatedAt = inTaipei(updatedAt)
	w := &Weather{County: county, CountyName: countyName, Town: town, TownName: townName, Now: now,
		Periods: nextPeriods(periods, at, 3), Hourly: []WeatherHour{}, Daily: dailyForecast(week, at, 7),
		UpdatedAt: updatedAt}
	for _, h := range hours {
		if h.end.After(at) && len(w.Hourly) < 16 {
			h.Time = h.Time.In(pipeline.Taipei)
			w.Hourly = append(w.Hourly, h)
		}
	}
	return w
}

// nextPeriods 從現在的時段開始，接著取下一個時段，舊的預報留下的重疊時段會被跳過
func nextPeriods(all []WeatherPeriod, at time.Time, n int) []WeatherPeriod {
	out := []WeatherPeriod{}
	var cur *WeatherPeriod
	for i := range all {
		p := &all[i]
		if !p.End.After(at) {
			continue
		}
		if !p.Start.After(at) {
			if cur == nil || p.Start.After(cur.Start) || (p.Start.Equal(cur.Start) && p.End.Before(cur.End)) {
				cur = p
			}
		}
	}
	if cur == nil {
		for i := range all {
			if all[i].Start.After(at) && (cur == nil || all[i].Start.Before(cur.Start)) {
				cur = &all[i]
			}
		}
	}
	for cur != nil && len(out) < n {
		p := *cur
		p.Start, p.End = p.Start.In(pipeline.Taipei), p.End.In(pipeline.Taipei)
		out = append(out, p)
		var next *WeatherPeriod
		for i := range all {
			if all[i].Start.Equal(cur.End) && (next == nil || all[i].End.After(next.End)) {
				next = &all[i]
			}
		}
		cur = next
	}
	return out
}

func dailyForecast(week []WeekPeriod, at time.Time, n int) []WeatherDay {
	today := at.In(pipeline.Taipei).Format(time.DateOnly)
	byDate := map[string][]WeekPeriod{}
	var dates []string
	for _, w := range week {
		d := w.Start.In(pipeline.Taipei).Format(time.DateOnly)
		if d < today {
			continue
		}
		if _, ok := byDate[d]; !ok {
			dates = append(dates, d)
		}
		byDate[d] = append(byDate[d], w)
	}
	sort.Strings(dates)
	out := []WeatherDay{}
	for _, d := range dates {
		if len(out) == n {
			break
		}
		day := WeatherDay{Date: d}
		var main *WeekPeriod
		var uvi *int
		for i, w := range byDate[d] {
			h := w.Start.In(pipeline.Taipei).Hour()
			if h >= 6 && h < 18 {
				if main == nil || w.Start.Before(main.Start) || w.End.After(main.End) {
					main = &byDate[d][i]
				}
				if w.UVI != nil && uvi == nil {
					uvi = w.UVI
				}
			}
			if w.MinT != nil && (day.MinT == nil || *w.MinT < *day.MinT) {
				day.MinT = w.MinT
			}
			if w.MaxT != nil && (day.MaxT == nil || *w.MaxT > *day.MaxT) {
				day.MaxT = w.MaxT
			}
		}
		if main == nil {
			list := byDate[d]
			main = &list[len(list)-1]
		} else {
			day.Pop = main.Pop
			day.UVI = main.UVI
			if day.UVI == nil {
				day.UVI = uvi
			}
		}
		day.Wx, day.WxCode = main.Wx, main.WxCode
		out = append(out, day)
	}
	return out
}
