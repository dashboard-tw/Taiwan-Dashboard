// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"testing"
	"time"
)

func TestReportRange(t *testing.T) {
	now := time.Date(2026, 12, 3, 1, 0, 0, 0, taipei)
	day := func(t time.Time) string { return t.Format(time.DateOnly) }
	for _, c := range []struct {
		month, from, to string
		want            [2]string
		bad             bool
	}{
		{want: [2]string{"2026-11-01", "2026-11-30"}},
		{month: "2026-02", want: [2]string{"2026-02-01", "2026-02-28"}},
		{from: "2026-06-01", to: "2026-11-30", want: [2]string{"2026-06-01", "2026-11-30"}},
		{from: "2026-06-01", bad: true},
		{from: "2026-06-02", to: "2026-06-01", bad: true},
		{month: "2026-11", from: "2026-11-01", to: "2026-11-02", bad: true},
	} {
		f, to, err := reportRange(c.month, c.from, c.to, now)
		if c.bad {
			if err == nil {
				t.Errorf("%+v: no error", c)
			}
			continue
		}
		if err != nil || day(f) != c.want[0] || day(to) != c.want[1] {
			t.Errorf("%+v: %s..%s %v", c, day(f), day(to), err)
		}
	}
}
