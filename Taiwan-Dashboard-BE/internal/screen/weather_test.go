// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen

import (
	"database/sql"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

func TestNextPeriodsSkipsOverlaps(t *testing.T) {
	at := func(day, hour int) time.Time { return time.Date(2026, 12, day, hour, 0, 0, 0, pipeline.Taipei) }
	var all []WeatherPeriod
	for d := 16; d <= 19; d++ {
		all = append(all,
			WeatherPeriod{Start: at(d, 0), End: at(d, 6)},
			WeatherPeriod{Start: at(d, 6), End: at(d, 18)},
			WeatherPeriod{Start: at(d, 12), End: at(d, 18)},
			WeatherPeriod{Start: at(d, 18), End: at(d+1, 6)},
		)
	}
	cases := []struct {
		now  time.Time
		want []time.Time
	}{
		{at(17, 23), []time.Time{at(17, 18), at(18, 6), at(18, 18)}},
		{at(18, 1), []time.Time{at(18, 0), at(18, 6), at(18, 18)}},
		{at(18, 13), []time.Time{at(18, 12), at(18, 18), at(19, 6)}},
		{at(18, 7), []time.Time{at(18, 6), at(18, 18), at(19, 6)}},
	}
	for _, c := range cases {
		got := nextPeriods(all, c.now, 3)
		if len(got) != 3 {
			t.Fatalf("%v: %d periods", c.now, len(got))
		}
		for i, p := range got {
			if !p.Start.Equal(c.want[i]) {
				t.Errorf("%v: period %d starts %v, want %v", c.now, i, p.Start, c.want[i])
			}
		}
	}
	if got := nextPeriods(all, at(25, 0), 3); len(got) != 0 {
		t.Errorf("no future periods: got %d", len(got))
	}
}

func TestWxCodeKeepsTwoDigits(t *testing.T) {
	for in, want := range map[int64]string{3: "03", 42: "42", 1: "01"} {
		if got := wxCode(sql.NullInt64{Int64: in, Valid: true}); got == nil || *got != want {
			t.Errorf("wxCode(%d) = %v, want %s", in, got, want)
		}
	}
	if wxCode(sql.NullInt64{}) != nil {
		t.Error("a missing code must be null")
	}
}
