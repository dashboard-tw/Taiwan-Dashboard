// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package osm

import (
	"os"
	"testing"
)

func TestParse(t *testing.T) {
	body, err := os.ReadFile("testdata/overpass.json")
	if err != nil {
		t.Fatal(err)
	}
	list, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	byID := map[string]Place{}
	for _, p := range list {
		count[p.Category]++
		byID[p.ID] = p
		if p.Name == "" || p.Lat < 21.5 || p.Lng < 118 {
			t.Errorf("bad place %+v", p)
		}
	}
	if count["convenience"] != 3 || count["supermarket"] != 1 || count["cafe"] != 2 || count["park"] != 2 {
		t.Fatalf("counts = %v", count)
	}
	if _, ok := byID["n1"]; ok {
		t.Error("place outside Taiwan was kept")
	}
	if p := byID["n270132703"]; p.Brand != "全聯福利中心" || p.Hours != "Mo-Su 07:00-22:00" {
		t.Errorf("supermarket = %+v", p)
	}
	for _, p := range list {
		if p.Category == "park" && p.ID[0] == 'n' {
			t.Errorf("park without area: %+v", p)
		}
	}
}

func TestParseBranch(t *testing.T) {
	list, err := Parse([]byte(`{"elements":[{"type":"node","id":5,"lat":25,"lon":121.5,
		"tags":{"shop":"convenience","name":"7-ELEVEN","branch":"信義門市"}},
		{"type":"way","id":6,"center":{"lat":25,"lon":121.5},"tags":{"leisure":"park"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "7-ELEVEN 信義門市" {
		t.Fatalf("list = %+v", list)
	}
}

func TestParseRemark(t *testing.T) {
	if _, err := Parse([]byte(`{"elements":[],"remark":"runtime error: Query timed out"}`)); err == nil {
		t.Fatal("expected error")
	}
}
