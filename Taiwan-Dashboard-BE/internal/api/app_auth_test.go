// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/db"
	"dashboard.tw/backend/internal/push"
	"dashboard.tw/backend/internal/testdb"
	"dashboard.tw/backend/seed"
)

const testBundle = "tw.dashboard.app"

type appAuthEnv struct {
	appEnv
	db    *sql.DB
	key   *rsa.PrivateKey
	prov  *fakeProvider
	token string
	n     int
}

func newAppAuthEnv(t *testing.T) *appAuthEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	raw := testdb.New(t)
	testdb.RegisterDatasets(t, raw)
	bundle, err := component.ParseBundle(seed.MVP)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := component.Import(context.Background(), raw, nil, bundle, "test", false); err != nil {
		t.Fatal(err)
	}
	app := testdb.App(t, raw)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kid": "k1", "kty": "RSA", "alg": "RS256",
			"n": enc.EncodeToString(key.N.Bytes()), "e": enc.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	}))
	t.Cleanup(jwks.Close)
	prov := newFakeProvider(t)
	google := prov.google()
	access := &AppAccess{Secret: bytes.Repeat([]byte{7}, 32), DevSecret: strings.Repeat("d", 40), DB: app}
	store := &auth.Store{DB: app}
	r := NewRouter(Deps{DB: fakePinger{}, Auth: AuthDeps{Store: store, Providers: auth.Providers(false, false, google),
		OAuth: []*auth.OAuthProvider{google}, Origins: []string{oauthOrigin}},
		AppAccess: access, AppPush: &AppPush{Engine: &push.Engine{DB: app}, DB: app},
		AppleVerifier: &auth.AppleVerifier{Audience: testBundle, KeysURL: jwks.URL}})
	e := &appAuthEnv{appEnv: appEnv{r: r, access: access}, db: app, key: key, prov: prov}
	w := e.do(t, "POST", "/api/v1/app/dev-token", nil, map[string]string{"X-App-Dev-Secret": access.DevSecret})
	var tok struct{ Token string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &tok) != nil {
		t.Fatalf("dev token = %d", w.Code)
	}
	e.token = tok.Token
	return e
}

func (e *appAuthEnv) call(t *testing.T, method, path string, body any, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	h := map[string]string{appTokenHeader: e.token}
	if bearer != "" {
		h["Authorization"] = "Bearer " + bearer
	}
	return e.do(t, method, path, body, h)
}

func (e *appAuthEnv) appleToken(t *testing.T, claims map[string]any) string {
	t.Helper()
	enc := base64.RawURLEncoding
	h, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "k1"})
	c, _ := json.Marshal(claims)
	signing := enc.EncodeToString(h) + "." + enc.EncodeToString(c)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, e.key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return signing + "." + enc.EncodeToString(sig)
}

func (e *appAuthEnv) claims(nonce string) map[string]any {
	now := time.Now()
	return map[string]any{"iss": "https://appleid.apple.com", "aud": testBundle, "sub": "apple-sub-1",
		"iat": now.Unix(), "exp": now.Add(10 * time.Minute).Unix(), "nonce": auth.NonceHash(nonce),
		"email": "apple-user@example.com", "email_verified": "true"}
}

func (e *appAuthEnv) nonce() string {
	e.n++
	return "nonce-" + strings.Repeat("x", 10) + string(rune('a'+e.n))
}

type signInResp struct {
	Data struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		IsNew        bool   `json:"is_new"`
		User         struct {
			ID          int64  `json:"id"`
			DisplayName string `json:"display_name"`
		} `json:"user"`
	} `json:"data"`
}

func decodeSignIn(t *testing.T, w *httptest.ResponseRecorder) signInResp {
	t.Helper()
	var out signInResp
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Data.AccessToken == "" || out.Data.RefreshToken == "" {
		t.Fatalf("sign in = %d %s", w.Code, w.Body.String())
	}
	return out
}

func (e *appAuthEnv) signInApple(t *testing.T) signInResp {
	t.Helper()
	n := e.nonce()
	return decodeSignIn(t, e.call(t, "POST", "/api/v1/app/auth/apple",
		map[string]any{"identity_token": e.appleToken(t, e.claims(n)), "nonce": n, "name": "王小明", "client": "ios"}, ""))
}

