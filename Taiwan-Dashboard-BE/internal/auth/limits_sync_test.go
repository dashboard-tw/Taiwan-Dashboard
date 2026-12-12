// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package auth

import (
	"os"
	"regexp"
	"strconv"
	"testing"
)

func TestFrontendLimitsMatch(t *testing.T) {
	src, err := os.ReadFile("../../../frontend/src/lib/apiLimits.ts")
	if err != nil {
		t.Skip("找不到前端檔案")
	}
	num := func(pattern string) int {
		t.Helper()
		m := regexp.MustCompile(pattern).FindSubmatch(src)
		if m == nil {
			t.Fatalf("apiLimits.ts 找不到 %s", pattern)
		}
		n, _ := strconv.Atoi(string(m[1]))
		return n
	}
	tier := func(name string, want Tier) {
		t.Helper()
		block := name + `: \{ perDay: (\d+), perMinute: \d+, mbPerDay: \d+ \}`
		if got := num(block); got != want.PerDay {
			t.Errorf("%s perDay = %d，後端是 %d", name, got, want.PerDay)
		}
		if got := num(name + `: \{ perDay: \d+, perMinute: (\d+)`); got != want.PerMinute {
			t.Errorf("%s perMinute = %d，後端是 %d", name, got, want.PerMinute)
		}
		if got := num(name + `: \{ perDay: \d+, perMinute: \d+, mbPerDay: (\d+)`); int64(got) != want.BytesPerDay>>20 {
			t.Errorf("%s mbPerDay = %d，後端是 %d", name, got, want.BytesPerDay>>20)
		}
	}
	tier("free", Tiers[TierFree])
	tier("partner", Tiers[TierPartner])
	if got := num(`maxClients: (\d+)`); got != MaxClients {
		t.Errorf("maxClients = %d，後端是 %d", got, MaxClients)
	}
	if got := num(`tokenHours: (\d+)`); got != int(TokenTTL.Hours()) {
		t.Errorf("tokenHours = %d，後端是 %v", got, TokenTTL.Hours())
	}
}
