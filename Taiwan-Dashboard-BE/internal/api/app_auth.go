// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/auth"
)

const (
	appSessionKey  = "dtw.app_session"
	appAuthScheme  = "tw.dashboard.app://auth"
	appAuthDone    = "/app/auth/done"
	appRecentLogin = 5 * time.Minute
)

var pkceChallengeRe = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// AppAuth signs the iOS and Android apps in to the same accounts as the website.
type AppAuth struct {
	Auth   AuthDeps
	Access *AppAccess
	Apple  *auth.AppleVerifier
}

func registerAppAuth(v1 *gin.RouterGroup, h *AppAuth) {
	g := v1.Group("/app/auth", private(), newLimiter(20, 10).middleware(), h.Access.mustAppToken())
	g.POST("/apple", h.apple)
	g.POST("/:provider/start", h.start)
	g.POST("/exchange", h.exchange)
	g.POST("/refresh", h.refresh)
	g.POST("/logout", h.logout)
}

func bearerToken(c *gin.Context) (string, bool) {
	h := c.GetHeader("Authorization")
	if len(h) < 8 || !strings.EqualFold(h[:7], "Bearer ") {
		return "", false
	}
	t := strings.TrimSpace(h[7:])
	return t, t != ""
}

func appSessionOf(c *gin.Context) *auth.AppSession {
	if v, ok := c.Get(appSessionKey); ok {
		if s, ok := v.(*auth.AppSession); ok {
			return s
		}
	}
	return nil
}

func appClientOf(c *gin.Context) string {
	if s := appSessionOf(c); s != nil {
		return s.Client
	}
	return "web"
}

type appSignIn struct {
	auth.AppTokens
	User  appUser `json:"user"`
	IsNew bool    `json:"is_new"`
}

