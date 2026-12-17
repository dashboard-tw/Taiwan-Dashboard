// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"dashboard.tw/backend/internal/component"
)

func f(v float64) *float64 { return &v }

func validTemplate() Template {
	return Template{Key: "aqi-high", Name: "空氣品質不良", Component: "aqi-by-county", Dataset: "aqi",
		Trigger: TriggerThreshold, Scope: ScopeCounty, Direction: DirectionUp, Threshold: f(100),
		ThresholdMin: f(50), ThresholdMax: f(200), CustomThreshold: true, CooldownMinutes: 180,
		Title: "{county}空氣品質變差", Body: "{county}的 AQI 是 {value}"}
}

func TestTemplateValidate(t *testing.T) {
	if err := validTemplate().Validate(); err != nil {
		t.Fatalf("valid template: %v", err)
	}
	for name, mod := range map[string]func(*Template){
		"bad key":          func(t *Template) { t.Key = "AQI" },
		"no direction":     func(t *Template) { t.Direction = "" },
		"no threshold":     func(t *Template) { t.Threshold = nil },
		"default outside":  func(t *Template) { t.Threshold = f(300) },
		"government words": func(t *Template) { t.Title = "國家級警報：{county}" },
		"emergency words":  func(t *Template) { t.Body = "緊急警報 {county}" },
		"semicolon":        func(t *Template) { t.Body = "{county}；請注意" },
		"brackets":         func(t *Template) { t.Body = "{county}（AQI）" },
		"unknown variable": func(t *Template) { t.Body = "{place} 變差" },
		"bad trigger":      func(t *Template) { t.Trigger = "sometimes" },
		"bad scope":        func(t *Template) { t.Scope = "town" },
		"long cooldown":    func(t *Template) { t.CooldownMinutes = 20000 },
	} {
		tmpl := validTemplate()
		mod(&tmpl)
		if err := tmpl.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	n := Template{Trigger: TriggerNewItem, Threshold: f(1), Direction: DirectionUp, CustomThreshold: true}
	n.Normalize()
	if n.Threshold != nil || n.Direction != "" || n.CustomThreshold {
		t.Error("normalize kept threshold fields on a new_item template")
	}
}

func TestAllowsThreshold(t *testing.T) {
	tmpl := validTemplate()
	for v, want := range map[float64]bool{49: false, 50: true, 150: true, 200: true, 201: false} {
		if got := tmpl.AllowsThreshold(v); got != want {
			t.Errorf("AllowsThreshold(%v) = %v", v, got)
		}
	}
	tmpl.CustomThreshold = false
	if tmpl.AllowsThreshold(100) {
		t.Error("custom thresholds are off")
	}
}

func TestRender(t *testing.T) {
	got := Render("{county}發布{title}，{value}{unit}", Vars{County: "臺北市", Value: f(12.345), Unit: "毫米", Title: "大雨特報"}, 1)
	if got != "臺北市發布大雨特報，12.3毫米" {
		t.Errorf("render = %q", got)
	}
	if got := Render("{value}", Vars{}, 0); got != "" {
		t.Errorf("missing value = %q", got)
	}
}

func byCounty(vals map[string]float64) component.Rows {
	r := component.Rows{Columns: []string{"county_code", "data"}}
	for k, v := range vals {
		r.Values = append(r.Values, []any{k, v})
	}
	return r
}

var now = time.Date(2026, 12, 17, 6, 0, 0, 0, time.UTC)

func TestDetectFirstRunOnlyRecords(t *testing.T) {
	for _, trig := range []string{TriggerThreshold, TriggerChange, TriggerNewItem} {
		tmpl := validTemplate()
		tmpl.Trigger = trig
		events, next, err := Detect(tmpl, nil, byCounty(map[string]float64{"63000": 150}), now)
		if err != nil || len(events) != 0 {
			t.Errorf("%s first run: %v %v", trig, events, err)
		}
		if trig != TriggerNewItem && next.Values["63000"] != 150 {
			t.Errorf("%s snapshot = %+v", trig, next)
		}
	}
}

func TestDetectThreshold(t *testing.T) {
	tmpl := validTemplate()
	prev := &Snapshot{Values: map[string]float64{"63000": 80, "64000": 120, "65000": 90}}
	events, _, err := Detect(tmpl, prev, byCounty(map[string]float64{"63000": 110, "64000": 110, "65000": 90, "66000": 300}), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].County != "63000" || *events[0].Prev != 80 || *events[0].Value != 110 {
		t.Fatalf("events = %+v", events)
	}
	tmpl.Direction = DirectionDown
	events, _, _ = Detect(tmpl, prev, byCounty(map[string]float64{"63000": 110, "64000": 110}), now)
	if len(events) != 1 || events[0].County != "64000" {
		t.Fatalf("down events = %+v", events)
	}
	if !Crosses(DirectionUp, 80, 100, 100) || Crosses(DirectionUp, 100, 120, 100) || !Crosses(DirectionDown, 31, 30, 30) || Crosses(DirectionDown, 29, 20, 30) {
		t.Error("Crosses is wrong")
	}
}

func TestDetectChange(t *testing.T) {
	tmpl := validTemplate()
	tmpl.Trigger = TriggerChange
	prev := &Snapshot{Values: map[string]float64{"63000": 0, "64000": 2}}
	events, _, _ := Detect(tmpl, prev, byCounty(map[string]float64{"63000": 1, "64000": 0}), now)
	if len(events) != 1 || events[0].County != "63000" {
		t.Fatalf("events = %+v", events)
	}
	tmpl.Scope = ScopeNational
	r := component.Rows{Columns: []string{"x_axis", "data"}, Values: [][]any{{"a", 1.0}, {"b", 3.0}}}
	events, next, _ := Detect(tmpl, &Snapshot{Values: map[string]float64{"": 2}}, r, now)
	if len(events) != 1 || events[0].County != "" || next.Values[""] != 3 {
		t.Fatalf("national = %+v %+v", events, next)
	}
}

func TestDetectNewItem(t *testing.T) {
	tmpl := validTemplate()
	tmpl.Trigger, tmpl.Scope = TriggerNewItem, ScopeCounty
	rows := component.Rows{Columns: []string{"id", "title", "county_code"}, Values: [][]any{
		{"a1", "大安區停水", "63000"}, {"b2", "板橋區停水", "65000"},
	}}
	_, snap, _ := Detect(tmpl, nil, rows, now)
	rows.Values = append(rows.Values, []any{"c3", "中正區停水", "63000"})
	events, next, err := Detect(tmpl, &snap, rows, now)
	if err != nil || len(events) != 1 || events[0].Title != "中正區停水" || events[0].County != "63000" || events[0].Key != "aqi-high:63000:c3" {
		t.Fatalf("events = %+v %v", events, err)
	}
	if len(next.Items) != 3 {
		t.Errorf("snapshot = %+v", next)
	}
	tmpl.Scope = ScopeNational
	events, _, _ = Detect(tmpl, &snap, rows, now)
	if len(events) != 1 || events[0].County != "" {
		t.Errorf("national new item = %+v", events)
	}
	if _, _, err := Detect(tmpl, nil, component.Rows{Columns: []string{"title"}}, now); err != nil {
		t.Errorf("rows without id: %v", err)
	}
	tmpl.Scope = ScopeCounty
	if _, _, err := Detect(tmpl, nil, component.Rows{Columns: []string{"title"}}, now); err == nil {
		t.Error("county scope without county column")
	}
}

func testKey(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKCS8PrivateKey(k)
	return k, string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func TestParseP8(t *testing.T) {
	_, p := testKey(t)
	if _, err := ParseP8(p); err != nil {
		t.Fatalf("pem: %v", err)
	}
	if _, err := ParseP8(base64.StdEncoding.EncodeToString([]byte(p))); err != nil {
		t.Fatalf("base64: %v", err)
	}
	if _, err := ParseP8("nope"); err == nil {
		t.Error("garbage accepted")
	}
}

func TestAPNs(t *testing.T) {
	var got struct {
		path   string
		header http.Header
		body   map[string]any
	}
	status, reason := 200, ""
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.path, got.header = r.URL.Path, r.Header.Clone()
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got.body)
		w.WriteHeader(status)
		if reason != "" {
			_, _ = w.Write([]byte(`{"reason":"` + reason + `"}`))
		}
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	key, _ := testKey(t)
	a := &APNs{KeyID: "KEY1234567", TeamID: "TEAM123456", Topic: "tw.dashboard.app", Key: key, Client: srv.Client(), BaseURL: srv.URL}
	m := Message{Token: "abcdef0123456789", Title: "臺北市發布大雨特報", Body: "請留意", TemplateKey: "weather-warning",
		EventKey: "weather-warning:63000:" + strings.Repeat("x", 80)}
	m.Component, m.County = "weather-warnings", "63000"
	if err := a.Send(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	if got.body["template"] != "weather-warning" || got.body["component"] != "weather-warnings" || got.body["county"] != "63000" {
		t.Errorf("custom keys = %v", got.body)
	}
	m.County, got.body = "", nil
	if err := a.Send(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	if _, ok := got.body["county"]; ok || got.body["component"] != "weather-warnings" {
		t.Errorf("national payload = %v", got.body)
	}
	aps := got.body["aps"].(map[string]any)
	switch {
	case got.path != "/3/device/abcdef0123456789":
		t.Errorf("path = %s", got.path)
	case aps["interruption-level"] != "active", aps["sound"] != "default", aps["thread-id"] != "weather-warning":
		t.Errorf("aps = %v", aps)
	case got.header.Get("apns-topic") != "tw.dashboard.app", got.header.Get("apns-push-type") != "alert":
		t.Errorf("headers = %v", got.header)
	case len(got.header.Get("apns-collapse-id")) > 64 || got.header.Get("apns-collapse-id") == "":
		t.Errorf("collapse id = %q", got.header.Get("apns-collapse-id"))
	case !strings.HasPrefix(got.header.Get("authorization"), "bearer ey"):
		t.Error("no provider token")
	}
	m.Sound = "dtw-chord-glow.wav"
	if err := a.Send(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	if aps := got.body["aps"].(map[string]any); aps["sound"] != "dtw-chord-glow.wav" {
		t.Errorf("sound = %v", aps["sound"])
	}
	m.Sound = ""
	status, reason = 410, "Unregistered"
	if err := a.Send(context.Background(), m); !errors.Is(err, ErrUnregistered) {
		t.Errorf("410 = %v", err)
	}
	status, reason = 400, "BadDeviceToken"
	if err := a.Send(context.Background(), m); !errors.Is(err, ErrUnregistered) {
		t.Errorf("bad token = %v", err)
	}
	status, reason = 429, "TooManyRequests"
	var retry *RetryError
	if err := a.Send(context.Background(), m); !errors.As(err, &retry) {
		t.Errorf("429 = %v", err)
	}
	status, reason = 400, "PayloadTooLarge"
	if err := a.Send(context.Background(), m); err == nil || errors.As(err, &retry) || errors.Is(err, ErrUnregistered) {
		t.Errorf("permanent = %v", err)
	}
	var none *APNs
	if err := none.Send(context.Background(), m); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("nil sender = %v", err)
	}
}

func TestFCM(t *testing.T) {
	status, body := 200, `{}`
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" || r.URL.Path != "/v1/projects/demo/messages:send" {
			w.WriteHeader(401)
			return
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	fc := &FCM{ProjectID: "demo", Tokens: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token", TokenType: "Bearer"}),
		Client: srv.Client(), BaseURL: srv.URL}
	m := Message{Token: "fcm-token-123", Title: "t", Body: "b", TemplateKey: "weather-warning", EventKey: "k",
		Component: "weather-warnings", County: "63000"}
	if err := fc.Send(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	msg := got["message"].(map[string]any)
	data := msg["data"].(map[string]any)
	if data["template"] != "weather-warning" || data["component"] != "weather-warnings" || data["county"] != "63000" {
		t.Errorf("data = %v", data)
	}
	m.County, got = "", nil
	if err := fc.Send(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["message"].(map[string]any)["data"].(map[string]any)["county"]; ok {
		t.Error("national FCM message has county")
	}
	if msg["token"] != "fcm-token-123" || msg["notification"].(map[string]any)["title"] != "t" {
		t.Errorf("message = %v", msg)
	}
	status, body = 404, `{"error":{"status":"NOT_FOUND","details":[{"errorCode":"UNREGISTERED"}]}}`
	if err := fc.Send(context.Background(), m); !errors.Is(err, ErrUnregistered) {
		t.Errorf("unregistered = %v", err)
	}
	status, body = 503, `{"error":{"status":"UNAVAILABLE"}}`
	var retry *RetryError
	if err := fc.Send(context.Background(), m); !errors.As(err, &retry) {
		t.Errorf("503 = %v", err)
	}
	if _, err := NewFCM(context.Background(), `{"project_id":"p"}`, http.DefaultClient); err == nil {
		t.Error("incomplete credentials accepted")
	}
}
