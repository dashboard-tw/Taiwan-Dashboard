// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"fmt"
	"testing"
	"time"
)

func TestPresenceCountsOncePerVisit(t *testing.T) {
	now := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	p := &presence{now: func() time.Time { return now }}
	if online, count := p.touch("visitor-a1", "1.1.1.1", true); online != 1 || !count {
		t.Fatalf("first visit: online=%d count=%v", online, count)
	}
	if _, count := p.touch("visitor-a1", "1.1.1.1", true); count {
		t.Error("a repeated new from an online visitor must not count again")
	}
	if online, _ := p.touch("visitor-b2", "2.2.2.2", false); online != 2 {
		t.Errorf("online = %d, want 2", online)
	}
	now = now.Add(6 * time.Minute)
	if online, _ := p.touch("visitor-c3", "3.3.3.3", false); online != 1 {
		t.Errorf("visitors silent for 6 minutes should drop off, online = %d", online)
	}
}

func TestPresenceLimitsOneIP(t *testing.T) {
	now := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	p := &presence{now: func() time.Time { return now }}
	counted := 0
	online := 0
	for i := range 100 {
		o, c := p.touch(fmt.Sprintf("visitor-%04d", i), "9.9.9.9", true)
		online = o
		if c {
			counted++
		}
	}
	if online != visitorsPerIP || counted != visitorsPerIP {
		t.Errorf("one IP: online=%d counted=%d, want %d", online, counted, visitorsPerIP)
	}
	now = now.Add(6 * time.Minute)
	if o, c := p.touch("visitor-new1", "9.9.9.9", true); o != 1 || !c {
		t.Errorf("after the window: online=%d counted=%v", o, c)
	}
}
