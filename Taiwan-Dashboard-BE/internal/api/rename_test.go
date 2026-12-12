// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"strings"
	"testing"

	"dashboard.tw/backend/internal/auth"
)

func TestCleanDisplayName(t *testing.T) {
	for in, want := range map[string]string{
		"  小明  ":                "小明",
		"Alice":                 "Alice",
		"陳 小 明":                 "陳 小 明",
		"🐱 Octo":                "🐱 Octo",
		strings.Repeat("字", 30): strings.Repeat("字", 30),
	} {
		if got, ok := cleanDisplayName(in); !ok || got != want {
			t.Errorf("cleanDisplayName(%q) = %q, %v", in, got, ok)
		}
	}
	for _, bad := range []string{
		"", "   ",
		strings.Repeat("字", 31),
		"Kev​in",      // 零寬空白
		"‮nimda",      // 由右至左覆寫，看起來像 admin
		"line\nbreak", // 控制字元
		"tab\there",
		"bad\xffutf8",
	} {
		if got, ok := cleanDisplayName(bad); ok {
			t.Errorf("cleanDisplayName(%q) accepted as %q", bad, got)
		}
	}
}

func TestRename(t *testing.T) {
	e := newMeEnv(t)
	a := e.signInAs(t, auth.RoleUser, "active")
	b := e.signInAs(t, auth.RoleUser, "active")
	if w := e.send("PUT", "/api/v1/me/account", "", map[string]any{"display_name": "x"}); w.Code != http.StatusUnauthorized {
		t.Errorf("anonymous rename: %d", w.Code)
	}
	if w := e.call("PUT", "/api/v1/me/account", a, "https://evil.example"); w.Code != http.StatusForbidden {
		t.Errorf("cross-site rename: %d", w.Code)
	}
	if w := e.send("PUT", "/api/v1/me/account", a, map[string]any{"display_name": "Kev​in"}); w.Code != http.StatusBadRequest {
		t.Errorf("invisible characters: %d", w.Code)
	}
	w := e.send("PUT", "/api/v1/me/account", a, map[string]any{"display_name": "  新名字 "})
	if w.Code != http.StatusOK || decode[map[string]any](t, w)["display_name"] != "新名字" {
		t.Fatalf("rename: %d %s", w.Code, w.Body)
	}
	if me := decode[auth.User](t, e.send("GET", "/api/v1/me", a, nil)); me.DisplayName != "新名字" {
		t.Errorf("after rename /me = %q", me.DisplayName)
	}
	if me := decode[auth.User](t, e.send("GET", "/api/v1/me", b, nil)); me.DisplayName == "新名字" {
		t.Error("renamed another user too")
	}
	if n := e.count(t, `SELECT count(*) FROM app.audit_log WHERE action = 'account.rename'`); n != 1 {
		t.Errorf("audit rows = %d", n)
	}
	if w := e.send("PUT", "/api/v1/me/account", a, map[string]any{"display_name": "新名字"}); w.Code != http.StatusOK {
		t.Errorf("same name again: %d %s", w.Code, w.Body)
	}
	w = e.send("PUT", "/api/v1/me/account", a, map[string]any{"display_name": "第二個名字"})
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "rename_too_soon") {
		t.Errorf("second rename within cooldown: %d %s", w.Code, w.Body)
	}
	if acc := decode[map[string]any](t, e.send("GET", "/api/v1/me/account", a, nil)); acc["rename_after"] == nil {
		t.Error("account has no rename_after during cooldown")
	}
	if acc := decode[map[string]any](t, e.send("GET", "/api/v1/me/account", b, nil)); acc["rename_after"] != nil {
		t.Errorf("new account rename_after = %v", acc["rename_after"])
	}
	if _, err := e.db.Exec(`UPDATE app.users SET renamed_at = now() - interval '91 days'`); err != nil {
		t.Fatal(err)
	}
	if w := e.send("PUT", "/api/v1/me/account", a, map[string]any{"display_name": "第二個名字"}); w.Code != http.StatusOK {
		t.Errorf("rename after cooldown: %d %s", w.Code, w.Body)
	}
	if n := e.count(t, `SELECT count(*) FROM app.audit_log WHERE action = 'account.rename'`); n != 2 {
		t.Errorf("audit rows after second rename = %d", n)
	}
}
