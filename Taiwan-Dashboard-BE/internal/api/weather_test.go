// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"testing"
	"time"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/screen"
	"dashboard.tw/backend/internal/testdb"
)

func TestWeatherAPI(t *testing.T) {
	db := testdb.New(t)
	for _, q := range []string{
		`INSERT INTO ref.forecast_town (geocode, county_code, name, geom) VALUES
			('66000010', '66000', '中區', ST_SetSRID(ST_MakePoint(120.68, 24.14), 4326)),
			('66000060', '66000', '西屯區', ST_SetSRID(ST_MakePoint(120.64, 24.18), 4326)),
			('63000050', '63000', '中正區', ST_SetSRID(ST_MakePoint(121.518, 25.032), 4326))`,
		`INSERT INTO ref.weather_station (station_id, name, kind, county_code, altitude_m, geom) VALUES
			('S1', '臺中', 'auto', '66000', 80, ST_SetSRID(ST_MakePoint(120.68, 24.15), 4326)),
			('S2', '山上', 'auto', '66000', 2000, ST_SetSRID(ST_MakePoint(121.2, 24.3), 4326))`,
		`INSERT INTO ref.weather_station (station_id, name, kind, county_code, altitude_m, geom) VALUES
			('S3', '港邊', 'auto', '66000', 10, ST_SetSRID(ST_MakePoint(120.55, 24.25), 4326))`,
		`INSERT INTO data.weather_obs_current (station_id, observed_at, temp_c, pressure_hpa) VALUES
			('S1', now() - interval '10 minutes', 19.3, 1012.4), ('S2', now() - interval '10 minutes', 5, 800),
			('S3', now() - interval '10 minutes', NULL, 1013.0)`,
		// 每 12 小時一段，另外有舊預報留下的 00–06 和 12–18 時段
		`WITH d AS (SELECT (date_trunc('day', now() AT TIME ZONE 'Asia/Taipei') AT TIME ZONE 'Asia/Taipei') AS t0)
		 INSERT INTO data.county_forecast (county_code, starts_at, ends_at, weather, weather_code, rain_chance_pct, min_temp_c, max_temp_c, comfort)
		 SELECT '66000', s, s + interval '12 hours', '多雲時晴', 3, 30, 20, 22, '舒適'
		   FROM d, generate_series(d.t0 - interval '18 hours', d.t0 + interval '3 days', interval '12 hours') s
		 UNION ALL
		 SELECT '66000', s, s + interval '6 hours', '陰天', 7, 10, 18, 19, '舒適'
		   FROM d, generate_series(d.t0 - interval '12 hours', d.t0 + interval '3 days', interval '12 hours') s`,
		`WITH d AS (SELECT (date_trunc('day', now() AT TIME ZONE 'Asia/Taipei') AT TIME ZONE 'Asia/Taipei') AS t0)
		 INSERT INTO data.town_forecast (geocode, starts_at, ends_at, weather, weather_code, rain_chance_pct, temp_c, apparent_c, wind_ms, wind_dir)
		 SELECT '66000060', s, s + interval '3 hours', '多雲', 4, 20, 20, 19, 2, '偏北風'
		   FROM d, generate_series(d.t0 - interval '6 hours', d.t0 + interval '3 days', interval '3 hours') s`,
		`WITH d AS (SELECT (date_trunc('day', now() AT TIME ZONE 'Asia/Taipei') AT TIME ZONE 'Asia/Taipei') AS t0)
		 INSERT INTO data.town_forecast_hourly (geocode, at, temp_c, apparent_c, humidity_pct)
		 SELECT '66000060', s, 10 + extract(hour FROM s AT TIME ZONE 'Asia/Taipei')::int, 9, NULL
		   FROM d, generate_series(d.t0 - interval '6 hours', d.t0 + interval '3 days', interval '1 hour') s`,
		`WITH d AS (SELECT (date_trunc('day', now() AT TIME ZONE 'Asia/Taipei') AT TIME ZONE 'Asia/Taipei') AS t0)
		 INSERT INTO data.town_forecast_week (geocode, starts_at, ends_at, weather, weather_code, rain_chance_pct, min_temp_c, max_temp_c, uvi)
		 SELECT '66000060', s, s + interval '12 hours',
		        CASE WHEN extract(hour FROM s AT TIME ZONE 'Asia/Taipei') = 6 THEN '晴時多雲' ELSE '多雲' END,
		        CASE WHEN extract(hour FROM s AT TIME ZONE 'Asia/Taipei') = 6 THEN 2 ELSE 4 END,
		        CASE WHEN extract(hour FROM s AT TIME ZONE 'Asia/Taipei') = 6 THEN 10 ELSE 40 END, 19, 26,
		        CASE WHEN extract(hour FROM s AT TIME ZONE 'Asia/Taipei') = 6 AND s < d.t0 + interval '5 days' THEN 5 END
		   FROM d, generate_series(d.t0 - interval '18 hours', d.t0 + interval '8 days', interval '12 hours') s`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	svc := screen.New(db, &component.Executor{DB: testdb.Reader(t, db)})
	r := NewRouter(Deps{DB: fakePinger{}, Screen: svc, RatePerMinute: 6000, RateBurst: 1000})

	type body struct {
		Data struct {
			Town, TownName string
			Now            map[string]any
			Periods        []map[string]any
			Hourly         []map[string]any
			Daily          []map[string]any
		}
		Meta map[string]any
	}
	get := func(path string) body {
		t.Helper()
		w := do(r, path)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		if cc := w.Header().Get("Cache-Control"); cc != "public, max-age=120, stale-while-revalidate=600" {
			t.Errorf("Cache-Control = %q", cc)
		}
		var b body
		raw := map[string]json.RawMessage{}
		_ = json.Unmarshal(w.Body.Bytes(), &raw)
		var d map[string]json.RawMessage
		_ = json.Unmarshal(raw["data"], &d)
		_ = json.Unmarshal(d["town"], &b.Data.Town)
		_ = json.Unmarshal(d["town_name"], &b.Data.TownName)
		_ = json.Unmarshal(d["now"], &b.Data.Now)
		_ = json.Unmarshal(d["periods"], &b.Data.Periods)
		_ = json.Unmarshal(d["hourly"], &b.Data.Hourly)
		_ = json.Unmarshal(d["daily"], &b.Data.Daily)
		_ = json.Unmarshal(raw["meta"], &b.Meta)
		return b
	}

	b := get("/api/v1/weather/66000")
	if b.Data.Town != "66000060" || b.Data.TownName != "西屯區" {
		t.Errorf("default town = %s %s, want the county seat", b.Data.Town, b.Data.TownName)
	}
	if b.Data.Now["temp"] != 19.3 || b.Data.Now["pressure"] != 1012.7 || b.Data.Now["observed_at"] == nil || b.Meta["updated_at"] == nil {
		t.Errorf("now = %v, meta = %v", b.Data.Now, b.Meta)
	}

	now := time.Now()
	parse := func(v any) time.Time {
		tm, err := time.Parse(time.RFC3339, v.(string))
		if err != nil {
			t.Fatal(err)
		}
		return tm
	}
	codeRe := regexp.MustCompile(`^[0-9]{2}$`)
	if len(b.Data.Periods) != 3 {
		t.Fatalf("periods = %v", b.Data.Periods)
	}
	for i, p := range b.Data.Periods {
		start, end := parse(p["start"]), parse(p["end"])
		if !end.After(now) || end.Sub(start) > 12*time.Hour {
			t.Errorf("period %d: %v", i, p)
		}
		if i > 0 && !start.Equal(parse(b.Data.Periods[i-1]["end"])) {
			t.Errorf("period %d does not follow the one before: %v", i, b.Data.Periods)
		}
		if code, _ := p["wx_code"].(string); !codeRe.MatchString(code) {
			t.Errorf("period %d wx_code = %v", i, p["wx_code"])
		}
	}
	if !parse(b.Data.Periods[0]["start"]).After(now.Add(-12*time.Hour)) || parse(b.Data.Periods[0]["start"]).After(now) {
		t.Errorf("first period should contain now: %v", b.Data.Periods[0])
	}
	if len(b.Data.Hourly) != 48 {
		t.Fatalf("hourly has %d hours", len(b.Data.Hourly))
	}
	for i, h := range b.Data.Hourly {
		tm := parse(h["time"])
		if i == 0 && (tm.After(now) || tm.Add(time.Hour).Before(now)) {
			t.Errorf("first hour %v should contain now", tm)
		}
		if i > 0 && tm.Sub(parse(b.Data.Hourly[i-1]["time"])) != time.Hour {
			t.Errorf("hour %d is not 1 hour after the one before", i)
		}
		if h["temp"] != float64(10+tm.In(pipeline.Taipei).Hour()) || h["wind_dir"] != "偏北風" || h["pop"] != 20.0 {
			t.Errorf("hour %d = %v", i, h)
		}
		if h["wx_code"] != "04" {
			t.Errorf("hour %d wx_code = %v, want \"04\"", i, h["wx_code"])
		}
		if v, ok := h["humidity"]; !ok || v != nil {
			t.Errorf("missing humidity must be null, got %v (present %v)", v, ok)
		}
	}

	today := now.In(pipeline.Taipei).Format(time.DateOnly)
	if len(b.Data.Daily) != 7 || b.Data.Daily[0]["date"] != today {
		t.Fatalf("daily = %v", b.Data.Daily)
	}
	for i, d := range b.Data.Daily {
		if d["wx_code"] != "02" || d["pop"] != 10.0 || d["min_t"] != 19.0 || d["max_t"] != 26.0 {
			t.Errorf("day %d = %v", i, d)
		}
		if i > 0 && d["date"] == b.Data.Daily[i-1]["date"] {
			t.Errorf("day %d repeats a date", i)
		}
	}
	if b.Data.Daily[0]["uvi"] != 5.0 || b.Data.Daily[6]["uvi"] != nil {
		t.Errorf("uvi: first %v, last %v", b.Data.Daily[0]["uvi"], b.Data.Daily[6]["uvi"])
	}

	if b.Data.Now["station"] != nil {
		t.Errorf("without a town the county average has no station: %v", b.Data.Now)
	}
	b = get("/api/v1/weather/66000?town=66000060")
	if b.Data.Now["station"] != "臺中" || b.Data.Now["temp"] != 19.3 || b.Data.Now["pressure"] != 1012.4 {
		t.Errorf("with a town the nearest station is used: %v", b.Data.Now)
	}
	if len(b.Data.Hourly) != 48 {
		t.Errorf("hourly with a town: %d", len(b.Data.Hourly))
	}

	b = get("/api/v1/weather/66000?town=66000010")
	if b.Data.TownName != "中區" || len(b.Data.Hourly) != 0 || len(b.Data.Daily) != 0 || len(b.Data.Periods) != 3 {
		t.Errorf("a town without forecasts: %+v", b.Data)
	}

	for _, path := range []string{
		"/api/v1/weather/99999",
		"/api/v1/weather/abc",
		"/api/v1/weather/66000?town=63000050",
		"/api/v1/weather/66000?town=nope",
		"/api/v1/weather/66000?county=66000",
	} {
		w := do(r, path)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
		var e struct {
			Error struct{ Code string } `json:"error"`
		}
		if json.Unmarshal(w.Body.Bytes(), &e) != nil || e.Error.Code == "" {
			t.Errorf("%s: error body %s", path, w.Body)
		}
	}
}
