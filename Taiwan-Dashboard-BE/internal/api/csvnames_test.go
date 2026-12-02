// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"strings"
	"testing"

	"dashboard.tw/backend/internal/component"
)

func TestWithCountyNames(t *testing.T) {
	cat := &component.Catalog{Counties: []component.County{{Code: "63000", Name: "臺北市"}}}
	rows := component.Rows{Columns: []string{"county_code", "data"}, Values: [][]any{{"63000", -0.6}}}
	got := string(toCSV(withCountyNames(rows, cat)))
	if !strings.Contains(got, "county_code,county_name,data\n63000,臺北市,-0.6\n") {
		t.Errorf("got %q", got)
	}
	other := component.Rows{Columns: []string{"x_axis", "data"}, Values: [][]any{{"a", 1.0}}}
	if r := withCountyNames(other, cat); len(r.Columns) != 2 {
		t.Errorf("non-county rows changed: %v", r.Columns)
	}
}