func TestAppleSignIn(t *testing.T) {
	e := newAppAuthEnv(t)
	first := e.signInApple(t)
	if !first.Data.IsNew || first.Data.User.DisplayName != "王小明" {
		t.Fatalf("first sign in = %+v", first.Data)
	}
	again := e.signInApple(t)
	if again.Data.IsNew || again.Data.User.ID != first.Data.User.ID {
		t.Fatalf("second sign in = %+v", again.Data)
	}

	bad := func(name string, mutate func(c map[string]any), nonce string) {
		t.Helper()
		n := e.nonce()
		c := e.claims(n)
		mutate(c)
		if nonce == "" {
			nonce = n
		}
		w := e.call(t, "POST", "/api/v1/app/auth/apple", map[string]any{"identity_token": e.appleToken(t, c), "nonce": nonce}, "")
		if w.Code != 401 {
			t.Errorf("%s = %d %s", name, w.Code, w.Body.String())
		}
	}
	bad("wrong audience", func(c map[string]any) { c["aud"] = "tw.dashboard.web" }, "")
	bad("expired", func(c map[string]any) { c["exp"] = time.Now().Add(-time.Minute).Unix() }, "")
	bad("wrong issuer", func(c map[string]any) { c["iss"] = "https://example.com" }, "")
	bad("nonce mismatch", func(c map[string]any) {}, "some-other-nonce")

	n := e.nonce()
	tok := e.appleToken(t, e.claims(n))
	if w := e.call(t, "POST", "/api/v1/app/auth/apple", map[string]any{"identity_token": tok, "nonce": n}, ""); w.Code != 200 {
		t.Fatalf("good token = %d", w.Code)
	}
	if w := e.call(t, "POST", "/api/v1/app/auth/apple", map[string]any{"identity_token": tok, "nonce": n}, ""); w.Code != 401 {
		t.Errorf("replayed nonce = %d", w.Code)
	}
	forged := tok[:len(tok)-4] + "AAAA"
	if w := e.call(t, "POST", "/api/v1/app/auth/apple", map[string]any{"identity_token": forged, "nonce": e.nonce()}, ""); w.Code != 401 {
		t.Errorf("bad signature = %d", w.Code)
	}
	if w := e.do(t, "POST", "/api/v1/app/auth/apple", map[string]any{"identity_token": tok, "nonce": n}, nil); w.Code != 401 {
		t.Errorf("without app token = %d", w.Code)
	}
}

func appPKCE(seed string) (verifier, challenge string) {
	verifier = strings.Repeat(seed, 64)
	return verifier, auth.PKCEChallenge(verifier)
}

