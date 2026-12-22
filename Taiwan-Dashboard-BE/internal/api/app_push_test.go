// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/db"
	"dashboard.tw/backend/internal/push"
	"dashboard.tw/backend/internal/testdb"
)

type pushEnv struct {
	appEnv
	engine *push.Engine
	token  string
	raw    *sql.DB
}

func newPushEnv(t *testing.T) pushEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	raw := testdb.New(t)
	testdb.Component(t, raw, "weather-warnings", "published")
	testdb.Component(t, raw, "old-chart", "draft")
	app := testdb.App(t, raw)
	access := &AppAccess{Secret: bytes.Repeat([]byte{7}, 32), DevSecret: strings.Repeat("d", 40), DB: app}
	engine := &push.Engine{DB: app}
	r := NewRouter(Deps{DB: fakePinger{}, Auth: AuthDeps{Store: &auth.Store{DB: app}, Providers: auth.Providers(false, false)},
		AppAccess: access, AppPush: &AppPush{Engine: engine, DB: app}})
	env := pushEnv{appEnv: appEnv{r: r, access: access}, engine: engine, raw: raw}
	w := env.do(t, "POST", "/api/v1/app/dev-token", nil, map[string]string{"X-App-Dev-Secret": access.DevSecret})
	var tok struct{ Token string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &tok) != nil {
		t.Fatalf("dev token = %d", w.Code)
	}
	env.token = tok.Token
	tmpl := push.Template{Key: "weather-warning", Name: "天氣警特報", Description: "縣市發布警特報時通知你",
		Component: "weather-warnings", Dataset: "cwa_warning", Trigger: push.TriggerChange, Scope: push.ScopeCounty,
		CooldownMinutes: 60, Title: "{county}發布天氣警特報", Body: "{county}目前有 {value} 則警特報", Enabled: true}
	if err := engine.SaveTemplate(context.Background(), &tmpl); err != nil {
		t.Fatal(err)
	}
	return env
}

func (e pushEnv) call(t *testing.T, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return e.do(t, method, path, body, map[string]string{appTokenHeader: e.token})
}

const testDevice = "0f8fad5b-d9cb-469f-a165-70867728950e"

func TestAppPushNeedsToken(t *testing.T) {
	e := newPushEnv(t)
	for _, p := range []struct{ m, path string }{
		{"GET", "/api/v1/notifications/catalog"}, {"PUT", "/api/v1/devices/" + testDevice},
		{"PUT", "/api/v1/devices/" + testDevice + "/subscriptions"}, {"DELETE", "/api/v1/devices/" + testDevice},
		{"POST", "/api/v1/diagnostics"}, {"GET", "/api/v1/notifications/weather-change?county=66000"},
	} {
		if w := e.do(t, p.m, p.path, nil, nil); w.Code != 401 {
			t.Errorf("%s %s without token = %d", p.m, p.path, w.Code)
		}
		if w := e.do(t, p.m, p.path, nil, map[string]string{appTokenHeader: "forged"}); w.Code != 401 {
			t.Errorf("%s %s forged = %d", p.m, p.path, w.Code)
		}
	}
}

func TestAppPushFlow(t *testing.T) {
	e := newPushEnv(t)
	w := e.call(t, "GET", "/api/v1/notifications/catalog", nil)
	var cat struct{ Data []push.CatalogEntry }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &cat) != nil || len(cat.Data) != 2 || cat.Data[0].Key != "weather-change" ||
		cat.Data[1].Key != "weather-warning" || cat.Data[1].Component != "weather-warnings" {
		t.Fatalf("catalog = %d %s", w.Code, w.Body.String())
	}
	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice+"/subscriptions", gin.H{"subscriptions": []gin.H{{"key": "weather-warning"}}}); w.Code != 404 {
		t.Errorf("subscribe before register = %d", w.Code)
	}
	dev := gin.H{"platform": "ios", "token": "a1b2c3d4e5f6a7b8", "app_version": "1.0 (3)", "locale": "zh-Hant-TW", "county": "63000", "sandbox": true}
	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice, dev); w.Code != 200 {
		t.Fatalf("register = %d %s", w.Code, w.Body.String())
	}
	for name, bad := range map[string]gin.H{
		"platform": {"platform": "windows", "token": "a1b2c3d4e5f6a7b8"},
		"token":    {"platform": "ios", "token": "bad token!"},
		"county":   {"platform": "ios", "token": "a1b2c3d4e5f6a7b8", "county": "taipei"},
	} {
		if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice, bad); w.Code != 400 {
			t.Errorf("bad %s = %d", name, w.Code)
		}
	}
	if w := e.call(t, "PUT", "/api/v1/devices/not-a-uuid", dev); w.Code != 400 {
		t.Errorf("bad id = %d", w.Code)
	}
	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice+"/subscriptions", gin.H{"subscriptions": []gin.H{{"key": "weather-warning", "threshold": 3}}}); w.Code != 400 {
		t.Errorf("threshold on a template without custom thresholds = %d", w.Code)
	}
	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice+"/subscriptions", gin.H{"subscriptions": []gin.H{{"key": "weather-warning"}}}); w.Code != 200 {
		t.Fatalf("subscribe = %d %s", w.Code, w.Body.String())
	}
	count := func(q string) int {
		var n int
		_ = db.AsSystem(context.Background(), e.engine.DB, func(tx *sql.Tx) error { return tx.QueryRow(q).Scan(&n) })
		return n
	}
	if count(`SELECT count(*) FROM app.push_subscription`) != 1 || count(`SELECT count(*) FROM app.push_device WHERE sandbox`) != 1 {
		t.Error("device or subscription not stored")
	}
	if w := e.call(t, "DELETE", "/api/v1/devices/"+testDevice, nil); w.Code != 204 {
		t.Errorf("delete = %d", w.Code)
	}
	if count(`SELECT count(*) FROM app.push_device`) != 0 || count(`SELECT count(*) FROM app.push_subscription`) != 0 {
		t.Error("delete left data behind")
	}
}

