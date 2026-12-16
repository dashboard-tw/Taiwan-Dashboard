// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/auth"
)

type fakeApple struct {
	srv      *httptest.Server
	pub      *ecdsa.PublicKey
	aud      string
	verified any
	secretOK bool
	seen     url.Values
}

func newFakeApple(t *testing.T) (*fakeApple, auth.AppleConfig) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	cfg := auth.AppleConfig{ClientID: "tw.dashboard.web", TeamID: "TEAM123456", KeyID: "KEY1234567",
		PrivateKey: base64.StdEncoding.EncodeToString(pemKey)}
	f := &fakeApple{pub: &key.PublicKey, aud: cfg.ClientID, verified: "true"}
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		f.seen = r.PostForm
		f.secretOK = f.checkSecret(r.PostForm.Get("client_secret"), cfg)
		if !f.secretOK || r.PostForm.Get("code") != "good-code" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		claims, _ := json.Marshal(map[string]any{"iss": "https://appleid.apple.com", "aud": f.aud, "sub": "apple-sub-1",
			"exp": time.Now().Add(10 * time.Minute).Unix(), "email": "relay@example.com", "email_verified": f.verified})
		enc := base64.RawURLEncoding
		token := enc.EncodeToString([]byte(`{"alg":"RS256"}`)) + "." + enc.EncodeToString(claims) + ".sig"
		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": token, "access_token": "SECRET_APPLE_TOKEN"})
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f, cfg
}

func (f *fakeApple) checkSecret(jwt string, cfg auth.AppleConfig) bool {
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		return false
	}
	enc := base64.RawURLEncoding
	var h map[string]string
	var c map[string]any
	hb, _ := enc.DecodeString(parts[0])
	cb, _ := enc.DecodeString(parts[1])
	if json.Unmarshal(hb, &h) != nil || json.Unmarshal(cb, &c) != nil {
		return false
	}
	if h["alg"] != "ES256" || h["kid"] != cfg.KeyID || c["iss"] != cfg.TeamID || c["sub"] != cfg.ClientID ||
		c["aud"] != "https://appleid.apple.com" {
		return false
	}
	sig, err := enc.DecodeString(parts[2])
	if err != nil || len(sig) != 64 {
		return false
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	return ecdsa.Verify(f.pub, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:]))
}

func newAppleEnv(t *testing.T) (*oauthEnv, *fakeApple) {
	gin.SetMode(gin.TestMode)
	fa, cfg := newFakeApple(t)
	apple, err := auth.Apple(cfg)
	if err != nil {
		t.Fatal(err)
	}
	apple.TokenURL = fa.srv.URL + "/token"
	gh := newFakeProvider(t)
	providers := []*auth.OAuthProvider{gh.github(), apple}
	store := newFakeStore()
	deps := AuthDeps{Providers: auth.Providers(false, true, providers...), OAuth: providers,
		Origins: []string{oauthOrigin}, oauthStore: store}
	r := gin.New()
	registerAuth(r.Group("/api/v1"), deps)
	return &oauthEnv{t: t, r: r, store: store, prov: gh}, fa
}

func (e *oauthEnv) formPost(provider string, form url.Values) *httptest.ResponseRecorder {
	e.t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/v1/auth/"+provider+"/callback", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://appleid.apple.com")
	e.r.ServeHTTP(w, req)
	return w
}

func cookieNamed(w *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestAppleSignInSucceeds(t *testing.T) {
	e, fa := newAppleEnv(t)
	_, s := e.start("apple", oauthOrigin, `{"redirect":"/me"}`)
	if s == nil {
		t.Fatal("start failed")
	}
	q := s.authURL.Query()
	if q.Get("response_mode") != "form_post" || q.Get("scope") != "name email" || q.Get("code_challenge") != "" {
		t.Errorf("authorization URL = %v", q)
	}

	user := `{"name":{"firstName":"小明","lastName":"陳"},"email":"relay@example.com"}`
	w := e.formPost("apple", url.Values{"code": {"good-code"}, "state": {s.state}, "user": {user}})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("form post = %d %s", w.Code, w.Body.String())
	}
	next, err := url.Parse(location(w))
	if err != nil || next.Path != "/api/v1/auth/apple/callback" || next.Query().Get("state") != s.state {
		t.Fatalf("form post redirect = %q", location(w))
	}
	if strings.Contains(location(w), "relay%40") || strings.Contains(location(w), "%E9%99%B3") {
		t.Error("name or email leaked into the redirect URL")
	}
	name := cookieNamed(w, "dtw_oauth_name")
	if name == nil || !name.HttpOnly {
		t.Fatalf("name cookie = %+v", name)
	}

	w2 := httptest.NewRecorder()
	req := httptest.NewRequest("GET", location(w), nil)
	req.AddCookie(s.cookie)
	req.AddCookie(name)
	e.r.ServeHTTP(w2, req)
	if w2.Code != http.StatusSeeOther || location(w2) != "/me" {
		t.Fatalf("callback = %d %q", w2.Code, location(w2))
	}
	if !fa.secretOK || fa.seen.Get("code_verifier") != "" {
		t.Errorf("token request = %v, secret ok %v", fa.seen, fa.secretOK)
	}
	if len(e.store.idents) != 1 {
		t.Fatalf("identities = %+v", e.store.idents)
	}
	id := e.store.idents[0]
	if id.Subject != "apple-sub-1" || id.Name != "陳小明" || id.Email != "relay@example.com" {
		t.Errorf("identity = %+v", id)
	}
	if c := cookieNamed(w2, "dtw_oauth_name"); c == nil || c.MaxAge >= 0 {
		t.Errorf("name cookie not cleared: %+v", c)
	}
	if strings.Contains(w2.Body.String()+location(w2), "SECRET_APPLE_TOKEN") {
		t.Error("provider token leaked")
	}
}

