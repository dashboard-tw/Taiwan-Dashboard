// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package osm

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func kind(t *testing.T, id string) Kind {
	t.Helper()
	k, ok := KindByID(id)
	if !ok {
		t.Fatalf("no kind %s", id)
	}
	return k
}

func TestParse(t *testing.T) {
	body, err := os.ReadFile("testdata/overpass.json")
	if err != nil {
		t.Fatal(err)
	}
	list, err := Parse(body, kind(t, "convenience"))
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Place{}
	for _, p := range list {
		byID[p.ID] = p
		if p.Name == "" || p.Category != "convenience" || p.Lat < 21.5 || p.Lng < 118 {
			t.Errorf("bad place %+v", p)
		}
	}
	if _, ok := byID["n1"]; ok {
		t.Error("place outside Taiwan was kept")
	}
	if p := byID["n270132703"]; p.Brand != "全聯福利中心" || p.Hours != "Mo-Su 07:00-22:00" {
		t.Errorf("place = %+v", p)
	}
}

func TestParseBranch(t *testing.T) {
	list, err := Parse([]byte(`{"elements":[{"type":"node","id":5,"lat":25,"lon":121.5,
		"tags":{"shop":"convenience","name":"7-ELEVEN","branch":"信義門市"}}]}`), kind(t, "convenience"))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "7-ELEVEN 信義門市" {
		t.Fatalf("list = %+v", list)
	}
}

func TestParseNeedName(t *testing.T) {
	body := []byte(`{"elements":[
{"type":"way","id":6,"center":{"lat":25,"lon":121.5},"tags":{"leisure":"park"}},
{"type":"way","id":7,"center":{"lat":25,"lon":121.5},"tags":{"leisure":"park","name":"大安森林公園"}}]}`)
	list, err := Parse(body, kind(t, "park"))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "w7" {
		t.Fatalf("list = %+v", list)
	}
}

func TestParseFallbackName(t *testing.T) {
	body := []byte(`{"elements":[
{"type":"node","id":15,"lat":25.04,"lon":121.5,"tags":{"amenity":"atm","operator":"中華郵政"}},
{"type":"node","id":16,"lat":25.04,"lon":121.5,"tags":{"amenity":"atm"}}]}`)
	list, err := Parse(body, kind(t, "atm"))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Name != "中華郵政" || list[0].Brand != "中華郵政" || list[1].Name != "ATM" {
		t.Fatalf("list = %+v", list)
	}
}

func TestParseRemark(t *testing.T) {
	if _, err := Parse([]byte(`{"elements":[],"remark":"runtime error: Query timed out"}`), Kinds[0]); err == nil {
		t.Fatal("expected error")
	}
}

func TestKinds(t *testing.T) {
	seen := map[string]bool{}
	for _, k := range Kinds {
		if seen[k.ID] || k.Name == "" || !strings.HasPrefix(k.Filter, "[") {
			t.Errorf("bad kind %+v", k)
		}
		seen[k.ID] = true
		if q := k.Query(); !strings.Contains(q, "nwr"+k.Filter+"(area.tw)") {
			t.Errorf("query = %s", q)
		}
	}
}

func TestWaitTurnKeepsGap(t *testing.T) {
	old := Gap
	Gap = 80 * time.Millisecond
	defer func() { Gap = old }()
	ctx := context.Background()
	done, err := waitTurn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	done()
	start := time.Now()
	done, err = waitTurn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	done()
	if time.Since(start) < 70*time.Millisecond {
		t.Fatal("second request did not wait")
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := waitTurn(cctx); err == nil {
		t.Fatal("expected context error")
	}
}
