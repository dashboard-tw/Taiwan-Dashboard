// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"context"
	"strings"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/screen"
)

func wcAt(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, pipeline.Taipei) }

func wcInt(v int) *int { return &v }

func wcPeriod(d1, h1, d2, h2, pop, lo, hi int, wx string) screen.WeatherPeriod {
	p := screen.WeatherPeriod{Start: wcAt(d1, h1), End: wcAt(d2, h2), Pop: wcInt(pop), MinT: wcInt(lo), MaxT: wcInt(hi)}
	if wx != "" {
		p.Wx = &wx
	}
	return p
}

// wcDays 是 12 月 22 日 20 點看到的縣市預報
func wcDays(todayPop, todayHi, nightLo, tomorrowPop, tomorrowLo, tomorrowHi int, wx string) []screen.WeatherPeriod {
	return []screen.WeatherPeriod{
		wcPeriod(21, 18, 22, 6, 0, 14, 16, "晴"),
		wcPeriod(22, 6, 22, 18, todayPop, 15, todayHi, "多雲"),
		wcPeriod(22, 12, 22, 18, todayPop, 16, todayHi-1, "多雲"),
		wcPeriod(22, 18, 23, 6, todayPop, nightLo, nightLo+2, "多雲"),
		wcPeriod(23, 6, 23, 18, tomorrowPop, tomorrowLo, tomorrowHi, wx),
		wcPeriod(23, 18, 24, 6, tomorrowPop, 5, tomorrowHi-3, "陰"),
	}
}

func TestCompareDays(t *testing.T) {
	d := CompareDays(wcDays(20, 25, 14, 70, 15, 21, "陰短暫雨"), wcAt(22, 20))
	got := []int{*d.TodayMax, *d.TodayPop, *d.TomorrowMin, *d.TomorrowMax, *d.TomorrowPop}
	want := []int{25, 20, 14, 21, 70}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if d.TomorrowWx != "陰短暫雨" {
		t.Errorf("wx = %q", d.TomorrowWx)
	}
}

func TestWeatherChangeText(t *testing.T) {
	cases := []struct {
		name        string
		periods     []screen.WeatherPeriod
		title, body string
	}{
		{"cold", wcDays(10, 18, 9, 10, 10, 17, "多雲"), "明天很冷", "臺北市明天最低 9°。"},
		{"rain", wcDays(20, 25, 18, 80, 19, 24, "陰短暫雨"), "明天可能下雨", "臺北市明天降雨機率 80%。"},
		{"hot", wcDays(10, 22, 17, 10, 18, 27, "晴時多雲"), "明天比今天熱 5 度", "臺北市明天最高 27°，晴時多雲。"},
		{"cool", wcDays(10, 25, 17, 20, 18, 20, "陰"), "明天比今天冷 5 度", "臺北市明天最高 20°，陰。"},
		{"cool no wx", wcDays(10, 25, 17, 20, 18, 20, ""), "明天比今天冷 5 度", "臺北市明天最高 20°。"},
		{"cool 4 degrees", wcDays(10, 25, 17, 20, 18, 21, "陰"), "", ""},
		{"hot 4 degrees", wcDays(10, 22, 17, 10, 18, 26, "晴"), "", ""},
		{"nothing", wcDays(10, 25, 17, 20, 18, 23, "多雲"), "", ""},
		{"wet today", wcDays(40, 25, 17, 90, 18, 24, "雨"), "", ""},
		{"cold wins", wcDays(10, 25, 8, 90, 9, 15, "雨"), "明天很冷", "臺北市明天最低 8°。"},
		{"rain beats cool", wcDays(10, 25, 17, 70, 18, 19, "雨"), "明天可能下雨", "臺北市明天降雨機率 70%。"},
		{"no data", nil, "", ""},
		{"no tomorrow", wcDays(10, 25, 17, 20, 18, 20, "陰")[:3], "", ""},
	}
	for _, c := range cases {
		title, body, ok := WeatherChangeText("臺北市", CompareDays(c.periods, wcAt(22, 20)))
		if title != c.title || body != c.body || ok != (c.title != "") {
			t.Errorf("%s: got %q %q %v, want %q %q", c.name, title, body, ok, c.title, c.body)
		}
		for _, bad := range []string{"警報", "緊急", "；", "（", "("} {
			if strings.Contains(title+body, bad) {
				t.Errorf("%s uses %q", c.name, bad)
			}
		}
	}
}

