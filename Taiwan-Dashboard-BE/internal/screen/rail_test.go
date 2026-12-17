// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen_test

import (
	"context"
	"testing"

	"dashboard.tw/backend/internal/screen"
)

func TestClassifyRailAlert(t *testing.T) {
	cases := []struct {
		title, desc, summary, severity string
	}{
		{"電力設備故障", "大武 <--> 瀧溪 : 受大武=瀧溪間電力設備故障影響，目前該區間路線暫時不通，上、下行列車均有延誤，敬請見諒!", "路線不通", "major"},
		{"死傷事故", "隆田 <--> 善化 : 受隆田=善化間死傷事故影響，臺鐵自23:03起隆田站至善化站間路線不通，南下/北上列車有延誤情形，敬請見諒！", "路線不通", "major"},
		{"新市站電車線脫落", "善化 <--> 永康 : 受新市站發生電車線脫落，目前善化=永康間採單線雙向行駛，列車稍有延誤，敬請見諒！", "單線雙向行車", "caution"},
		{"死傷事故", "富岡 <--> 楊梅 : 受死傷事故影響，臺鐵公司自13:57起，富岡=楊梅間以東正線單線雙向行車，上、下行列車均有延誤，敬請見諒", "單線雙向行車", "caution"},
		{"颱風期間列車運行資訊", "八斗子 <--> 菁桐 : 今(24)日平溪線、深澳線全區間停駛，俟路線巡查完畢後恢復正常行駛。", "停駛", "major"},
		{"颱風期間列車運行資訊", "枋寮 <--> 臺東 : 正常行駛。", "正常行駛", "caution"},
		{"外物入侵", "枋寮 <--> 加祿 : 受公路車輛侵入路線影響，臺鐵自18:56起，枋寮=加祿間路線恢復行駛。", "已恢復行駛", "caution"},
		{"颱風期間列車運行資訊", "北新竹 <--> 內灣 : 因受颱風影響路樹傾倒，俟路線巡查完畢後恢復正常行駛。", "颱風期間列車運行資訊", "caution"},
		{"高鐵列車因設備檢修造成部分班次調整說明", "", "營運異動", "caution"},
	}
	for _, c := range cases {
		s, sev := screen.ClassifyRailAlert(c.title, c.desc)
		if s != c.summary || sev != c.severity {
			t.Errorf("%s: got %s %s, want %s %s", c.desc, s, sev, c.summary, c.severity)
		}
	}
}

func TestRailAlerts(t *testing.T) {
	database, svc, _ := setup(t)
	if _, err := database.Exec(`
		INSERT INTO data.rail_alert (operator, alert_id, title, description, reason, status, level, lines, stations,
			starts_at, ends_at, published_at, first_seen_at, last_seen_at)
		VALUES
		('TRA', 'a1', '新市站電車線脫落', '善化 <--> 永康 : 目前善化=永康間採單線雙向行駛', '新市站電車線脫落', 2, 3,
			'{西部幹線}', '{善化,永康}', now(), now() + interval '1 day', now(), now(), now()),
		('TRA', 'a2', '電力設備故障', '大武 <--> 瀧溪 : 目前該區間路線暫時不通', '電力設備故障', 2, 3,
			'{南迴線}', '{大武,瀧溪}', now(), NULL, now() - interval '1 hour', now(), now()),
		('THSR', 'b1', '設備檢查', '臺中 : 列車延誤', NULL, 2, 3,
			'{}', '{臺中}', now(), NULL, now() - interval '2 hour', now(), now()),
		('TRA', 'old', '死傷事故', '隆田 <--> 善化 : 路線不通', NULL, 2, 3,
			'{西部幹線}', '{隆田,善化}', now() - interval '2 day', now() - interval '1 day', now() - interval '2 day',
			now() - interval '2 day', now() - interval '1 day')`); err != nil {
		t.Fatal(err)
	}
	list, err := svc.RailAlerts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("got %d alerts, want 3 active", len(list))
	}
	first := list[0]
	if first.ID != "TRA:a2" || first.Operator != "臺鐵" || first.Severity != "major" || first.Summary != "路線不通" ||
		first.Line == nil || *first.Line != "南迴線" || first.Section == nil || *first.Section != "大武至瀧溪" {
		t.Errorf("first alert = %+v", first)
	}
	if list[1].ID != "TRA:a1" || list[1].Summary != "單線雙向行車" || list[1].Severity != "caution" {
		t.Errorf("second alert = %+v", list[1])
	}
	hsr := list[2]
	if hsr.Operator != "高鐵" || hsr.Line != nil || hsr.Section == nil || *hsr.Section != "臺中" || hsr.Summary != "列車延誤" {
		t.Errorf("hsr alert = %+v", hsr)
	}
}
