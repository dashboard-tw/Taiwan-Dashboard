// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import "time"

type Schedule struct {
	Every  time.Duration
	Offset time.Duration
}

// weekAnchor 是超過一天的排程的起點（星期一零時）。從固定起點算，重啟時才不會每天重跑每週的工作
var weekAnchor = time.Date(2026, 1, 5, 0, 0, 0, 0, Taipei)

func (s Schedule) Next(now time.Time) time.Time {
	if s.Every > 24*time.Hour {
		start := weekAnchor.Add(s.Offset)
		next := start
		if now.After(start) {
			next = start.Add((now.Sub(start)/s.Every + 1) * s.Every)
		}
		for !next.After(now) {
			next = next.Add(s.Every)
		}
		return next
	}
	local := now.In(Taipei)
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, Taipei)
	elapsed := local.Sub(midnight) - s.Offset
	slots := elapsed / s.Every
	if elapsed < 0 {
		slots = -1
	}
	next := midnight.Add(s.Offset + (slots+1)*s.Every)
	for !next.After(now) {
		next = next.Add(s.Every)
	}
	return next
}
