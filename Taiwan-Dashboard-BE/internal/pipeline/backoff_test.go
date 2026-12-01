// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"testing"
	"time"
)

func TestBackoff(t *testing.T) {
	ten := 10 * time.Minute
	for streak, want := range map[int]time.Duration{
		0: 0, 2: 0, 3: 20 * time.Minute, 4: 40 * time.Minute, 5: time.Hour, 30: time.Hour,
	} {
		if got := backoff(ten, streak); got != want {
			t.Errorf("backoff(10m, %d) = %s, want %s", streak, got, want)
		}
	}
	if got := backoff(24*time.Hour, 9); got != 24*time.Hour {
		t.Errorf("daily jobs keep their own interval, got %s", got)
	}
}

func TestNextRunSkipsSlotsWhileFailing(t *testing.T) {
	s := Schedule{10 * time.Minute, 3 * time.Minute}
	last := at(15, 3)
	if got := nextRun(s, last, last, 0); !got.Equal(at(15, 13)) {
		t.Errorf("no failures: %s", got.In(Taipei))
	}
	if got := nextRun(s, last, last, 3); !got.Equal(at(15, 23)) {
		t.Errorf("3 failures: %s", got.In(Taipei))
	}
	if got := nextRun(s, last, last, 9); !got.Equal(at(16, 3)) {
		t.Errorf("9 failures: %s", got.In(Taipei))
	}
}

func TestLongJobsRetrySoonAfterFailing(t *testing.T) {
	week := Schedule{7 * 24 * time.Hour, 9 * time.Hour}
	last := at(9, 0)
	regular := week.Next(last)
	if got := nextRun(week, last, last, 0); !got.Equal(regular) {
		t.Errorf("no failures: %s, want %s", got.In(Taipei), regular.In(Taipei))
	}
	for streak, want := range map[int]time.Duration{
		1: time.Hour, 2: 3 * time.Hour, 3: 6 * time.Hour, 4: 12 * time.Hour, 5: 24 * time.Hour, 20: 24 * time.Hour,
	} {
		if got := nextRun(week, last, last, streak); !got.Equal(last.Add(want)) {
			t.Errorf("%d failures: %s, want %s", streak, got.In(Taipei), last.Add(want).In(Taipei))
		}
	}
	nearSlot := regular.Add(-30 * time.Minute)
	if got := nextRun(week, nearSlot, nearSlot, 1); !got.Equal(regular) {
		t.Errorf("a retry never goes past the regular slot: %s", got.In(Taipei))
	}
	daily := Schedule{24 * time.Hour, 9 * time.Hour}
	if got := nextRun(daily, last, last, 1); !got.Equal(daily.Next(last)) {
		t.Errorf("daily jobs wait for their next slot: %s", got.In(Taipei))
	}
}
