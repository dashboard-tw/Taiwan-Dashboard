// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"encoding/json"
	"regexp"
	"strconv"
	"testing"
	"time"

	"dashboard.tw/backend/internal/config"
	"dashboard.tw/backend/seed"
)

func TestSeedWindowsOutlastSchedule(t *testing.T) {
	every := map[string]time.Duration{}
	for _, s := range registry(config.Config{ImageDir: t.TempDir()}) {
		every[s.pipeline.Dataset().ID] = s.schedule.Every
	}
	var raw any
	if err := json.Unmarshal(seed.MVP, &raw); err != nil {
		t.Fatal(err)
	}
	table := regexp.MustCompile(`(?:FROM|JOIN) ref\.(\w+)`)
	window := regexp.MustCompile(`last_seen_at >= now\(\) - interval '(\d+) days'`)
	checked := 0
	var walk func(slug string, v any)
	walk = func(slug string, v any) {
		switch x := v.(type) {
		case map[string]any:
			if s, ok := x["slug"].(string); ok {
				slug = s
			}
			for _, c := range x {
				walk(slug, c)
			}
		case []any:
			for _, c := range x {
				walk(slug, c)
			}
		case string:
			for _, w := range window.FindAllStringSubmatch(x, -1) {
				days, _ := strconv.Atoi(w[1])
				for _, tb := range table.FindAllStringSubmatch(x, -1) {
					e, ok := every[tb[1]]
					if !ok {
						continue
					}
					checked++
					if time.Duration(days)*24*time.Hour <= e {
						t.Errorf("%s: %d-day window, but %s is fetched every %s", slug, days, tb[1], e)
					}
				}
			}
		}
	}
	walk("", raw)
	if checked < 20 {
		t.Errorf("checked %d windows, want at least 20", checked)
	}
}
