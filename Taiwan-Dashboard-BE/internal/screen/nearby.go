// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"net/http"
	"time"
)

type Town struct {
	Geocode    string  `json:"geocode"`
	CountyCode string  `json:"county_code"`
	County     string  `json:"county"`
	Name       string  `json:"name"`
	Lon        float64 `json:"-"`
	Lat        float64 `json:"-"`
}

type NearbyForecast struct {
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
	Weather    *string   `json:"weather"`
	TempC      *float64  `json:"temp_c"`
	RainChance *float64  `json:"rain_chance_pct"`
}

type NearbyWeather struct {
	Station    string    `json:"station"`
	DistanceM  int       `json:"distance_m"`
	ObservedAt time.Time `json:"observed_at"`
	TempC      *float64  `json:"temp_c"`
	Humidity   *float64  `json:"humidity_pct"`
}

type NearbyRain struct {
	Station    string    `json:"station"`
	DistanceM  int       `json:"distance_m"`
	ObservedAt time.Time `json:"observed_at"`
	Past1hr    *float64  `json:"past1hr_mm"`
	Today      *float64  `json:"today_mm"`
}

type NearbyAQI struct {
	Site       string    `json:"site"`
	DistanceM  int       `json:"distance_m"`
	ObservedAt time.Time `json:"observed_at"`
	AQI        *float64  `json:"aqi"`
	Status     *string   `json:"status"`
	PM25       *float64  `json:"pm25_ug_m3"`
}

type NearbyFlood struct {
	Sensors int                 `json:"sensors"`
	Flooded []NearbyFloodSensor `json:"flooded"`
}

type NearbyFloodSensor struct {
	Name       string    `json:"name"`
	DistanceM  int       `json:"distance_m"`
	DepthCm    float64   `json:"depth_cm"`
	ObservedAt time.Time `json:"observed_at"`
}

type NearbyPlace struct {
	Name      string  `json:"name"`
	Detail    *string `json:"detail"`
	Address   *string `json:"address"`
	DistanceM int     `json:"distance_m"`
	Open      bool    `json:"open,omitempty"`
	Lon       float64 `json:"lon"`
	Lat       float64 `json:"lat"`
}

type NearbyOutage struct {
	Kind     string     `json:"kind"`
	Area     string     `json:"area"`
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
	Restore  *string    `json:"expected_restore"`
}

type Nearby struct {
	Town     Town             `json:"town"`
	Forecast []NearbyForecast `json:"forecast"`
	Weather  *NearbyWeather   `json:"weather"`
	Rain     *NearbyRain      `json:"rain"`
	AQI      *NearbyAQI       `json:"aqi"`
	Flood    NearbyFlood      `json:"flood"`
	Shelters []NearbyPlace    `json:"shelters"`
	LTC      []NearbyPlace    `json:"ltc"`
	AED      []NearbyPlace    `json:"aed"`
	Outages  []NearbyOutage   `json:"outages"`
	Health   []NearbyHealth   `json:"health"`
	UV       *NearbyUV        `json:"uv"`
	Warnings []string         `json:"warnings"`
	Events   []NearbyEvent    `json:"events"`
}