func (e *appAuthEnv) webFlow(t *testing.T, challenge, ret string) *url.URL {
	t.Helper()
	w := e.call(t, "POST", "/api/v1/app/auth/google/start",
		map[string]any{"code_challenge": challenge, "code_challenge_method": "S256", "client": "android", "return": ret}, "")
	var out struct {
		Data struct {
			AuthorizeURL string `json:"authorize_url"`
		} `json:"data"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
		t.Fatalf("start = %d %s", w.Code, w.Body.String())
	}
	au, _ := url.Parse(out.Data.AuthorizeURL)
	q := au.Query()
	e.prov.challenges[q.Get("code_challenge")] = q.Get("redirect_uri")
	w = e.do(t, "GET", "/api/v1/auth/google/callback?"+url.Values{"state": {q.Get("state")}, "code": {"good-code"}}.Encode(), nil, nil)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("callback = %d", w.Code)
	}
	loc, _ := url.Parse(w.Header().Get("Location"))
	return loc
}

func TestAppWebFlow(t *testing.T) {
	e := newAppAuthEnv(t)
	verifier, challenge := appPKCE("a")
	loc := e.webFlow(t, challenge, "scheme")
	if loc.Scheme != "tw.dashboard.app" || loc.Query().Get("code") == "" {
		t.Fatalf("redirect = %s", loc)
	}
	code := loc.Query().Get("code")
	out := decodeSignIn(t, e.call(t, "POST", "/api/v1/app/auth/exchange", map[string]any{"code": code, "code_verifier": verifier}, ""))
	if !out.Data.IsNew {
		t.Error("first google sign in should be new")
	}
	if w := e.call(t, "POST", "/api/v1/app/auth/exchange", map[string]any{"code": code, "code_verifier": verifier}, ""); w.Code != 400 {
		t.Errorf("replayed code = %d", w.Code)
	}

	_, challenge2 := appPKCE("b")
	loc = e.webFlow(t, challenge2, "link")
	if loc.String()[:len(oauthOrigin+appAuthDone)] != oauthOrigin+appAuthDone {
		t.Fatalf("link redirect = %s", loc)
	}
	if w := e.call(t, "POST", "/api/v1/app/auth/exchange", map[string]any{"code": loc.Query().Get("code"), "code_verifier": verifier}, ""); w.Code != 400 {
		t.Errorf("wrong verifier = %d", w.Code)
	}

	var devices string
	if err := db.AsSystem(context.Background(), e.db, func(tx *sql.Tx) error {
		return tx.QueryRow(`SELECT string_agg(user_agent, ',') FROM app.session WHERE user_id = $1`, out.Data.User.ID).Scan(&devices)
	}); err != nil || devices != "Android App" {
		t.Errorf("session list = %q %v", devices, err)
	}
}

func TestAppRefreshRotation(t *testing.T) {
	e := newAppAuthEnv(t)
	s := e.signInApple(t)
	w := e.call(t, "POST", "/api/v1/app/auth/refresh", map[string]any{"refresh_token": s.Data.RefreshToken}, "")
	next := decodeSignIn(t, w)
	if next.Data.RefreshToken == s.Data.RefreshToken {
		t.Fatal("refresh token not rotated")
	}
	if w := e.call(t, "GET", "/api/v1/me", nil, next.Data.AccessToken); w.Code != 200 {
		t.Fatalf("new access = %d", w.Code)
	}
	if w := e.call(t, "POST", "/api/v1/app/auth/refresh", map[string]any{"refresh_token": s.Data.RefreshToken}, ""); w.Code != 401 {
		t.Fatalf("reused refresh = %d", w.Code)
	}
	if w := e.call(t, "POST", "/api/v1/app/auth/refresh", map[string]any{"refresh_token": next.Data.RefreshToken}, ""); w.Code != 401 {
		t.Errorf("family not revoked after reuse = %d", w.Code)
	}
	if w := e.call(t, "GET", "/api/v1/me", nil, next.Data.AccessToken); w.Code != 401 {
		t.Errorf("access after reuse = %d", w.Code)
	}
}

func TestAppBearerAccount(t *testing.T) {
	e := newAppAuthEnv(t)
	s := e.signInApple(t)
	if w := e.call(t, "GET", "/api/v1/me", nil, s.Data.AccessToken); w.Code != 200 {
		t.Fatalf("me = %d", w.Code)
	}
	if w := e.do(t, "GET", "/api/v1/me", nil, map[string]string{"Authorization": "Bearer " + s.Data.AccessToken}); w.Code != 401 {
		t.Errorf("bearer without app token = %d", w.Code)
	}
	for _, path := range []string{"/api/v1/me/account", "/api/v1/me/avatar", "/api/v1/me/preferences"} {
		if w := e.call(t, "GET", path, nil, s.Data.AccessToken); w.Code == 401 || w.Code == 403 {
			t.Errorf("%s with an app token = %d %s", path, w.Code, w.Body.String())
		}
	}
	if w := e.call(t, "GET", "/api/v1/me/api-clients", nil, s.Data.AccessToken); w.Code != 403 {
		t.Errorf("route the app may not use = %d", w.Code)
	}
	if w := e.call(t, "GET", "/api/v1/me", nil, "not-a-token"); w.Code != 401 {
		t.Errorf("bad bearer = %d", w.Code)
	}
	if w := e.call(t, "POST", "/api/v1/app/auth/logout", nil, s.Data.AccessToken); w.Code != 204 {
		t.Fatalf("logout = %d", w.Code)
	}
	if w := e.call(t, "GET", "/api/v1/me", nil, s.Data.AccessToken); w.Code != 401 {
		t.Errorf("after logout = %d", w.Code)
	}
	if w := e.call(t, "POST", "/api/v1/app/auth/refresh", map[string]any{"refresh_token": s.Data.RefreshToken}, ""); w.Code != 401 {
		t.Errorf("refresh after logout = %d", w.Code)
	}
}

func TestPreferences(t *testing.T) {
	e := newAppAuthEnv(t)
	s := e.signInApple(t)
	tok := s.Data.AccessToken
	var slug string
	if err := e.db.QueryRow(`SELECT slug FROM app.component ORDER BY slug LIMIT 1`).Scan(&slug); err != nil {
		t.Fatal(err)
	}
	w := e.call(t, "GET", "/api/v1/me/preferences", nil, tok)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"data":null`) || !strings.Contains(w.Body.String(), `"app_linked":true`) {
		t.Fatalf("empty preferences = %d %s", w.Code, w.Body.String())
	}
	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice, map[string]any{"platform": "ios", "token": "abcdef0123456789", "county": "63000"}, tok); w.Code != 200 {
		t.Fatalf("device = %d %s", w.Code, w.Body.String())
	}

	type prefs struct {
		Data struct {
			CountyCode   *string   `json:"county_code"`
			HiddenTopics []string  `json:"hidden_topics"`
			UpdatedAt    time.Time `json:"updated_at"`
			UpdatedBy    string    `json:"updated_by"`
		} `json:"data"`
	}
	w = e.call(t, "PUT", "/api/v1/me/preferences", map[string]any{"county_code": "64000", "hidden_topics": []string{slug, slug}}, tok)
	var p prefs
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &p) != nil || p.Data.UpdatedBy != "ios" || len(p.Data.HiddenTopics) != 1 {
		t.Fatalf("save = %d %s", w.Code, w.Body.String())
	}
	var county string
	if err := db.AsSystem(context.Background(), e.db, func(tx *sql.Tx) error {
		return tx.QueryRow(`SELECT county_code FROM app.push_device WHERE id = $1`, testDevice).Scan(&county)
	}); err != nil || county != "64000" {
		t.Errorf("device county = %q %v", county, err)
	}

	w = e.call(t, "PUT", "/api/v1/me/preferences", map[string]any{"county_code": "63000", "hidden_topics": []string{}}, tok)
	if w.Code != 409 || !strings.Contains(w.Body.String(), `"county_code":"64000"`) {
		t.Errorf("missing if_updated_at = %d %s", w.Code, w.Body.String())
	}
	stale := p.Data.UpdatedAt.Add(-time.Second)
	if w := e.call(t, "PUT", "/api/v1/me/preferences", map[string]any{"county_code": "63000", "if_updated_at": stale}, tok); w.Code != 409 {
		t.Errorf("stale if_updated_at = %d", w.Code)
	}
	if w := e.call(t, "PUT", "/api/v1/me/preferences", map[string]any{"county_code": nil, "if_updated_at": p.Data.UpdatedAt}, tok); w.Code != 200 {
		t.Errorf("matching if_updated_at = %d %s", w.Code, w.Body.String())
	}
	if w := e.call(t, "PUT", "/api/v1/me/preferences", map[string]any{"county_code": "99999"}, tok); w.Code != 400 {
		t.Errorf("bad county = %d", w.Code)
	}
	if w := e.call(t, "PUT", "/api/v1/me/preferences", map[string]any{"hidden_topics": []string{"no-such-component"}}, tok); w.Code != 400 {
		t.Errorf("bad slug = %d", w.Code)
	}
}

