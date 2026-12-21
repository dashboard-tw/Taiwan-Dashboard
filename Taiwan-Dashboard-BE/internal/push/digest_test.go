// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"strings"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/screen"
)

func TestDigestBody(t *testing.T) {
	lo, hi, pop, uv := 18, 25, 20, 9
	w := &TodayWeather{MinT: &lo, MaxT: &hi, Wx: "多雲", Pop: &pop, UVI: &uv}
	aqi := 120.0
	cases := []struct {
		items []string
		w     *TodayWeather
		aqi   *float64
		want  string
	}{
		{[]string{"temp", "weather"}, w, nil, "今天 18 到 25 度，多雲。"},
		{[]string{"temp"}, w, nil, "今天 18 到 25 度。"},
		{[]string{"weather"}, w, nil, "今天多雲。"},
		{[]string{"rain"}, w, nil, "降雨機率 20%。"},
		{[]string{"aqi"}, nil, &aqi, "空氣品質對敏感族群不健康。"},
		{[]string{"uv"}, w, nil, "紫外線過量。"},
		{[]string{"uv", "aqi", "rain"}, &TodayWeather{}, nil, ""},
		{[]string{"weather", "temp"}, &TodayWeather{Wx: "晴"}, nil, "今天晴。"},
	}
	for _, c := range cases {
		got := DigestBody(c.items, c.w, c.aqi)
		if got != c.want {
			t.Errorf("%v = %q, want %q", c.items, got, c.want)
		}
		for _, bad := range []string{"緊急", "警報", "；", "（", "("} {
			if strings.Contains(got, bad) {
				t.Errorf("%v uses %q", c.items, bad)
			}
		}
	}
}

func TestTodayFrom(t *testing.T) {
	at := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, pipeline.Taipei) }
	i := func(v int) *int { return &v }
	s := func(v string) *string { return &v }
	w := &screen.Weather{
		Periods: []screen.WeatherPeriod{
			{Start: at(22, 0), End: at(22, 6), Wx: s("晴"), Pop: i(0), MinT: i(15), MaxT: i(17)},
			{Start: at(22, 6), End: at(22, 18), Wx: s("多雲"), Pop: i(20), MinT: i(17), MaxT: i(25)},
			{Start: at(22, 18), End: at(23, 6), Wx: s("陰"), Pop: i(60), MinT: i(14), MaxT: i(19)},
		},
		Daily: []screen.WeatherDay{{Date: "2026-12-22", UVI: i(4)}},
	}
	got := TodayFrom(w, at(22, 5))
	if *got.MinT != 15 || *got.MaxT != 25 || got.Wx != "多雲" || *got.Pop != 20 || *got.UVI != 4 {
		t.Errorf("at 05:00 = %+v", got)
	}
	got = TodayFrom(w, at(22, 7))
	if *got.MinT != 17 || *got.MaxT != 25 || got.Wx != "多雲" {
		t.Errorf("at 07:00 = %+v", got)
	}
}
