// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/appattest"
	"dashboard.tw/backend/internal/appattest/fake"
	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/testdb"
)

const attestAppID = "ABCDE12345.tw.example.app"

type appEnv struct {
	r      *gin.Engine
	access *AppAccess
	apple  *fake.Apple
}

func newAppEnv(t *testing.T, allowDev bool) appEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := testdb.New(t)
	app := testdb.App(t, db)
	apple := fake.NewApple(t)
	access := &AppAccess{
		Verifier:  &appattest.Verifier{AppID: attestAppID, Roots: apple.Roots, AllowDev: allowDev},
		Secret:    bytes.Repeat([]byte{7}, 32),
		DevSecret: strings.Repeat("d", 40),
		DB:        app,
	}
	r := NewRouter(Deps{DB: fakePinger{}, Auth: AuthDeps{Store: &auth.Store{DB: app}, Providers: auth.Providers(false, false)}, AppAccess: access})
	return appEnv{r: r, access: access, apple: apple}
}

func (e appEnv) do(t *testing.T, method, path string, body any, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w
}

func (e appEnv) challenge(t *testing.T) string {
	t.Helper()
	w := e.do(t, "GET", "/api/v1/app/challenge", nil, nil)
	var out struct{ Challenge string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Challenge == "" {
		t.Fatalf("challenge = %d %s", w.Code, w.Body.String())
	}
	return out.Challenge
}

func cdhOf(ch string) []byte {
	s := sha256.Sum256([]byte(ch))
	return s[:]
}

var std = base64.StdEncoding.EncodeToString

func TestAppAttestFlow(t *testing.T) {
	e := newAppEnv(t, false)
	d := fake.NewDevice()

	ch := e.challenge(t)
	att := e.apple.Attest(t, d, attestAppID, cdhOf(ch), fake.Options{})
	w := e.do(t, "POST", "/api/v1/app/attest", gin.H{"key_id": std(d.KeyID), "challenge": ch, "attestation": std(att)}, nil)
	if w.Code != http.StatusNoContent {
		t.Fatalf("attest = %d %s", w.Code, w.Body.String())
	}

	ch = e.challenge(t)
	w = e.do(t, "POST", "/api/v1/app/token", gin.H{"key_id": std(d.KeyID), "challenge": ch, "assertion": std(fake.Assert(d, attestAppID, 1, cdhOf(ch)))}, nil)
	var tok struct {
		Token     string
		ExpiresAt time.Time `json:"expires_at"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &tok) != nil || !e.access.checkToken(tok.Token) {
		t.Fatalf("token = %d %s", w.Code, w.Body.String())
	}
	if d := time.Until(tok.ExpiresAt); d < 50*time.Minute || d > 61*time.Minute {
		t.Errorf("expires in %v", d)
	}

	ch = e.challenge(t)
	w = e.do(t, "POST", "/api/v1/app/token", gin.H{"key_id": std(d.KeyID), "challenge": ch, "assertion": std(fake.Assert(d, attestAppID, 1, cdhOf(ch)))}, nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("replayed counter = %d", w.Code)
	}

	other := fake.NewDevice()
	ch = e.challenge(t)
	w = e.do(t, "POST", "/api/v1/app/token", gin.H{"key_id": std(other.KeyID), "challenge": ch, "assertion": std(fake.Assert(other, attestAppID, 1, cdhOf(ch)))}, nil)
	if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "app_key_unknown") {
		t.Errorf("unknown key = %d %s", w.Code, w.Body.String())
	}
}

func TestAppAttestRejects(t *testing.T) {
	e := newAppEnv(t, false)
	d := fake.NewDevice()

	ch := e.challenge(t)
	att := e.apple.Attest(t, d, attestAppID, cdhOf(ch), fake.Options{AAGUID: fake.AAGUIDDevelopment})
	if w := e.do(t, "POST", "/api/v1/app/attest", gin.H{"key_id": std(d.KeyID), "challenge": ch, "attestation": std(att)}, nil); w.Code != http.StatusUnauthorized {
		t.Errorf("development key = %d", w.Code)
	}

	att = e.apple.Attest(t, d, attestAppID, cdhOf("made-up"), fake.Options{})
	if w := e.do(t, "POST", "/api/v1/app/attest", gin.H{"key_id": std(d.KeyID), "challenge": "made-up", "attestation": std(att)}, nil); w.Code != http.StatusBadRequest {
		t.Errorf("forged challenge = %d", w.Code)
	}

	e.access.Now = func() time.Time { return time.Now().Add(-10 * time.Minute) }
	old := e.challenge(t)
	e.access.Now = nil
	att = e.apple.Attest(t, d, attestAppID, cdhOf(old), fake.Options{})
	if w := e.do(t, "POST", "/api/v1/app/attest", gin.H{"key_id": std(d.KeyID), "challenge": old, "attestation": std(att)}, nil); w.Code != http.StatusBadRequest {
		t.Errorf("expired challenge = %d", w.Code)
	}

	ch = e.challenge(t)
	if w := e.do(t, "POST", "/api/v1/app/attest", gin.H{"key_id": "AAAA", "challenge": ch, "attestation": "AAAA"}, nil); w.Code != http.StatusBadRequest {
		t.Errorf("short key id = %d", w.Code)
	}
}

func TestAppDevelopmentKeyNeedsAllowDev(t *testing.T) {
	e := newAppEnv(t, true)
	d := fake.NewDevice()
	ch := e.challenge(t)
	att := e.apple.Attest(t, d, attestAppID, cdhOf(ch), fake.Options{AAGUID: fake.AAGUIDDevelopment})
	if w := e.do(t, "POST", "/api/v1/app/attest", gin.H{"key_id": std(d.KeyID), "challenge": ch, "attestation": std(att)}, nil); w.Code != http.StatusNoContent {
		t.Fatalf("attest = %d %s", w.Code, w.Body.String())
	}
	e.access.Verifier.AllowDev = false
	ch = e.challenge(t)
	w := e.do(t, "POST", "/api/v1/app/token", gin.H{"key_id": std(d.KeyID), "challenge": ch, "assertion": std(fake.Assert(d, attestAppID, 1, cdhOf(ch)))}, nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("development key after switch-off = %d", w.Code)
	}
}

func TestAppDevToken(t *testing.T) {
	e := newAppEnv(t, false)
	if w := e.do(t, "POST", "/api/v1/app/dev-token", nil, map[string]string{"X-App-Dev-Secret": "wrong"}); w.Code != http.StatusUnauthorized {
		t.Errorf("wrong secret = %d", w.Code)
	}
	w := e.do(t, "POST", "/api/v1/app/dev-token", nil, map[string]string{"X-App-Dev-Secret": strings.Repeat("d", 40)})
	var tok struct{ Token string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &tok) != nil || !e.access.checkToken(tok.Token) {
		t.Fatalf("dev token = %d %s", w.Code, w.Body.String())
	}
}

func TestAppRoutesOffWithoutConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter(Deps{DB: fakePinger{}, AppAccess: &AppAccess{Secret: []byte("x")}})
	for _, p := range []string{"/api/v1/app/challenge", "/api/v1/app/dev-token"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code == 200 {
			t.Errorf("%s served", p)
		}
	}
}

func TestRequireAppToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	a := &AppAccess{Secret: bytes.Repeat([]byte{1}, 32)}
	good, _ := a.newToken(bytes.Repeat([]byte{2}, 32))
	a.Now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	expired, _ := a.newToken(bytes.Repeat([]byte{2}, 32))
	a.Now = nil
	other := &AppAccess{Secret: bytes.Repeat([]byte{3}, 32)}
	forged, _ := other.newToken(bytes.Repeat([]byte{2}, 32))

	for _, tc := range []struct {
		name   string
		access *AppAccess
		token  string
		want   int
	}{
		{"no header", a, "", 200},
		{"valid", a, good, 200},
		{"expired", a, expired, 401},
		{"other secret", a, forged, 401},
		{"garbage", a, "abc", 401},
		{"not configured", nil, good, 401},
		{"not configured, no header", nil, "", 200},
	} {
		r := gin.New()
		r.GET("/x", tc.access.requireAppToken(), func(c *gin.Context) { c.Status(200) })
		req := httptest.NewRequest("GET", "/x", nil)
		if tc.token != "" {
			req.Header.Set(appTokenHeader, tc.token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, w.Code, tc.want)
		}
	}
}