func TestPreferencesPins(t *testing.T) {
	e := newAppAuthEnv(t)
	tok := e.signInApple(t).Data.AccessToken
	var a, b, c string
	if err := e.db.QueryRow(`SELECT min(slug), (array_agg(slug ORDER BY slug))[2], max(slug) FROM app.component`).Scan(&a, &b, &c); err != nil {
		t.Fatal(err)
	}
	type prefs struct {
		Data struct {
			CountyCode    *string  `json:"county_code"`
			OverviewStyle *string  `json:"overview_style"`
			ShowsPopular  *bool    `json:"shows_popular"`
			PinOrder      []string `json:"pin_order"`
			PinFolders    []struct {
				ID    string   `json:"id"`
				Name  string   `json:"name"`
				Slugs []string `json:"slugs"`
			} `json:"pin_folders"`
			UpdatedAt time.Time `json:"updated_at"`
		} `json:"data"`
	}
	put := func(body map[string]any) (int, prefs, string) {
		w := e.call(t, "PUT", "/api/v1/me/preferences", body, tok)
		var p prefs
		_ = json.Unmarshal(w.Body.Bytes(), &p)
		return w.Code, p, w.Body.String()
	}

	code, p, raw := put(map[string]any{"county_code": "63000"})
	if code != 200 || !strings.Contains(raw, `"overview_style":null`) || !strings.Contains(raw, `"shows_popular":null`) ||
		!strings.Contains(raw, `"pin_order":null`) || !strings.Contains(raw, `"pin_folders":null`) {
		t.Fatalf("unset fields should be null: %d %s", code, raw)
	}

	code, p, raw = put(map[string]any{
		"county_code": "63000", "if_updated_at": p.Data.UpdatedAt,
		"overview_style": "folders", "shows_popular": false,
		"pin_order": []string{a, "no-such-component", a},
		"pin_folders": []map[string]any{
			{"id": "F1", "name": "  通勤  ", "slugs": []string{b, "gone-component"}},
			{"id": "F2", "name": "家裡", "slugs": []string{c}},
		},
	})
	if code != 200 || *p.Data.OverviewStyle != "folders" || *p.Data.ShowsPopular || len(p.Data.PinOrder) != 1 ||
		len(p.Data.PinFolders) != 2 || p.Data.PinFolders[0].Name != "通勤" || len(p.Data.PinFolders[0].Slugs) != 1 {
		t.Fatalf("unknown slugs should be skipped: %d %s", code, raw)
	}

	before := p.Data.UpdatedAt
	code, p, raw = put(map[string]any{"county_code": "64000", "if_updated_at": before})
	if code != 200 || len(p.Data.PinFolders) != 2 || len(p.Data.PinOrder) != 1 || *p.Data.OverviewStyle != "folders" {
		t.Fatalf("county only must keep pins: %d %s", code, raw)
	}
	if !p.Data.UpdatedAt.After(before) {
		t.Error("updated_at should move")
	}

	if code, _, raw := put(map[string]any{"if_updated_at": before, "pin_folders": []any{}}); code != 409 {
		t.Errorf("stale folders = %d %s", code, raw)
	}

	cases := map[string]map[string]any{
		"same slug in two folders": {"pin_folders": []map[string]any{{"id": "F1", "name": "一", "slugs": []string{a}}, {"id": "F2", "name": "二", "slugs": []string{a}}}},
		"slug in order and folder": {"pin_order": []string{a}, "pin_folders": []map[string]any{{"id": "F1", "name": "一", "slugs": []string{a}}}},
		"bad style":                {"overview_style": "grid"},
		"blank name":               {"pin_folders": []map[string]any{{"id": "F1", "name": "   ", "slugs": []string{}}}},
		"long name":                {"pin_folders": []map[string]any{{"id": "F1", "name": strings.Repeat("字", 21), "slugs": []string{}}}},
	}
	for name, body := range cases {
		body["county_code"] = "64000"
		body["if_updated_at"] = p.Data.UpdatedAt
		if code, _, raw := put(body); code != 400 {
			t.Errorf("%s = %d %s", name, code, raw)
		}
	}
	many := []map[string]any{}
	for i := range 21 {
		many = append(many, map[string]any{"id": "F" + strconv.Itoa(i), "name": "夾", "slugs": []string{}})
	}
	if code, _, _ := put(map[string]any{"county_code": "64000", "if_updated_at": p.Data.UpdatedAt, "pin_folders": many}); code != 400 {
		t.Errorf("21 folders = %d", code)
	}

	code, p, raw = put(map[string]any{"county_code": "64000", "if_updated_at": p.Data.UpdatedAt, "pin_folders": []any{}, "overview_style": nil})
	if code != 200 || p.Data.PinFolders == nil || len(p.Data.PinFolders) != 0 || p.Data.OverviewStyle != nil ||
		!strings.Contains(raw, `"pin_folders":[]`) {
		t.Errorf("empty list and null = %d %s", code, raw)
	}
}

