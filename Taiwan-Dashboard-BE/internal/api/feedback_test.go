// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"dashboard.tw/backend/internal/auth"
)

func feedbackWith(key string, v any) map[string]any {
	m := map[string]any{"kind": "want", "title": "各縣市太陽光電設置容量", "body": "想看每個月的變化", "anonymous": false}
	m[key] = v
	return m
}

func TestFeedback(t *testing.T) {
	e := newMeEnv(t)
	a := e.signInAs(t, auth.RoleUser, "active")
	b := e.signInAs(t, auth.RoleUser, "active")
	admin := e.signInAs(t, auth.RoleAdmin, "active")
	var slug string
	if err := e.db.QueryRow(`SELECT slug FROM app.component WHERE status = 'published' ORDER BY slug LIMIT 1`).Scan(&slug); err != nil {
		t.Fatal(err)
	}

	if w := e.send("POST", "/api/v1/me/feedback", "", feedbackWith("kind", "want")); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d, want 401", w.Code)
	}
	for name, body := range map[string]any{
		"bad kind":       feedbackWith("kind", "bug"),
		"no title":       feedbackWith("title", " "),
		"long title":     feedbackWith("title", strings.Repeat("字", 61)),
		"hidden char":    feedbackWith("title", "a​b"),
		"no body":        feedbackWith("body", ""),
		"long body":      feedbackWith("body", strings.Repeat("字", 1001)),
		"email":          feedbackWith("body", "請寄到 someone@example.com"),
		"phone":          feedbackWith("body", "打 0912-345-678 給我"),
		"issue no chart": feedbackWith("kind", "issue"),
		"unknown chart":  map[string]any{"kind": "issue", "title": "x", "body": "y", "component": "no-such-chart"},
		"unknown field":  feedbackWith("user_id", 1),
	} {
		if w := e.send("POST", "/api/v1/me/feedback", a, body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400 %s", name, w.Code, w.Body)
		}
	}

	w := e.send("POST", "/api/v1/me/feedback", a, feedbackWith("anonymous", true))
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	want := decode[struct{ ID int64 }](t, w).ID
	w = e.send("POST", "/api/v1/me/feedback", a, map[string]any{"kind": "issue", "title": "數字不對", "body": "臺中市少一區", "component": slug})
	if w.Code != http.StatusCreated {
		t.Fatalf("create issue: %d %s", w.Code, w.Body)
	}
	issue := decode[struct{ ID int64 }](t, w).ID
	e.send("POST", "/api/v1/me/feedback", a, feedbackWith("title", "第三則"))
	if w := e.send("POST", "/api/v1/me/feedback", a, feedbackWith("title", "第四則")); w.Code != http.StatusTooManyRequests {
		t.Errorf("fourth today: %d, want 429", w.Code)
	}

	w = e.send("GET", "/api/v1/feedback?kind=want", "", nil)
	list := decode[[]feedbackItem](t, w)
	if w.Code != http.StatusOK || len(list) != 2 {
		t.Fatalf("list: %d %d items", w.Code, len(list))
	}
	if list[1].ID != want || list[1].Author != nil {
		t.Errorf("anonymous author shown: %+v", list[1])
	}
	w = e.send("GET", "/api/v1/feedback?q=臺中", "", nil)
	if l := decode[[]feedbackItem](t, w); len(l) != 1 || l[0].ID != issue || l[0].ComponentName == "" {
		t.Errorf("search body: %+v", l)
	}
	if w := e.send("GET", "/api/v1/feedback?kind=all", "", nil); w.Code != http.StatusBadRequest {
		t.Errorf("bad kind: %d", w.Code)
	}

	path := "/api/v1/me/feedback/" + strconv.FormatInt(want, 10) + "/vote"
	e.send("PUT", path, b, nil)
	w = e.send("PUT", path, b, nil)
	if got := decode[struct{ Votes int }](t, w).Votes; got != 1 {
		t.Errorf("double vote counts %d", got)
	}
	if ids := decode[[]int64](t, e.send("GET", "/api/v1/me/feedback-votes", b, nil)); len(ids) != 1 || ids[0] != want {
		t.Errorf("my votes: %v", ids)
	}
	w = e.send("DELETE", path, b, nil)
	if got := decode[struct{ Votes int }](t, w).Votes; got != 0 {
		t.Errorf("unvote leaves %d", got)
	}

	adminPath := "/api/v1/admin/feedback/" + strconv.FormatInt(issue, 10)
	if w := e.send("PUT", adminPath, a, map[string]any{"status": "done", "reply": "已修正"}); w.Code != http.StatusForbidden {
		t.Errorf("user replies: %d, want 403", w.Code)
	}
	if w := e.send("PUT", adminPath, admin, map[string]any{"status": "forwarded", "reply": ""}); w.Code != http.StatusBadRequest {
		t.Errorf("forwarded without agency: %d, want 400", w.Code)
	}
	if w := e.send("PUT", adminPath, admin, map[string]any{"status": "forwarded", "forwarded_to": []string{"環境部", " 環境部 ", "經濟部"}}); w.Code != http.StatusNoContent {
		t.Fatalf("forward: %d %s", w.Code, w.Body)
	}
	f := decode[feedbackDetail](t, e.send("GET", "/api/v1/feedback/"+strconv.FormatInt(issue, 10), "", nil))
	if f.Status != "forwarded" || len(f.ForwardedTo) != 2 || f.ForwardedAt == nil {
		t.Errorf("forwarded: %+v", f)
	}
	if all := decode[[]adminFeedback](t, e.send("GET", "/api/v1/admin/feedback", admin, nil)); len(all[0].Agencies) == 0 && len(all[1].Agencies) == 0 && len(all[2].Agencies) == 0 {
		t.Errorf("no suggested agencies: %+v", all)
	}
	if w := e.send("PUT", adminPath, admin, map[string]any{"status": "done", "reply": ""}); w.Code != http.StatusBadRequest {
		t.Errorf("done without reply: %d, want 400", w.Code)
	}
	if w := e.send("PUT", adminPath, admin, map[string]any{"status": "done", "reply": "已修正"}); w.Code != http.StatusNoContent {
		t.Fatalf("reply: %d %s", w.Code, w.Body)
	}
	d := decode[feedbackDetail](t, e.send("GET", "/api/v1/feedback/"+strconv.FormatInt(issue, 10), "", nil))
	if d.Reply != "已修正" || d.Status != "done" || d.RepliedAt == nil || d.Body != "臺中市少一區" {
		t.Errorf("detail: %+v", d)
	}

	if w := e.send("PUT", adminPath, admin, map[string]any{"status": "done", "reply": "已修正", "hidden": true, "hidden_note": "重複"}); w.Code != http.StatusNoContent {
		t.Fatalf("hide: %d", w.Code)
	}
	if w := e.send("GET", "/api/v1/feedback/"+strconv.FormatInt(issue, 10), "", nil); w.Code != http.StatusNotFound {
		t.Errorf("hidden detail: %d, want 404", w.Code)
	}
	if w := e.send("PUT", "/api/v1/me/feedback/"+strconv.FormatInt(issue, 10)+"/vote", b, nil); w.Code != http.StatusNotFound {
		t.Errorf("vote hidden: %d, want 404", w.Code)
	}
	all := decode[[]adminFeedback](t, e.send("GET", "/api/v1/admin/feedback", admin, nil))
	if len(all) != 3 || all[len(all)-1].UserName == "" {
		t.Errorf("admin list: %+v", all)
	}
}