func TestAppleSignInWithoutNameUsesDefault(t *testing.T) {
	e, fa := newAppleEnv(t)
	fa.verified = true
	_, s := e.start("apple", oauthOrigin, "")
	w := e.formPost("apple", url.Values{"code": {"good-code"}, "state": {s.state}})
	if cookieNamed(w, "dtw_oauth_name") != nil {
		t.Error("name cookie set without a name")
	}
	if w := e.callback("apple", strings.SplitN(location(w), "?", 2)[1], s.cookie); location(w) != "/" {
		t.Fatalf("callback = %q", location(w))
	}
	if id := e.store.idents[0]; id.Name != "Apple 使用者" || id.Email == "" {
		t.Errorf("identity = %+v", id)
	}
}

func TestAppleRejectsTokenForAnotherClient(t *testing.T) {
	e, fa := newAppleEnv(t)
	fa.aud = "com.example.other"
	_, s := e.start("apple", oauthOrigin, "")
	w := e.formPost("apple", url.Values{"code": {"good-code"}, "state": {s.state}})
	if w := e.callback("apple", strings.SplitN(location(w), "?", 2)[1], s.cookie); !strings.HasPrefix(location(w), "/login?error=failed") {
		t.Fatalf("callback = %q", location(w))
	}
	if len(e.store.idents) != 0 {
		t.Error("signed in with a token for another client")
	}
}

func TestAppleUnverifiedEmailIsDropped(t *testing.T) {
	e, fa := newAppleEnv(t)
	fa.verified = "false"
	_, s := e.start("apple", oauthOrigin, "")
	w := e.formPost("apple", url.Values{"code": {"good-code"}, "state": {s.state}})
	e.callback("apple", strings.SplitN(location(w), "?", 2)[1], s.cookie)
	if len(e.store.idents) != 1 || e.store.idents[0].Email != "" {
		t.Errorf("identity = %+v", e.store.idents)
	}
}

func TestAppleCancelGoesBackToLogin(t *testing.T) {
	e, _ := newAppleEnv(t)
	_, s := e.start("apple", oauthOrigin, "")
	w := e.formPost("apple", url.Values{"error": {"user_cancelled_authorize"}, "state": {s.state}})
	if w := e.callback("apple", strings.SplitN(location(w), "?", 2)[1], s.cookie); !strings.HasPrefix(location(w), "/login?error=cancelled") {
		t.Fatalf("callback = %q", location(w))
	}
}

func TestFormPostOnlyForApple(t *testing.T) {
	e, _ := newAppleEnv(t)
	w := e.formPost("github", url.Values{"code": {"x"}, "state": {"y"}})
	if w.Code != http.StatusSeeOther || location(w) != "/login?error=unavailable" {
		t.Fatalf("github form post = %d %q", w.Code, location(w))
	}
}

func TestAppleUserName(t *testing.T) {
	for raw, want := range map[string]string{
		`{"name":{"firstName":"小明","lastName":"陳"}}`:      "陳小明",
		`{"name":{"firstName":"Ming","lastName":"Chen"}}`: "Ming Chen",
		`{"name":{"firstName":"Ming"}}`:                   "Ming",
		`not json`:                                        "",
		``:                                                "",
	} {
		if got := appleUserName(raw); got != want {
			t.Errorf("appleUserName(%q) = %q, want %q", raw, got, want)
		}
	}
}
