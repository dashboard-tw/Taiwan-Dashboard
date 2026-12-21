// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"dashboard.tw/backend/internal/push"
)

type liveSender struct {
	soundSender
	live []push.LiveMessage
}

func (s *liveSender) SendLive(_ context.Context, m push.LiveMessage) error {
	s.live = append(s.live, m)
	return nil
}

func aps(t *testing.T, m push.LiveMessage) map[string]any {
	t.Helper()
	a, ok := m.Payload["aps"].(map[string]any)
	if !ok {
		t.Fatalf("payload = %v", m.Payload)
	}
	return a
}

func TestAppLiveActivity(t *testing.T) {
	e := newPushEnv(t)
	ios := &liveSender{}
	e.engine.APNs, e.engine.Limit = ios, rate.NewLimiter(rate.Inf, 1)
	ctx := context.Background()
	path := "/api/v1/app/push/live-activity"
	start := gin.H{"device_id": testDevice, "kind": "start", "token": "80a1b2c3d4e5f6a7"}

	if w := e.call(t, "POST", path, start); w.Code != 404 {
		t.Fatalf("unknown device = %d", w.Code)
	}
	dev := gin.H{"platform": "ios", "token": "a1b2c3d4e5f6a7b8", "county": "63000", "sandbox": true}
	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice, dev); w.Code != 200 {
		t.Fatalf("register = %d", w.Code)
	}
	for name, body := range map[string]gin.H{
		"bad kind":       {"device_id": testDevice, "kind": "stop", "token": "80a1b2c3d4e5f6a7"},
		"short token":    {"device_id": testDevice, "kind": "start", "token": "abc"},
		"no activity id": {"device_id": testDevice, "kind": "update", "token": "80a1b2c3d4e5f6a7", "outage_id": "taipei:A"},
	} {
		if w := e.call(t, "POST", path, body); w.Code != 400 {
			t.Errorf("%s = %d", name, w.Code)
		}
	}
	if w := e.call(t, "POST", path, start); w.Code != 204 {
		t.Fatalf("start token = %d %s", w.Code, w.Body.String())
	}

	if _, err := e.raw.Exec(`
		INSERT INTO data.water_outage (source, case_id, county_code, district, area, reason, starts_at, ends_at) VALUES
		('taipei', 'A', '63000', NULL, '臺北市大同區歸綏街126號至171號', '管線汰換', now() - interval '1 hour', now() + interval '5 hours'),
		('taipei', 'B', '63000', NULL, '臺北市中正區重慶北路一段', NULL, now() + interval '1 hour', now() + interval '6 hours'),
		('twc', 'C', '63000', '信義區', '信義區部分地區', '管線搶修', now() + interval '2 hours', now() + interval '7 hours'),
		('twc', 'D', '66000', '西屯區', '西屯區部分地區', '管線搶修', now() - interval '1 hour', now() + interval '3 hours'),
		('twc', 'E', '63000', '北投區', '北投區部分地區', NULL, now() + interval '1 day', now() + interval '2 days')`); err != nil {
		t.Fatal(err)
	}

	n, err := e.engine.RunLiveActivities(ctx)
	if err != nil || n != 2 || len(ios.live) != 2 {
		t.Fatalf("first run sent %d %v", n, err)
	}
	first := aps(t, ios.live[0])
	state, _ := first["content-state"].(push.OutageState)
	attrs, _ := first["attributes"].(map[string]string)
	alert, _ := first["alert"].(map[string]string)
	if first["event"] != "start" || first["attributes-type"] != "WaterOutageAttributes" || attrs["outage_id"] != "taipei:A" ||
		state.Area != "大同區部分地區" || state.Status != "outage" || state.Reason != "管線汰換" ||
		alert["title"] != "大同區停水" || !ios.live[0].Sandbox || ios.live[0].Token != "80a1b2c3d4e5f6a7" {
		t.Errorf("first start = %+v", first)
	}
	if s, _ := aps(t, ios.live[1])["content-state"].(push.OutageState); s.Status != "scheduled" || s.Area != "中正區部分地區" {
		t.Errorf("second start = %+v", s)
	}
	if n, _ := e.engine.RunLiveActivities(ctx); n != 0 {
		t.Errorf("second run sent %d", n)
	}

	upd := gin.H{"device_id": testDevice, "kind": "update", "activity_id": "act-1", "outage_id": "taipei:A", "token": "90f0e1d2c3b4a596"}
	if w := e.call(t, "POST", path, upd); w.Code != 204 {
		t.Fatalf("update token = %d", w.Code)
	}
	if _, err := e.raw.Exec(`UPDATE data.water_outage SET ends_at = ends_at + interval '2 hours' WHERE case_id = 'A'`); err != nil {
		t.Fatal(err)
	}
	ios.live = nil
	if n, _ := e.engine.RunLiveActivities(ctx); n != 1 || aps(t, ios.live[0])["event"] != "update" || ios.live[0].Token != "90f0e1d2c3b4a596" {
		t.Fatalf("update run sent %d: %+v", n, ios.live)
	}

	if _, err := e.raw.Exec(`UPDATE data.water_outage SET ends_at = now() - interval '1 minute' WHERE case_id = 'A'`); err != nil {
		t.Fatal(err)
	}
	ios.live = nil
	if n, _ := e.engine.RunLiveActivities(ctx); n != 2 {
		t.Fatalf("end run sent %d", n)
	}
	end := aps(t, ios.live[0])
	endState, _ := end["content-state"].(push.OutageState)
	if end["event"] != "end" || endState.Status != "restored" || end["dismissal-date"] == nil {
		t.Errorf("end = %+v", end)
	}
	if attrs, _ := aps(t, ios.live[1])["attributes"].(map[string]string); attrs["outage_id"] != "twc:C" {
		t.Errorf("the freed slot should start C, got %+v", aps(t, ios.live[1]))
	}
}

func TestOutageArea(t *testing.T) {
	for in, want := range map[[2]string]string{
		{"西屯區", "西屯區部分地區"}:              "西屯區部分地區",
		{"", "臺北市大同區歸綏街126號-171號"}:      "大同區部分地區",
		{"", "新北市中和區連城路"}:               "中和區部分地區",
		{"北區,中區", "北區"}:                 "北區部分地區",
		{"", "自來水公司第十二區管理處轄區內多處管線汰換工程"}: "自來水公司第十二區管理處轄區內多…",
	} {
		if got := push.OutageArea(in[0], in[1]); got != want {
			t.Errorf("OutageArea(%q, %q) = %q, want %q", in[0], in[1], got, want)
		}
	}
}
