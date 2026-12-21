// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"strings"
	"testing"

	"dashboard.tw/backend/internal/component"
)

func TestDigestLine(t *testing.T) {
	byCounty := component.Rows{Columns: []string{"county_code", "data"},
		Values: [][]any{{"63000", 2.0}, {"66000", 0.0}, {"64000", 1.0}}}
	temp := 17.6
	cases := []struct {
		slug, county string
		rows         component.Rows
		w            *NowWeather
		want         string
	}{
		{"county-forecast", "66000", component.Rows{}, &NowWeather{Temp: &temp, Wx: "晴"}, "現在 18 度，晴。"},
		{"county-forecast", "", component.Rows{}, nil, ""},
		{"weather-warning-by-county", "63000", byCounty, nil, "有 2 項天氣特報。"},
		{"weather-warning-by-county", "66000", byCounty, nil, "沒有天氣特報。"},
		{"weather-warning-by-county", "", byCounty, nil, "2 個縣市有天氣特報。"},
		{"water-outage-by-county", "", byCounty, nil, "全台目前停水 3 件。"},
		{"quake-max-intensity-by-county", "", byCounty, nil, "近 7 天最大震度 2 級。"},
		{"aqi-by-county", "", byCounty, nil, "全台空氣品質平均 1，良好。"},
		{"reservoir-by-county", "", byCounty, nil, ""},
		{"reservoir-by-county", "10020", byCounty, nil, ""},
		{"power-load-today", "", component.Rows{Columns: []string{"x_axis", "y_axis", "data"},
			Values: [][]any{{"t1", "用電量", 29965.0}, {"t1", "預估最大供電能力", 34806.0}}}, nil, "目前用電 29,965 MW。"},
		{"rail-alert-list", "", component.Rows{Columns: []string{"x_axis", "data"}}, nil, "臺鐵和高鐵正常行駛。"},
	}
	for _, c := range cases {
		got := DigestLine(c.slug, c.rows, c.county, c.w)
		if got != c.want {
			t.Errorf("%s %q = %q, want %q", c.slug, c.county, got, c.want)
		}
		for _, bad := range []string{"緊急", "警報", "；", "（", "("} {
			if strings.Contains(got, bad) {
				t.Errorf("%s uses %q: %s", c.slug, bad, got)
			}
		}
	}
	if DigestTitle("", 7*60) != "早安" || DigestTitle("臺北市", 19*60) != "臺北市晚安" {
		t.Error("titles")
	}
}
