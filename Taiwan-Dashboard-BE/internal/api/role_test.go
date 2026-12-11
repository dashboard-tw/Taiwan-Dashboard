// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/notify"
	"dashboard.tw/backend/internal/opendata"
	"dashboard.tw/backend/internal/screen"
)

// 正式站 Cloudflare Tunnel 的路徑規則要和 RoleOf 一致
var tunnelPaths = map[string]*regexp.Regexp{
	RoleMCP:    regexp.MustCompile(`^/(mcp(/.*)?|oauth/(register|token|revoke)|\.well-known/(oauth-.*|openid-configuration.*))$`),
	RoleAPI:    regexp.MustCompile(`^/(api/v1/(datasets(/.*)?|openapi\.json|catalog|auth/token)|downloads/.*)$`),
	RoleNotify: regexp.MustCompile(`^/api/v1/hooks/brevo$`),
}

func tunnelRole(path string) string {
	for role, re := range tunnelPaths {
		if re.MatchString(path) {
			return role
		}
	}
	return RoleSite
}

func TestRoleOf(t *testing.T) {
	cases := map[string]string{
		"/":                                     RoleSite,
		"/weather":                              RoleSite,
		"/oauth/authorize":                      RoleSite,
		"/api/v1/oauth/authorize":               RoleSite,
		"/api/v1/auth/me":                       RoleSite,
		"/api/v1/screen":                        RoleSite,
		"/api/v1/datasetsx":                     RoleSite,
		"/.well-known/ard.json":                 RoleSite,
		"/mcpx":                                 RoleSite,
		"/api/v1/datasets":                      RoleAPI,
		"/api/v1/datasets/aqi_obs/latest":       RoleAPI,
		"/api/v1/openapi.json":                  RoleAPI,
		"/api/v1/catalog":                       RoleAPI,
		"/api/v1/auth/token":                    RoleAPI,
		"/downloads/aqi_obs/2026-11.csv.gz":     RoleAPI,
		"/mcp":                                  RoleMCP,
		"/mcp/sse":                              RoleMCP,
		"/mcp/.well-known/openid-configuration": RoleMCP,
		"/oauth/token":                          RoleMCP,
		"/oauth/register":                       RoleMCP,
		"/oauth/revoke":                         RoleMCP,
		"/.well-known/oauth-protected-resource": RoleMCP,
		"/.well-known/openid-configuration/mcp": RoleMCP,
		"/api/v1/hooks/brevo":                   RoleNotify,
		"/api/v1/hooks/brevox":                  RoleSite,
	}
	for path, want := range cases {
		if got := RoleOf(path); got != want {
			t.Errorf("RoleOf(%q) = %q, want %q", path, got, want)
		}
		if got := tunnelRole(path); got != want {
			t.Errorf("tunnel sends %q to %q, want %q", path, got, want)
		}
	}
}

func fullRouter(t *testing.T, role string) *gin.Engine {
	t.Helper()
	web := t.TempDir()
	if err := os.WriteFile(filepath.Join(web, "index.html"), []byte("<!doctype html><title>t</title>"), 0o644); err != nil {
		t.Fatal(err)
	}
	return NewRouter(Deps{
		DB:     fakePinger{},
		Screen: screen.New(nil, nil),
		Auth: AuthDeps{Store: &auth.Store{}, Providers: auth.Providers(false, false), Origins: []string{testOrigin},
			Notify: notify.New(nopSender{}, &auth.Store{}, testOrigin), MailWebhookToken: "t"},
		OpenData:    &opendata.Service{},
		DownloadDir: t.TempDir(),
		ImageDir:    t.TempDir(),
		WebDir:      web,
		Role:        role,
	})
}

func TestEveryRouteHasOneRole(t *testing.T) {
	param := regexp.MustCompile(`[:*][a-z_]+`)
	seen := map[string]int{}
	for _, rt := range fullRouter(t, "").Routes() {
		path := param.ReplaceAllString(rt.Path, "x")
		role := RoleOf(path)
		if got := tunnelRole(path); got != role {
			t.Errorf("%s %s: server role %q, tunnel sends it to %q", rt.Method, rt.Path, role, got)
		}
		seen[role]++
	}
	for _, role := range []string{RoleSite, RoleAPI, RoleMCP, RoleNotify} {
		if seen[role] == 0 {
			t.Errorf("no route for role %q", role)
		}
	}
}

func TestRoleGate(t *testing.T) {
	cases := []struct {
		role, path string
		served     bool
	}{
		{RoleSite, "/", true},
		{RoleSite, "/api/v1/health", true},
		{RoleSite, "/robots.txt", true},
		{RoleSite, "/mcp", false},
		{RoleSite, "/api/v1/openapi.json", false},
		{RoleAPI, "/", false},
		{RoleAPI, "/weather", false},
		{RoleAPI, "/api/v1/health", true},
		{RoleAPI, "/api/v1/openapi.json", true},
		{RoleAPI, "/mcp", false},
		{RoleAPI, "/api/v1/auth/me", false},
		{RoleMCP, "/", false},
		{RoleMCP, "/api/v1/health", true},
		{RoleMCP, "/api/v1/datasets", false},
		{RoleMCP, "/.well-known/oauth-authorization-server", true},
		{RoleMCP, "/oauth/authorize", false},
		{RoleNotify, "/api/v1/health", true},
		{RoleNotify, "/", false},
		{RoleNotify, "/mcp", false},
		{RoleNotify, "/api/v1/datasets", false},
		{RoleNotify, "POST /api/v1/hooks/brevo", true},
		{RoleSite, "POST /api/v1/hooks/brevo", false},
		{"", "/", true},
		{"", "/api/v1/openapi.json", true},
		{"", "/.well-known/oauth-authorization-server", true},
	}
	routers := map[string]*gin.Engine{}
	for _, c := range cases {
		r := routers[c.role]
		if r == nil {
			r = fullRouter(t, c.role)
			routers[c.role] = r
		}
		method, path, ok := strings.Cut(c.path, " ")
		if !ok {
			method, path = http.MethodGet, c.path
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		blocked := w.Code == http.StatusNotFound && strings.Contains(w.Body.String(), `"not_found"`)
		if blocked == c.served {
			t.Errorf("role %q %s %s: status %d, served=%v, want served=%v", c.role, method, path, w.Code, !blocked, c.served)
		}
	}
}