type forecastSource struct {
	fakeSource
	periods map[string][]screen.WeatherPeriod
}

func (s *forecastSource) CountyForecast(_ context.Context, county string) ([]screen.WeatherPeriod, error) {
	return s.periods[county], nil
}

func TestRunWeatherChange(t *testing.T) {
	v := newEnv(t)
	src := &forecastSource{periods: map[string][]screen.WeatherPeriod{
		"63000": wcDays(10, 25, 17, 20, 18, 20, "陰"),
		"65000": wcDays(10, 25, 17, 20, 18, 23, "多雲"),
	}}
	v.e.Source = src
	now := wcAt(22, 19)
	v.e.Now = func() time.Time { return now }

	const devA, devB, devC = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222",
		"33333333-3333-4333-8333-333333333333"
	v.device(devA, "63000")
	v.device(devB, "65000")
	v.device(devC, "63000")
	v.subscribe(devA, Subscription{Key: WeatherChangeKey})
	v.subscribe(devB, Subscription{Key: WeatherChangeKey})

	run := func() int {
		t.Helper()
		n, err := v.e.RunWeatherChange(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := run(); n != 0 {
		t.Fatalf("19:00 queued %d", n)
	}
	now = wcAt(22, 20)
	if n := run(); n != 1 {
		t.Fatalf("queued %d, want 1", n)
	}
	msgs := v.drain()
	if len(msgs) != 1 {
		t.Fatalf("sent %d", len(msgs))
	}
	m := msgs[0]
	if m.Title != "明天比今天冷 5 度" || m.Body != "臺北市明天最高 20°，陰。" || m.TemplateKey != WeatherChangeKey ||
		m.County != "63000" || m.Component != "" || m.Sound != "default" {
		t.Errorf("message = %+v", m)
	}

	now = wcAt(22, 20).Add(30 * time.Minute)
	src.periods["63000"] = wcDays(10, 25, 8, 20, 9, 20, "陰")
	if n := run(); n != 0 {
		t.Errorf("same day queued %d again", n)
	}

	now = wcAt(23, 20)
	src.periods["63000"], src.periods["65000"] = nil, nil
	if n := run(); n != 0 {
		t.Errorf("missing data queued %d", n)
	}
}

func TestWeatherChangeCatalog(t *testing.T) {
	v := newEnv(t)
	list, err := v.e.Catalog(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		if c.Key == WeatherChangeKey {
			if c.Name != "天氣變化" || c.Scope != ScopeCounty || c.CustomThreshold || c.Threshold != nil || c.Component != "" {
				t.Errorf("entry = %+v", c)
			}
			return
		}
	}
	t.Fatal("weather-change is not in the catalog")
}

func TestQueueTestWeatherChange(t *testing.T) {
	v := newEnv(t)
	const dev = "44444444-4444-4444-8444-444444444444"
	v.device(dev, "64000")
	if err := v.e.QueueTestAs(context.Background(), dev, WeatherChangeKey, "明天很冷", "高雄市明天最低 9°。"); err != nil {
		t.Fatal(err)
	}
	msgs := v.drain()
	if len(msgs) != 1 || msgs[0].TemplateKey != WeatherChangeKey || msgs[0].County != "64000" || msgs[0].Component != "" {
		t.Fatalf("messages = %+v", msgs)
	}
	if err := v.e.QueueTestAs(context.Background(), dev, "aqi-high", "a", "b"); err == nil {
		t.Error("other templates should be refused")
	}
}