func TestAppDeleteAccount(t *testing.T) {
	e := newAppAuthEnv(t)
	s := e.signInApple(t)
	tok := s.Data.AccessToken
	if w := e.call(t, "PUT", "/api/v1/me/preferences", map[string]any{"county_code": "63000"}, tok); w.Code != 200 {
		t.Fatalf("prefs = %d", w.Code)
	}
	if w := e.call(t, "PUT", "/api/v1/devices/"+testDevice, map[string]any{"platform": "ios", "token": "abcdef0123456789"}, tok); w.Code != 200 {
		t.Fatalf("device = %d", w.Code)
	}
	if err := db.AsSystem(context.Background(), e.db, func(tx *sql.Tx) error {
		_, err := tx.Exec(`UPDATE app.session SET created_at = now() - interval '6 minutes' WHERE user_id = $1`, s.Data.User.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if w := e.call(t, "DELETE", "/api/v1/me", map[string]any{"confirm": true, "email": "apple-user@example.com"}, tok); w.Code != 403 {
		t.Fatalf("delete with old sign in = %d %s", w.Code, w.Body.String())
	}
	fresh := e.signInApple(t)
	if w := e.call(t, "DELETE", "/api/v1/me", map[string]any{"confirm": true, "email": "apple-user@example.com"}, fresh.Data.AccessToken); w.Code != 204 {
		t.Fatalf("delete = %d %s", w.Code, w.Body.String())
	}
	var left int
	if err := db.AsSystem(context.Background(), e.db, func(tx *sql.Tx) error {
		return tx.QueryRow(`SELECT (SELECT count(*) FROM app.user_preferences) + (SELECT count(*) FROM app.push_device)
		       + (SELECT count(*) FROM app.app_access_token) + (SELECT count(*) FROM app.session)`).Scan(&left)
	}); err != nil || left != 0 {
		t.Errorf("rows left after delete = %d %v", left, err)
	}
}
