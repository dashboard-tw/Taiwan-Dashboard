// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package testdb

import (
	"testing"
	"time"
)

func TestStaleName(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	cases := map[string]bool{
		"dtw_test_1799990000_ab12cd34ef56": true,
		"dtw_test_1800000000_ab12cd34ef56": false,
		"dtw_test_ab12cd34ef56":            false,
		"dashboardtw":                      false,
		"dtw_test_1799990000_x":            false,
	}
	for name, want := range cases {
		if got := StaleName(name, now.Add(-time.Second)); got != want {
			t.Errorf("StaleName(%q) = %v, want %v", name, got, want)
		}
	}
}
