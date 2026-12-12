// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"fmt"
	"time"
)

// Summary 是一次抓取結果的一行摘要，例如「+464     資料 10:45   2.8s」
func Summary(res Result, elapsed time.Duration, now time.Time) string {
	count := fmt.Sprintf("%d/%d", res.RowsInserted, res.RowsFetched)
	if res.RowsInserted > 0 {
		count = fmt.Sprintf("+%d", res.RowsInserted)
	}
	observed := "資料 --   "
	if !res.LastObservedAt.IsZero() {
		t := res.LastObservedAt.In(Taipei)
		if y, m, d := t.Date(); y == now.In(Taipei).Year() && m == now.In(Taipei).Month() && d == now.In(Taipei).Day() {
			observed = "資料 " + t.Format("15:04")
		} else {
			observed = "資料 " + t.Format("01-02")
		}
	}
	line := fmt.Sprintf("%-8s %s  %6s", count, observed, Elapsed(elapsed))
	if n := len(res.Warnings); n > 0 {
		line += fmt.Sprintf("  警告 %d", n)
	}
	return line
}

// Elapsed 把耗時寫成 0.8s、12s、3m05s
func Elapsed(d time.Duration) string {
	switch {
	case d < 10*time.Second:
		return fmt.Sprintf("%.1fs", d.Seconds())
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	default:
		return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
	}
}