type appUser struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"display_name"`
}

func (h *AppAuth) store() *auth.Store { return h.Auth.Store }

func (h *AppAuth) issue(c *gin.Context, userID int64, client string, created bool, provider string) {
	ctx := c.Request.Context()
	t, err := h.store().CreateAppSession(ctx, userID, client, c.ClientIP())
	if err != nil {
		slog.Error("app auth: session", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
		return
	}
	s, err := h.store().LookupAppAccess(ctx, t.AccessToken)
	if err != nil {
		slog.Error("app auth: lookup", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
		return
	}
	if err := h.store().Audit(ctx, &userID, "login", "", map[string]any{"provider": provider, "client": client, "new_account": created}, c.ClientIP()); err != nil {
		slog.Error("audit app login", "error", err)
	}
	writeData(c, http.StatusOK, appSignIn{AppTokens: t, User: appUser{ID: s.User.ID, DisplayName: s.User.DisplayName}, IsNew: created}, nil)
}

func signInFailed(c *gin.Context, err error) {
	var need *auth.LinkRequired
	switch {
	case errors.As(err, &need):
		writeError(c, http.StatusConflict, "account_exists", "這個 Email 已經有帳號。請用原本的方式登入，再到帳號設定綁定。")
	case errors.Is(err, auth.ErrDisabled):
		writeError(c, http.StatusForbidden, "account_disabled", "這個帳號已停用")
	default:
		slog.Error("app auth: sign in", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
	}
}

func cleanName(s string) string {
	s = strings.TrimSpace(s)
	if strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return ""
	}
	if r := []rune(s); len(r) > 80 {
		s = string(r[:80])
	}
	return s
}

func (h *AppAuth) apple(c *gin.Context) {
	var in struct {
		IdentityToken     string `json:"identity_token"`
		Nonce             string `json:"nonce"`
		AuthorizationCode string `json:"authorization_code"`
		Name              string `json:"name"`
		Client            string `json:"client"`
	}
	if !bindJSON(c, &in) {
		return
	}
	if h.Apple == nil {
		writeError(c, http.StatusNotFound, "not_found", "目前不提供這個登入方式")
		return
	}
	if in.Client == "" {
		in.Client = "ios"
	}
	if !auth.ValidAppClient(in.Client) {
		writeError(c, http.StatusBadRequest, "invalid_client", "client 要是 ios 或 android")
		return
	}
	ctx := c.Request.Context()
	vctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	id, err := h.Apple.Verify(vctx, in.IdentityToken, in.Nonce)
	if errors.Is(err, auth.ErrAppleToken) {
		slog.Warn("app auth: apple token", "error", err)
		writeError(c, http.StatusUnauthorized, "apple_token_invalid", "Apple 登入沒有成功，請再試一次")
		return
	}
	if err != nil {
		slog.Error("app auth: apple keys", "error", err)
		writeError(c, http.StatusBadGateway, "apple_unavailable", "暫時無法完成 Apple 登入，請稍後再試")
		return
	}
	if err := h.store().UseNonce(ctx, auth.HashToken(in.Nonce)); errors.Is(err, auth.ErrNonceUsed) {
		writeError(c, http.StatusUnauthorized, "apple_token_invalid", "Apple 登入沒有成功，請再試一次")
		return
	} else if err != nil {
		slog.Error("app auth: nonce", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
		return
	}
	if n := cleanName(in.Name); n != "" {
		id.Name = n
	}
	u, created, err := h.store().SignInExternal(ctx, "apple", id)
	if err != nil {
		signInFailed(c, err)
		return
	}
	h.issue(c, u.ID, in.Client, created, "apple")
}

func (h *AppAuth) start(c *gin.Context) {
	var in struct {
		CodeChallenge string `json:"code_challenge"`
		Method        string `json:"code_challenge_method"`
		Client        string `json:"client"`
		Return        string `json:"return"`
	}
	if !bindJSON(c, &in) {
		return
	}
	p := h.Auth.oauthProvider(c.Param("provider"))
	if p == nil || len(h.Auth.Origins) == 0 {
		writeError(c, http.StatusNotFound, "not_found", "目前不提供這個登入方式")
		return
	}
	if in.Method != "S256" || !pkceChallengeRe.MatchString(in.CodeChallenge) {
		writeError(c, http.StatusBadRequest, "invalid_code_challenge", "code_challenge 要用 S256")
		return
	}
	if !auth.ValidAppClient(in.Client) {
		writeError(c, http.StatusBadRequest, "invalid_client", "client 要是 ios 或 android")
		return
	}
	if in.Return == "" {
		in.Return = "scheme"
	}
	if in.Return != "scheme" && in.Return != "link" {
		writeError(c, http.StatusBadRequest, "invalid_return", "return 要是 scheme 或 link")
		return
	}
	state, err1 := auth.NewToken()
	browser, err2 := auth.NewToken()
	verifier, err3 := auth.NewToken()
	if err := errors.Join(err1, err2, err3); err != nil {
		slog.Error("app auth start: random", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
		return
	}
	redirectURI := h.Auth.Origins[0] + "/api/v1/auth/" + p.ID + "/callback"
	err := h.Auth.oauthDB().SaveOAuthLogin(c.Request.Context(), auth.OAuthLogin{
		StateHash: auth.HashToken(state), BrowserHash: auth.HashToken(browser),
		Provider: p.ID, Verifier: verifier, RedirectURI: redirectURI, ReturnTo: "/",
		ExpiresAt:    time.Now().Add(auth.OAuthLoginTTL),
		AppChallenge: in.CodeChallenge, AppClient: in.Client, AppReturn: in.Return,
	})
	if err != nil {
		slog.Error("app auth start: save", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
		return
	}
	writeData(c, http.StatusOK, gin.H{"authorize_url": p.AuthCodeURL(state, verifier, redirectURI)}, nil)
}

// appCallback finishes a provider sign-in that the app started and hands a one-time code back to the app.
func (a AuthDeps) appCallback(c *gin.Context, p *auth.OAuthProvider, l *auth.OAuthLogin) {
	done := func(q url.Values) {
		base := appAuthScheme
		if l.AppReturn == "link" && len(a.Origins) > 0 {
			base = a.Origins[0] + appAuthDone
		}
		c.Redirect(http.StatusSeeOther, base+"?"+q.Encode())
	}
	fail := func(code string) { done(url.Values{"error": {code}}) }
	if c.Query("error") != "" {
		fail("cancelled")
		return
	}
	code := c.Query("code")
	if code == "" || len(code) > 500 {
		fail("failed")
		return
	}
	ctx := c.Request.Context()
	sctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	id, err := p.SignIn(sctx, a.httpClient(), code, l.Verifier, l.RedirectURI, time.Now())
	if errors.Is(err, auth.ErrAccountTooNew) {
		fail("too_new")
		return
	}
	if err != nil {
		slog.Warn("app callback: provider", "provider", p.ID, "error", err)
		fail("failed")
		return
	}
	if p.FormPost {
		if v, err := c.Cookie(a.nameCookieName()); err == nil {
			if n, err := url.QueryUnescape(v); err == nil && cleanName(n) != "" {
				id.Name = cleanName(n)
			}
			a.setNameCookie(c, "", -1)
		}
	}
	u, created, err := a.Store.SignInExternal(ctx, p.ID, id)
	var need *auth.LinkRequired
	switch {
	case errors.As(err, &need):
		fail("account_exists")
		return
	case errors.Is(err, auth.ErrDisabled):
		fail("disabled")
		return
	case err != nil:
		slog.Error("app callback: user", "error", err)
		fail("failed")
		return
	}
	one, err := a.Store.SaveAppCode(ctx, u.ID, l.AppChallenge, l.AppClient, created)
	if err != nil {
		slog.Error("app callback: code", "error", err)
		fail("failed")
		return
	}
	done(url.Values{"code": {one}})
}

func (h *AppAuth) exchange(c *gin.Context) {
	var in struct {
		Code         string `json:"code"`
		CodeVerifier string `json:"code_verifier"`
	}
	if !bindJSON(c, &in) {
		return
	}
	code, err := h.store().TakeAppCode(c.Request.Context(), in.Code, in.CodeVerifier)
	if errors.Is(err, auth.ErrNoSession) {
		writeError(c, http.StatusBadRequest, "invalid_code", "登入已過期，請再試一次")
		return
	}
	if err != nil {
		slog.Error("app auth exchange", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
		return
	}
	h.issue(c, code.UserID, code.Client, code.Created, "web_flow")
}

func (h *AppAuth) refresh(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if !bindJSON(c, &in) {
		return
	}
	t, u, err := h.store().RefreshApp(c.Request.Context(), in.RefreshToken)
	if errors.Is(err, auth.ErrRefreshReused) {
		slog.Warn("app auth: refresh token reused")
	}
	if errors.Is(err, auth.ErrNoSession) || errors.Is(err, auth.ErrRefreshReused) {
		writeError(c, http.StatusUnauthorized, "refresh_invalid", "請重新登入")
		return
	}
	if err != nil {
		slog.Error("app auth refresh", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
		return
	}
	writeData(c, http.StatusOK, appSignIn{AppTokens: t, User: appUser{ID: u.ID, DisplayName: u.DisplayName}}, nil)
}

func (h *AppAuth) logout(c *gin.Context) {
	token, ok := bearerToken(c)
	if ok {
		ctx := c.Request.Context()
		if s, err := h.store().LookupAppAccess(ctx, token); err == nil {
			if err := h.store().RevokeAppSession(ctx, s.SessionID); err != nil {
				slog.Error("app auth logout", "error", err)
				writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
				return
			}
			_ = h.store().Audit(ctx, &s.User.ID, "logout", "", map[string]any{"client": s.Client}, c.ClientIP())
		}
	}
	c.Status(http.StatusNoContent)
}

// appRoutes are the account routes the app may call with a bearer token.
var appRoutes = map[string]bool{
	"GET /api/v1/me":             true,
	"DELETE /api/v1/me":          true,
	"GET /api/v1/me/account":     true,
	"GET /api/v1/me/avatar":      true,
	"GET /api/v1/me/preferences": true,
	"PUT /api/v1/me/preferences": true,
}

// appBearer signs in a request that carries an app access token. It needs a valid X-App-Token too.
func (a AuthDeps) appBearer() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c)
		if !ok {
			c.Next()
			return
		}
		if a.App == nil || !a.App.checkToken(c.GetHeader(appTokenHeader)) {
			writeError(c, http.StatusUnauthorized, "app_token_invalid", "請更新 App 後再試一次")
			return
		}
		if !appRoutes[c.Request.Method+" "+c.FullPath()] {
			writeError(c, http.StatusForbidden, "forbidden", "請到網站操作")
			return
		}
		s, err := a.Store.LookupAppAccess(c.Request.Context(), token)
		if errors.Is(err, auth.ErrNoSession) {
			writeError(c, http.StatusUnauthorized, "app_session_invalid", "請重新登入")
			return
		}
		if err != nil {
			slog.Error("app bearer lookup", "error", err)
			writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
			return
		}
		c.Set(userKey, &s.User)
		c.Set(appSessionKey, s)
		c.Next()
	}
}
