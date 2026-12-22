// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/push"
	"dashboard.tw/backend/internal/screen"
)

type changeSource struct {
	digestSource
	periods map[string][]screen.WeatherPeriod
}

func (s changeSource) CountyForecast(_ context.Context, county string) ([]screen.WeatherPeriod, error) {
	return s.periods[county], nil
}

func changePeriods(todayHi, tomorrowHi int) []screen.WeatherPeriod {
	at := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, pipeline.Taipei) }
	period := func(from, to time.Time, lo, hi int) screen.WeatherPeriod {
		pop, wx := 10, "晴時多雲"
		return screen.WeatherPeriod{Start: from, End: to, Pop: &pop, MinT: &lo, MaxT: &hi, Wx: &wx}
	}
	return []screen.WeatherPeriod{
		period(at(22, 6), at(22, 18), 16, todayHi),
		period(at(22, 18), at(23, 6), 16, 18),
		period(at(23, 6), at(23, 18), 17, tomorrowHi),
		period(at(23, 18), at(24, 6), 16, 19),
	}
}

func TestAppWeatherChange(t *testing.T) {
	e := newPushEnv(t)
	cold := changePeriods(22, 23)[:2]
	low := 9
	cold[1].MinT = &low
	e.engine.Source = changeSource{periods: map[string][]screen.WeatherPeriod{
		"66000": changePeriods(22, 27), "63000": changePeriods(22, 23), "65000": changePeriods(22, 23)[:2], "09007": cold,
	}}
	hour := 9
	e.engine.Now = func() time.Time { return time.Date(2026, 12, 22, hour, 0, 0, 0, pipeline.Taipei) }
	deliveries := func() (n int) {
		t.Helper()
		if err := e.raw.QueryRow(`SELECT count(*) FROM app.push_delivery`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	get := func(county string) push.WeatherChange {
		t.Helper()
		w := e.call(t, "GET", "/api/v1/notifications/weather-change?county="+county, nil)
		var out struct{ Data push.WeatherChange }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatalf("%s = %d %s", county, w.Code, w.Body.String())
		}
		if cc := w.Header().Get("Cache-Control"); cc != "private, max-age=300" {
			t.Errorf("Cache-Control = %q", cc)
		}
		if out.Data.Status != push.ChangeSend && strings.Contains(w.Body.String(), "title") {
			t.Errorf("%s has a title: %s", county, w.Body.String())
		}
		return out.Data
	}

	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice, gin.H{"platform": "ios", "token": "a1b2c3d4e5f6a7b8", "county": "66000"}); w.Code != 200 {
		t.Fatalf("register = %d", w.Code)
	}
	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice+"/subscriptions", gin.H{"subscriptions": []gin.H{{"key": "weather-change"}}}); w.Code != 200 {
		t.Fatalf("subscribe = %d", w.Code)
	}
	for _, h := range []int{9, 20} {
		hour = h
		for county, want := range map[string]string{"66000": "send", "63000": "none", "65000": "unavailable", "10002": "unavailable", "09007": "send"} {
			if got := get(county); got.Status != want || got.County != county {
				t.Errorf("%d:00 %s = %+v, want %s", h, county, got, want)
			}
		}
	}
	if n := deliveries(); n != 0 {
		t.Fatalf("reading queued %d deliveries", n)
	}

	for _, q := range []string{"", "?county=", "?county=99999", "?county=abc"} {
		w := e.call(t, "GET", "/api/v1/notifications/weather-change"+q, nil)
		if w.Code != 400 || !strings.Contains(w.Body.String(), "invalid_county") || strings.Contains(w.Header().Get("Cache-Control"), "max-age") {
			t.Errorf("%q = %d %s", q, w.Code, w.Body.String())
		}
	}

	got := get("66000")
	if n, err := e.engine.RunWeatherChange(context.Background()); n != 1 || err != nil {
		t.Fatalf("run = %d %v", n, err)
	}
	var title, body string
	if err := e.raw.QueryRow(`SELECT title, body FROM app.push_delivery`).Scan(&title, &body); err != nil {
		t.Fatal(err)
	}
	if got.Title != title || got.Body != body || title != "明天比今天熱 5 度" || body != "臺中市明天最高 27°，晴時多雲。" {
		t.Errorf("endpoint %+v, push %q %q", got, title, body)
	}

	if _, err := e.raw.Exec(`UPDATE app.push_template SET enabled = false WHERE key = 'weather-change'`); err != nil {
		t.Fatal(err)
	}
	if got := get("66000"); got.Status != push.ChangeNone {
		t.Errorf("disabled = %+v", got)
	}
}
