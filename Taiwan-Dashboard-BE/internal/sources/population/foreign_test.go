// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package population

import (
	"os"
	"testing"
)

func TestParseForeign(t *testing.T) {
	b, err := os.ReadFile("testdata/foreign.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, warnings, err := ParseForeign(b)
	if err != nil || len(warnings) != 0 || len(rows) == 0 {
		t.Fatalf("rows=%d warnings=%v err=%v", len(rows), warnings, err)
	}
	found := false
	for _, r := range rows {
		if r.County == "區域別總計" {
			t.Fatal("the national total must be skipped")
		}
		if r.Year == 2025 && r.County == "新北市" && r.Nationality == "總計" && r.Count > 50000 {
			found = true
		}
	}
	if !found {
		t.Errorf("no 2025 New Taipei total in %d rows", len(rows))
	}
}
