// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/push"
)

type digestSource struct {
	rows map[string]component.Rows
	temp float64
}

func (s digestSource) Rows(_ context.Context, slug string) (component.Rows, push.Meta, error) {
	r, ok := s.rows[slug]
	if !ok {
		return component.Rows{}, push.Meta{}, errors.New("no data")
	}
	return r, push.Meta{Counties: map[string]string{"66000": "臺中市", "63000": "臺北市"}}, nil
}

func (s digestSource) NowWeather(context.Context, string) (push.NowWeather, error) {
	return push.NowWeather{Temp: &s.temp, Wx: "多雲"}, nil
}

func byCounty(v float64) component.Rows {
	return component.Rows{Columns: []string{"county_code", "data"}, Values: [][]any{{"63000", 30.0}, {"66000", v}}}
}

func TestAppPushDigest(t *testing.T) {
	e := newPushEnv(t)
	ios := &soundSender{}
	e.engine.APNs, e.engine.Limit = ios, rate.NewLimiter(rate.Inf, 1)
	e.engine.Source = digestSource{temp: 18.2, rows: map[string]component.Rows{
		"aqi-by-county": byCounty(49), "reservoir-by-county": byCounty(99.7), "county-forecast": byCounty(24),
	}}
	path := "/api/v1/app/push/digest"

	if w := e.call(t, "GET", path+"?device_id="+testDevice, nil); w.Code != 404 {
		t.Fatalf("unknown device = %d %s", w.Code, w.Body.String())
	}
	dev := gin.H{"platform": "ios", "token": "a1b2c3d4e5f6a7b8", "county": "66000"}
	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice, dev); w.Code != 200 {
		t.Fatalf("register = %d", w.Code)
	}
	var got struct{ Data push.Digest }
	w := e.call(t, "GET", path+"?device_id="+testDevice, nil)
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Data.Enabled || got.Data.Time != "07:30" || got.Data.Slugs == nil {
		t.Fatalf("default = %d %s", w.Code, w.Body.String())
	}
	for name, body := range map[string]gin.H{
		"quarter hour": {"device_id": testDevice, "enabled": true, "time": "07:15", "slugs": []string{"aqi-by-county"}},
		"bad hour":     {"device_id": testDevice, "enabled": true, "time": "24:00", "slugs": []string{"aqi-by-county"}},
		"six slugs": {"device_id": testDevice, "enabled": true, "time": "07:30", "slugs": []string{"aqi-by-county", "county-forecast",
			"reservoir-by-county", "power-load-today", "rail-alert-list", "water-outage-by-county"}},
		"unknown slug": {"device_id": testDevice, "enabled": true, "time": "07:30", "slugs": []string{"pm25-by-county"}},
		"bad device":   {"device_id": "nope", "enabled": true, "time": "07:30", "slugs": []string{"aqi-by-county"}},
	} {
		if w := e.call(t, "PUT", path, body); w.Code != 400 {
			t.Errorf("%s = %d %s", name, w.Code, w.Body.String())
		}
	}
	w = e.call(t, "PUT", path, gin.H{"device_id": testDevice, "enabled": true, "time": "07:30",
		"slugs": []string{"county-forecast", "aqi-by-county", "rail-alert-list", "reservoir-by-county"}})
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || !got.Data.Enabled || len(got.Data.Slugs) != 4 {
		t.Fatalf("save = %d %s", w.Code, w.Body.String())
	}

	taipei := time.FixedZone("Asia/Taipei", 8*3600)
	e.engine.Now = func() time.Time { return time.Date(2026, 12, 22, 7, 10, 0, 0, taipei) }
	if n, err := e.engine.RunDigest(context.Background()); err != nil || n != 0 {
		t.Fatalf("before the slot: %d %v", n, err)
	}
	e.engine.Now = func() time.Time { return time.Date(2026, 12, 22, 7, 40, 0, 0, taipei) }
	if n, err := e.engine.RunDigest(context.Background()); err != nil || n != 1 {
		t.Fatalf("in the slot: %d %v", n, err)
	}
	if n, _ := e.engine.RunDigest(context.Background()); n != 0 {
		t.Errorf("second run queued %d", n)
	}
	for {
		worked, err := e.engine.SendNext(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !worked {
			break
		}
	}
	if len(ios.sent) != 1 {
		t.Fatalf("sent %d", len(ios.sent))
	}
	m := ios.sent[0]
	if m.Title != "臺中市早安" || m.Body != "現在 18 度，多雲。空氣品質 49，良好。水庫蓄水 99.7%。" || m.TemplateKey != "digest" {
		t.Errorf("message = %+v", m)
	}

	e.engine.Source = digestSource{rows: map[string]component.Rows{}}
	e.engine.Now = func() time.Time { return time.Date(2026, 12, 23, 7, 30, 0, 0, taipei) }
	w = e.call(t, "PUT", path, gin.H{"device_id": testDevice, "enabled": true, "time": "07:30", "slugs": []string{"aqi-by-county"}})
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	if n, err := e.engine.RunDigest(context.Background()); err != nil || n != 0 {
		t.Errorf("nothing to say must not send: %d %v", n, err)
	}
}
