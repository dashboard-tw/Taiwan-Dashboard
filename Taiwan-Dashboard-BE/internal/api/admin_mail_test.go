// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"testing"

	"dashboard.tw/backend/internal/auth"
)

func TestAdminMailQueuePages(t *testing.T) {
	e := newOpenEnv(t)
	admin := e.signInAs(t, auth.RoleAdmin, "active")
	user := e.signInAs(t, auth.RoleUser, "active")
	if _, err := e.db.Exec(`
		INSERT INTO app.mail_queue (template, user_id, status)
		SELECT CASE WHEN g % 2 = 0 THEN 'welcome' ELSE 'login_new_device' END,
		       (SELECT min(id) FROM app.users),
		       CASE WHEN g % 5 = 0 THEN 'failed' ELSE 'sent' END
		  FROM generate_series(1, 32) g`); err != nil {
		t.Fatal(err)
	}
	type page struct {
		Recent []queuedMail `json:"recent"`
		Total  int          `json:"total"`
		Page   int          `json:"page"`
		Pages  int          `json:"pages"`
	}
	if w := e.send("GET", "/api/v1/admin/mail-queue", user, nil); w.Code != http.StatusForbidden {
		t.Errorf("user reading the queue: %d, want 403", w.Code)
	}
	got := decode[page](t, e.send("GET", "/api/v1/admin/mail-queue?page=3", admin, nil))
	if got.Total != 32 || got.Pages != 3 || got.Page != 3 || len(got.Recent) != 2 {
		t.Errorf("page 3: total %d pages %d page %d rows %d", got.Total, got.Pages, got.Page, len(got.Recent))
	}
	got = decode[page](t, e.send("GET", "/api/v1/admin/mail-queue?status=failed&template=welcome", admin, nil))
	if got.Total != 3 {
		t.Errorf("failed welcome mails: %d, want 3", got.Total)
	}
	for _, m := range got.Recent {
		if m.Status != "failed" || m.Template != "welcome" {
			t.Errorf("filtered row: %+v", m)
		}
	}
	if w := e.send("GET", "/api/v1/admin/mail-queue?status=x", admin, nil); w.Code != http.StatusBadRequest {
		t.Errorf("bad status: %d, want 400", w.Code)
	}
}
