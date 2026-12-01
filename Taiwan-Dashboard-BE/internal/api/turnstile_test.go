// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTurnstile(t *testing.T) {
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("secret") != "sec" {
			_, _ = w.Write([]byte(`{"success":false}`))
			return
		}
		switch r.Form.Get("response") {
		case "good":
			_, _ = w.Write([]byte(`{"success":true,"action":"account","hostname":"dashboard.tw"}`))
		case "other-action":
			_, _ = w.Write([]byte(`{"success":true,"action":"login","hostname":"dashboard.tw"}`))
		case "other-host":
			_, _ = w.Write([]byte(`{"success":true,"action":"account","hostname":"evil.example"}`))
		default:
			_, _ = w.Write([]byte(`{"success":false}`))
		}
	}))
	defer cf.Close()

	gin.SetMode(gin.TestMode)
	route := func(a AuthDeps) *gin.Engine {
		r := gin.New()
		r.POST("/x", a.turnstile("account"), func(c *gin.Context) { c.Status(http.StatusNoContent) })
		return r
	}
	call := func(r *gin.Engine, token string) int {
		req := httptest.NewRequest("POST", "/x", nil)
		if token != "" {
			req.Header.Set(TurnstileHeader, token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}

	on := route(AuthDeps{TurnstileSiteKey: "site", TurnstileSecret: "sec", turnstileURL: cf.URL, Origins: []string{"https://dashboard.tw"}})
	for token, want := range map[string]int{"": 403, "bad": 403, "other-action": 403, "other-host": 403, "good": 204} {
		if got := call(on, token); got != want {
			t.Errorf("token %q: %d, want %d", token, got, want)
		}
	}
	if got := call(route(AuthDeps{}), ""); got != 204 {
		t.Errorf("without keys Turnstile should be off: %d", got)
	}
}
