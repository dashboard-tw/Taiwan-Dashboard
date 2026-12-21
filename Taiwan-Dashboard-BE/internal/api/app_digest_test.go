// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/push"
)

type digestSource struct {
	aqi     bool
	weather bool
}

func (s digestSource) Rows(_ context.Context, slug string) (component.Rows, push.Meta, error) {
	if slug != "aqi-by-county" || !s.aqi {
		return component.Rows{}, push.Meta{}, errors.New("no data")
	}
	return component.Rows{Columns: []string{"county_code", "data"}, Values: [][]any{{"63000", 80.0}, {"66000", 49.4}}},
		push.Meta{Counties: map[string]string{"66000": "臺中市", "63000": "臺北市"}}, nil
}

func (s digestSource) TodayWeather(context.Context, string) (push.TodayWeather, error) {
	if !s.weather {
		return push.TodayWeather{}, errors.New("no data")
	}
	lo, hi, pop, uv := 18, 25, 20, 4
	return push.TodayWeather{MinT: &lo, MaxT: &hi, Wx: "多雲", Pop: &pop, UVI: &uv}, nil
}

func TestAppPushDigest(t *testing.T) {
	e := newPushEnv(t)
	ios := &soundSender{}
	e.engine.APNs, e.engine.Limit = ios, rate.NewLimiter(rate.Inf, 1)
	e.engine.Source = digestSource{aqi: true, weather: true}
	ctx := context.Background()

	var opts struct {
		Data struct {
			Items []push.DigestItem
			Times []string
		}
	}
	w := e.call(t, "GET", "/api/v1/notifications/digest", nil)
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &opts) != nil || len(opts.Data.Items) != 5 ||
		opts.Data.Items[0].Key != "temp" || opts.Data.Items[4].Name != "紫外線" ||
		len(opts.Data.Times) != 11 || opts.Data.Times[0] != "05:00" || opts.Data.Times[10] != "10:00" {
		t.Fatalf("options = %d %s", w.Code, w.Body.String())
	}

	path := "/api/v1/devices/" + testDevice + "/digest"
	all := gin.H{"enabled": true, "time": "07:00", "items": []string{"temp", "weather", "rain", "aqi", "uv"}}
	w = e.call(t, "PUT", path, all)
	if w.Code != 404 || !strings.Contains(w.Body.String(), "device_not_found") {
		t.Fatalf("unknown device = %d %s", w.Code, w.Body.String())
	}
	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice, gin.H{"platform": "ios", "token": "a1b2c3d4e5f6a7b8", "county": "66000"}); w.Code != 200 {
		t.Fatalf("register = %d", w.Code)
	}
	for name, body := range map[string]gin.H{
		"too late":     {"enabled": true, "time": "10:30", "items": []string{"temp"}},
		"quarter":      {"enabled": true, "time": "07:15", "items": []string{"temp"}},
		"no items":     {"enabled": true, "time": "07:00", "items": []string{}},
		"unknown item": {"enabled": true, "time": "07:00", "items": []string{"reservoir"}},
	} {
		if w := e.call(t, "PUT", path, body); w.Code != 400 {
			t.Errorf("%s = %d %s", name, w.Code, w.Body.String())
		}
	}
	if w := e.call(t, "PUT", path, all); w.Code != 200 {
		t.Fatalf("save = %d %s", w.Code, w.Body.String())
	}

	taipei := time.FixedZone("Asia/Taipei", 8*3600)
	at := func(h, m int) { e.engine.Now = func() time.Time { return time.Date(2026, 12, 22, h, m, 0, 0, taipei) } }
	at(6, 50)
	if n, _ := e.engine.RunDigest(ctx); n != 0 {
		t.Fatalf("before the slot queued %d", n)
	}
	at(7, 5)
	if n, err := e.engine.RunDigest(ctx); err != nil || n != 1 {
		t.Fatalf("in the slot: %d %v", n, err)
	}
	if n, _ := e.engine.RunDigest(ctx); n != 0 {
		t.Errorf("second run queued %d", n)
	}
	for {
		worked, err := e.engine.SendNext(ctx)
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
	if m.Title != "臺中市早安" || m.Body != "今天 18 到 25 度，多雲。降雨機率 20%。空氣品質良好。紫外線中量。" || m.TemplateKey != "digest" {
		t.Errorf("message = %+v", m)
	}

	e.engine.Source = digestSource{}
	at(7, 0)
	e.engine.Now = func() time.Time { return time.Date(2026, 12, 23, 7, 0, 0, 0, taipei) }
	if n, err := e.engine.RunDigest(ctx); err != nil || n != 0 {
		t.Errorf("nothing to say must not send: %d %v", n, err)
	}

	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice, gin.H{"platform": "ios", "token": "a1b2c3d4e5f6a7b8"}); w.Code != 200 {
		t.Fatal(w.Code)
	}
	e.engine.Source = digestSource{aqi: true, weather: true}
	e.engine.Now = func() time.Time { return time.Date(2026, 12, 24, 7, 0, 0, 0, taipei) }
	if n, _ := e.engine.RunDigest(ctx); n != 0 {
		t.Errorf("a device without a county got %d", n)
	}

	if w := e.call(t, "DELETE", "/api/v1/devices/"+testDevice, nil); w.Code >= 300 {
		t.Fatal(w.Code)
	}
	var left int
	if err := e.raw.QueryRow(`SELECT count(*) FROM app.push_digest`).Scan(&left); err != nil || left != 0 {
		t.Errorf("digest rows after delete = %d %v", left, err)
	}
}
