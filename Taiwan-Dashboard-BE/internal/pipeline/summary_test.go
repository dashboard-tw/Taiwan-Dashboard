// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"testing"
	"time"
)

func TestSummary(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 48, 0, 0, Taipei)
	cases := []struct {
		res     Result
		elapsed time.Duration
		want    string
	}{
		{Result{RowsFetched: 464, RowsInserted: 464, LastObservedAt: now.Add(-3 * time.Minute)}, 2807 * time.Millisecond,
			"+464     資料 10:45    2.8s"},
		{Result{RowsFetched: 86, LastObservedAt: time.Date(2026, 11, 30, 12, 33, 0, 0, Taipei)}, 185 * time.Millisecond,
			"0/86     資料 11-30    0.2s"},
		{Result{RowsFetched: 3, Warnings: []string{"a", "b"}}, 75 * time.Second,
			"0/3      資料 --      1m15s  警告 2"},
	}
	for _, c := range cases {
		if got := Summary(c.res, c.elapsed, now); got != c.want {
			t.Errorf("Summary() = %q, want %q", got, c.want)
		}
	}
}
