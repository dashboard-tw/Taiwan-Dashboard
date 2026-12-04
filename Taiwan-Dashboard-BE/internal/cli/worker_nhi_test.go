// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"slices"
	"testing"
	"time"

	"dashboard.tw/backend/internal/config"
	"dashboard.tw/backend/internal/pipeline"
)

func TestNHIJobsAreSpacedOut(t *testing.T) {
	day := 24 * time.Hour
	var ids []string
	byDay := map[string]string{}
	for _, s := range registry(config.Config{}) {
		sp, ok := s.pipeline.(pipeline.Spaced)
		if !ok {
			continue
		}
		id := s.pipeline.Dataset().ID
		ids = append(ids, id)
		gap := sp.MinGap()
		if s.schedule.Every%(7*day) != 0 || s.schedule.Every <= gap.AfterSuccess {
			t.Errorf("%s runs every %v, want whole weeks longer than %v", id, s.schedule.Every, gap.AfterSuccess)
		}

		now := time.Date(2026, 12, 4, 12, 0, 0, 0, pipeline.Taipei)
		prev := time.Time{}
		for range 60 {
			next := s.schedule.Next(now)
			if !prev.IsZero() && next.Sub(prev) < gap.AfterSuccess {
				t.Errorf("%s runs at %v and %v", id, prev, next)
			}
			d := next.In(pipeline.Taipei).Format(time.DateOnly)
			if other, ok := byDay[d]; ok && other != id {
				t.Errorf("%s and %s both run on %s", other, id, d)
			}
			byDay[d] = id
			prev, now = next, next
		}
	}
	slices.Sort(ids)
	want := []string{"drug_claim", "er_crowding", "home_care", "imaging_device", "medical_facility", "nhi_indicator", "self_pay_item"}
	if !slices.Equal(ids, want) {
		t.Errorf("spaced jobs = %v, want %v", ids, want)
	}
}
