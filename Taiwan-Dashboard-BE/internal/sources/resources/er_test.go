// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package resources

import (
	"os"
	"testing"
)

func TestParseERPage(t *testing.T) {
	b, err := os.ReadFile("testdata/er.json")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseERPage(b)
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	r := rows[0]
	if r.Quarter != "2023Q3" || r.CountyCode != "10013" || r.HospName != "大新醫院" || *r.Ratio != 0 || *r.National != 4.78 {
		t.Errorf("first = %+v (national %v)", r, *r.National)
	}
}
