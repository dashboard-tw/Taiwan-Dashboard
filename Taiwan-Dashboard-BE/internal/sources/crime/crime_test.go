// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package crime

import (
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/crime.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Parse(b)
	if err != nil || len(rows) == 0 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	aug := time.Date(2026, 8, 1, 0, 0, 0, 0, pipeline.Taipei)
	total := 0
	for _, r := range rows {
		if r.County == "機關別總計" || r.County == "署所屬機關" || !r.Month.Equal(aug) {
			t.Fatalf("unexpected row %+v", r)
		}
		if r.County == "新北市" && r.Category == "總計" {
			total = r.Cases
		}
	}
	if total <= 0 {
		t.Errorf("no New Taipei total")
	}
}