type NearbyEvent struct {
	Title     string    `json:"title"`
	Category  string    `json:"category"`
	Venue     *string   `json:"venue"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	Free      bool      `json:"free"`
	URL       *string   `json:"url"`
	DistanceM int       `json:"distance_m"`
	Lon       float64   `json:"lon"`
	Lat       float64   `json:"lat"`
}

type NearbyHealth struct {
	Kind  string   `json:"kind"`
	Level string   `json:"level"`
	Index *float64 `json:"index"`
}

type NearbyUV struct {
	Site       string    `json:"site"`
	DistanceM  int       `json:"distance_m"`
	ObservedAt time.Time `json:"observed_at"`
	UVI        *float64  `json:"uvi"`
}

var nearbyDatasets = []string{"culture_event", "health_weather", "uv_obs", "weather_warning", "town_forecast", "weather_obs", "rain_obs", "aqi_obs", "flood_sensor", "shelter",
	"ltc_facility", "aed", "power_outage", "water_outage", "water_outage_taipei"}

var errTownNotFound = &Error{Status: http.StatusNotFound, Code: "not_found", Message: "找不到這個鄉鎮市區"}

func (s *Service) Towns(ctx context.Context) ([]Town, error) {
	list, _, err := s.towns.Get(ctx, "towns", nil, 24*time.Hour, func(ctx context.Context) ([]Town, error) {
		rows, err := s.App.QueryContext(ctx, `
			SELECT t.geocode, t.county_code, c.name, t.name, ST_X(t.geom), ST_Y(t.geom)
			  FROM ref.forecast_town t JOIN ref.county c ON c.code = t.county_code
			 WHERE t.geom IS NOT NULL
			 ORDER BY t.geocode`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []Town{}
		for rows.Next() {
			var t Town
			if err := rows.Scan(&t.Geocode, &t.CountyCode, &t.County, &t.Name, &t.Lon, &t.Lat); err != nil {
				return nil, err
			}
			out = append(out, t)
		}
		return out, rows.Err()
	})
	return list, err
}

func (s *Service) NearbyTown(ctx context.Context, geocode string) (*Nearby, error) {
	towns, err := s.Towns(ctx)
	if err != nil {
		return nil, err
	}
	for _, t := range towns {
		if t.Geocode == geocode {
			n, _, err := s.nearby.Get(ctx, geocode, nearbyDatasets, 5*time.Minute, func(ctx context.Context) (*Nearby, error) {
				return s.loadNearby(ctx, t, t.Lon, t.Lat)
			})
			return n, err
		}
	}
	return nil, errTownNotFound
}

func (s *Service) NearbyPoint(ctx context.Context, lon, lat float64) (*Nearby, error) {
	if lat < 21.5 || lat > 26.5 || lon < 118 || lon > 122.5 {
		return nil, &Error{Status: http.StatusBadRequest, Code: "out_of_range", Message: "這個位置不在臺灣"}
	}
	lon, lat = math.Round(lon*1000)/1000, math.Round(lat*1000)/1000
	towns, err := s.Towns(ctx)
	if err != nil {
		return nil, err
	}
	var best *Town
	bestD := math.Inf(1)
	for i := range towns {
		dx := (towns[i].Lon - lon) * math.Cos(lat*math.Pi/180)
		dy := towns[i].Lat - lat
		if d := dx*dx + dy*dy; d < bestD {
			best, bestD = &towns[i], d
		}
	}
	if best == nil {
		return nil, errTownNotFound
	}
	return s.loadNearby(ctx, *best, lon, lat)
}

const pointSQL = `ST_SetSRID(ST_MakePoint($1::float8, $2::float8), 4326)`

func (s *Service) loadNearby(ctx context.Context, t Town, lon, lat float64) (*Nearby, error) {
	n := &Nearby{Town: t, Forecast: []NearbyForecast{}, Flood: NearbyFlood{Flooded: []NearbyFloodSensor{}},
		Shelters: []NearbyPlace{}, LTC: []NearbyPlace{}, AED: []NearbyPlace{}, Outages: []NearbyOutage{},
		Health: []NearbyHealth{}, Warnings: []string{}, Events: []NearbyEvent{}}

	rows, err := s.App.QueryContext(ctx, `
		SELECT starts_at, ends_at, weather, temp_c::float8, rain_chance_pct::float8
		  FROM data.town_forecast WHERE geocode = $1 AND ends_at > now()
		 ORDER BY starts_at LIMIT 6`, t.Geocode)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var f NearbyForecast
		if err := rows.Scan(&f.StartsAt, &f.EndsAt, &f.Weather, &f.TempC, &f.RainChance); err != nil {
			rows.Close()
			return nil, err
		}
		n.Forecast = append(n.Forecast, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var w NearbyWeather
	err = s.App.QueryRowContext(ctx, `
		SELECT s.name, ST_Distance(s.geom::geography, `+pointSQL+`::geography)::int, o.observed_at,
		       o.temp_c::float8, o.humidity_pct::float8
		  FROM ref.weather_station s JOIN data.weather_obs_current o USING (station_id)
		 WHERE o.observed_at > now() - interval '3 hours' AND o.temp_c IS NOT NULL
		   AND ST_DWithin(s.geom::geography, `+pointSQL+`::geography, 20000)
		 ORDER BY s.geom <-> `+pointSQL+` LIMIT 1`, lon, lat).
		Scan(&w.Station, &w.DistanceM, &w.ObservedAt, &w.TempC, &w.Humidity)
	if err == nil {
		n.Weather = &w
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	var r NearbyRain
	err = s.App.QueryRowContext(ctx, `
		SELECT s.name, ST_Distance(s.geom::geography, `+pointSQL+`::geography)::int, o.observed_at,
		       o.past1hr_mm::float8, o.today_mm::float8
		  FROM ref.rain_station s JOIN data.rain_obs_current o USING (station_id)
		 WHERE o.observed_at > now() - interval '3 hours'
		   AND ST_DWithin(s.geom::geography, `+pointSQL+`::geography, 10000)
		 ORDER BY s.geom <-> `+pointSQL+` LIMIT 1`, lon, lat).
		Scan(&r.Station, &r.DistanceM, &r.ObservedAt, &r.Past1hr, &r.Today)
	if err == nil {
		n.Rain = &r
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	var a NearbyAQI
	err = s.App.QueryRowContext(ctx, `
		SELECT s.name, ST_Distance(s.geom::geography, `+pointSQL+`::geography)::int, o.observed_at,
		       o.aqi::float8, o.status, o.pm25_ug_m3::float8
		  FROM ref.aqi_site s JOIN data.aqi_obs_current o USING (site_id)
		 WHERE o.observed_at > now() - interval '3 hours'
		   AND ST_DWithin(s.geom::geography, `+pointSQL+`::geography, 20000)
		 ORDER BY s.geom <-> `+pointSQL+` LIMIT 1`, lon, lat).
		Scan(&a.Site, &a.DistanceM, &a.ObservedAt, &a.AQI, &a.Status, &a.PM25)
	if err == nil {
		n.AQI = &a
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	rows, err = s.App.QueryContext(ctx, `
		SELECT s.name, ST_Distance(s.geom::geography, `+pointSQL+`::geography)::int, c.depth_cm::float8, c.observed_at
		  FROM ref.flood_sensor s LEFT JOIN data.flood_current c USING (station_code)
		 WHERE s.last_seen_at > now() - interval '7 days'
		   AND ST_DWithin(s.geom::geography, `+pointSQL+`::geography, 2000)
		 ORDER BY 2`, lon, lat)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var name string
		var dist int
		var depth sql.NullFloat64
		var at sql.NullTime
		if err := rows.Scan(&name, &dist, &depth, &at); err != nil {
			rows.Close()
			return nil, err
		}
		n.Flood.Sensors++
		if depth.Valid && depth.Float64 > 0 && at.Valid && at.Time.After(time.Now().Add(-2*time.Hour)) {
			n.Flood.Flooded = append(n.Flood.Flooded, NearbyFloodSensor{Name: name, DistanceM: dist,
				DepthCm: depth.Float64, ObservedAt: at.Time})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	places := []struct {
		dst *[]NearbyPlace
		sql string
	}{
		{&n.Shelters, `
			SELECT name, NULLIF(concat_ws('、', CASE WHEN indoor THEN '室內' END, CASE WHEN outdoor THEN '室外' END,
			                             CASE WHEN for_weaker THEN '適合弱勢族群' END), ''),
			       address, ST_Distance(geom::geography, ` + pointSQL + `::geography)::int, is_open, ST_X(geom), ST_Y(geom)
			  FROM ref.shelter
			 WHERE geom IS NOT NULL AND last_seen_at > now() - interval '40 days'
			 ORDER BY is_open AND ST_DWithin(geom::geography, ` + pointSQL + `::geography, 10000) DESC,
			          geom <-> ` + pointSQL + ` LIMIT 5`},
		{&n.LTC, `
			SELECT name, CASE abc WHEN 'A' THEN 'A 社區整合型服務中心' WHEN 'B' THEN 'B 複合型服務中心'
			                      WHEN 'C' THEN 'C 巷弄長照站' END,
			       address, ST_Distance(geom::geography, ` + pointSQL + `::geography)::int, false, ST_X(geom), ST_Y(geom)
			  FROM ref.ltc_facility
			 WHERE geom IS NOT NULL AND last_seen_at > now() - interval '40 days'
			 ORDER BY geom <-> ` + pointSQL + ` LIMIT 5`},
		{&n.AED, `
			SELECT place, NULLIF(spot, ''), address,
			       ST_Distance(ST_SetSRID(ST_MakePoint(lng::float8, lat::float8), 4326)::geography, ` + pointSQL + `::geography)::int, false, lng::float8, lat::float8
			  FROM data.aed
			 WHERE lat BETWEEN $2::float8 - 0.05 AND $2::float8 + 0.05 AND lng BETWEEN $1::float8 - 0.05 AND $1::float8 + 0.05
			 ORDER BY ST_SetSRID(ST_MakePoint(lng::float8, lat::float8), 4326) <-> ` + pointSQL + ` LIMIT 5`},
	}
	for _, p := range places {
		rows, err := s.App.QueryContext(ctx, p.sql, lon, lat)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var pl NearbyPlace
			if err := rows.Scan(&pl.Name, &pl.Detail, &pl.Address, &pl.DistanceM, &pl.Open, &pl.Lon, &pl.Lat); err != nil {
				rows.Close()
				return nil, err
			}
			*p.dst = append(*p.dst, pl)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	rows, err = s.App.QueryContext(ctx, `
		SELECT DISTINCT ON (kind) kind, warning, index_value::float8
		  FROM data.town_health
		 WHERE geocode = $1 AND ends_at > now() AND starts_at < now() + interval '12 hours'
		   AND warning IS NOT NULL AND warning <> ''
		 ORDER BY kind, starts_at`, t.Geocode)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var h NearbyHealth
		if err := rows.Scan(&h.Kind, &h.Level, &h.Index); err != nil {
			rows.Close()
			return nil, err
		}
		n.Health = append(n.Health, h)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var u NearbyUV
	err = s.App.QueryRowContext(ctx, `
		SELECT s.name, ST_Distance(s.geom::geography, `+pointSQL+`::geography)::int, o.observed_at, o.uvi::float8
		  FROM ref.uv_site s JOIN data.uv_obs_current o USING (site_id)
		 WHERE o.observed_at > now() - interval '3 hours' AND o.uvi IS NOT NULL
		   AND ST_DWithin(s.geom::geography, `+pointSQL+`::geography, 30000)
		 ORDER BY s.geom <-> `+pointSQL+` LIMIT 1`, lon, lat).
		Scan(&u.Site, &u.DistanceM, &u.ObservedAt, &u.UVI)
	if err == nil {
		n.UV = &u
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	rows, err = s.App.QueryContext(ctx, `
		SELECT DISTINCT phenomena || significance
		  FROM data.weather_warning
		 WHERE county_code = $1 AND (ends_at IS NULL OR ends_at > now()) AND last_seen_at > now() - interval '2 hours'`,
		t.CountyCode)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var w string
		if err := rows.Scan(&w); err != nil {
			rows.Close()
			return nil, err
		}
		n.Warnings = append(n.Warnings, w)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = s.App.QueryContext(ctx, `
		SELECT title, category, venue, starts_at, ends_at, is_free, url, distance_m, lon, lat
		  FROM (SELECT DISTINCT ON (e.uid) e.title, e.category, e.venue, e.starts_at, e.ends_at, e.is_free, e.url,
		               ST_Distance(e.geom::geography, `+pointSQL+`::geography)::int AS distance_m, e.lon, e.lat
		          FROM data.culture_event e
		         WHERE e.geom IS NOT NULL
		           AND ST_DWithin(e.geom::geography, `+pointSQL+`::geography, 10000)
		           AND e.ends_at >= now() AND e.starts_at < now() + interval '7 days'
		         ORDER BY e.uid, e.starts_at) x
		 ORDER BY ends_at - starts_at > interval '1 day', distance_m, starts_at
		 LIMIT 5`, lon, lat)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var e NearbyEvent
		if err := rows.Scan(&e.Title, &e.Category, &e.Venue, &e.StartsAt, &e.EndsAt, &e.Free, &e.URL, &e.DistanceM,
			&e.Lon, &e.Lat); err != nil {
			rows.Close()
			return nil, err
		}
		n.Events = append(n.Events, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = s.App.QueryContext(ctx, `
		SELECT 'power', coalesce(NULLIF(area, ''), district), NULL::timestamptz, NULL::timestamptz,
		       NULLIF(expected_restore, '')
		  FROM data.power_outage_current
		 WHERE county_code = $1 AND (district = $2 OR area LIKE '%' || $2 || '%')
		UNION ALL
		SELECT 'water', area, starts_at, ends_at, NULL::text
		  FROM data.water_outage
		 WHERE county_code = $1 AND (district = $2 OR area LIKE '%' || $2 || '%')
		   AND last_seen_at > now() - interval '1 day'
		   AND (ends_at IS NULL OR ends_at > now()) AND (starts_at IS NULL OR starts_at < now() + interval '7 days')
		 ORDER BY 1, 3 NULLS FIRST
		 LIMIT 10`, t.CountyCode, t.Name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var o NearbyOutage
		if err := rows.Scan(&o.Kind, &o.Area, &o.StartsAt, &o.EndsAt, &o.Restore); err != nil {
			return nil, err
		}
		n.Outages = append(n.Outages, o)
	}
	return n, rows.Err()
}