func TestDiagnostics(t *testing.T) {
	e := newPushEnv(t)
	report := gin.H{"kind": "diagnostic", "app_version": "1.0 (3)", "os_version": "iOS 27.1", "device_model": "iPhone18,1",
		"payload": gin.H{"crashDiagnostics": []gin.H{{}, {}}, "hangDiagnostics": []gin.H{{}}}}
	if w := e.call(t, "POST", "/api/v1/diagnostics", report); w.Code != 204 {
		t.Fatalf("plain = %d %s", w.Code, w.Body.String())
	}
	var gz bytes.Buffer
	z := gzip.NewWriter(&gz)
	_ = json.NewEncoder(z).Encode(report)
	_ = z.Close()
	req := httptest.NewRequest("POST", "/api/v1/diagnostics", &gz)
	req.Header.Set("Content-Encoding", "gzip")
	req.Header.Set(appTokenHeader, e.token)
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	if w.Code != 204 {
		t.Fatalf("gzip = %d %s", w.Code, w.Body.String())
	}
	var crashes, hangs int
	_ = db.AsSystem(context.Background(), e.engine.DB, func(tx *sql.Tx) error {
		return tx.QueryRow(`SELECT sum(crashes), sum(hangs) FROM app.app_diagnostic`).Scan(&crashes, &hangs)
	})
	if crashes != 4 || hangs != 2 {
		t.Errorf("crashes = %d, hangs = %d", crashes, hangs)
	}
	bad := gin.H{"kind": "other", "app_version": "1", "os_version": "1", "device_model": "x", "payload": gin.H{}}
	if w := e.call(t, "POST", "/api/v1/diagnostics", bad); w.Code != 400 {
		t.Errorf("bad kind = %d", w.Code)
	}
	big := gin.H{"kind": "metric", "app_version": "1", "os_version": "1", "device_model": "x", "payload": gin.H{"x": strings.Repeat("a", 1<<20)}}
	if w := e.call(t, "POST", "/api/v1/diagnostics", big); w.Code != 413 {
		t.Errorf("too large = %d", w.Code)
	}
	for i := 2; i < diagnosticsPerDay; i++ {
		e.call(t, "POST", "/api/v1/diagnostics", report)
	}
	if w := e.call(t, "POST", "/api/v1/diagnostics", report); w.Code != 429 {
		t.Errorf("over daily limit = %d", w.Code)
	}
}

type soundSender struct{ sent []push.Message }

func (s *soundSender) Send(_ context.Context, m push.Message) error {
	s.sent = append(s.sent, m)
	return nil
}

func TestAppPushSound(t *testing.T) {
	e := newPushEnv(t)
	ios := &soundSender{}
	e.engine.APNs, e.engine.Limit = ios, rate.NewLimiter(rate.Inf, 1)
	sent := func(sound any) string {
		t.Helper()
		dev := gin.H{"platform": "ios", "token": "a1b2c3d4e5f6a7b8", "app_version": "0.1.0 (1)", "locale": "zh-Hant-TW", "county": "66000"}
		if sound != nil {
			dev["sound"] = sound
		}
		if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice, dev); w.Code != 200 {
			t.Fatalf("register %v = %d %s", sound, w.Code, w.Body.String())
		}
		if err := e.engine.QueueTest(context.Background(), testDevice, "測試", "測試通知"); err != nil {
			t.Fatal(err)
		}
		ios.sent = nil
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
		return ios.sent[0].Sound
	}
	for _, c := range []struct {
		sound any
		want  string
	}{
		{"dtw-chord-glow.wav", "dtw-chord-glow.wav"},
		{nil, "default"},
		{"dtw-afternoon.wav", "dtw-afternoon.wav"},
		{"../../etc/passwd", "default"},
		{"alarm.caf", "default"},
		{"", "default"},
		{"DTW-Drop.wav", "default"},
		{"default", "default"},
		{"dtw-drop.wav", "dtw-drop.wav"},
	} {
		if got := sent(c.sound); got != c.want {
			t.Errorf("sound %v = %q, want %q", c.sound, got, c.want)
		}
	}
}
