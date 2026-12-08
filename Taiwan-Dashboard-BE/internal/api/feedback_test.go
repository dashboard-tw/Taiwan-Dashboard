// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"dashboard.tw/backend/internal/auth"
)

func feedbackWith(key string, v any) map[string]any {
	m := map[string]any{"kind": "want", "title": "各縣市太陽光電設置容量", "body": "想看每個月的變化", "anonymous": false,
		"data_fields": "縣市、月份、容量", "identity": "一般民眾", "industry": "學生"}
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
		"long fields":    feedbackWith("data_fields", strings.Repeat("字", 501)),
		"bad identity":   feedbackWith("identity", "個人"),
		"bad industry":   feedbackWith("industry", "自由業"),
		"bad agency":     feedbackWith("suggested_agency", "某某局"),
		"phone in field": feedbackWith("data_fields", "0912345678"),
	} {
		if w := e.send("POST", "/api/v1/me/feedback", a, body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400 %s", name, w.Code, w.Body)
		}
	}

	opts := decode[struct{ Agencies, Identities, Industries []string }](t, e.send("GET", "/api/v1/feedback/options", "", nil))
	if len(opts.Agencies) < 100 || len(opts.Identities) != 4 || len(opts.Industries) < 80 {
		t.Errorf("options: %d %d %d", len(opts.Agencies), len(opts.Identities), len(opts.Industries))
	}
	in := feedbackWith("anonymous", true)
	in["suggested_agency"] = "經濟部能源署"
	in["dataset_name"] = "使用者不能填"
	in["data_fields"] = ""
	w := e.send("POST", "/api/v1/me/feedback", a, in)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	want := decode[struct{ ID int64 }](t, w).ID
	if d := decode[feedbackDetail](t, e.send("GET", "/api/v1/feedback/"+strconv.FormatInt(want, 10), "", nil)); d.DatasetName != "" || d.SuggestedAgency != "經濟部能源署" || d.Industry != "學生" {
		t.Errorf("want detail: %+v", d)
	}
	w = e.send("POST", "/api/v1/me/feedback", a, map[string]any{"kind": "issue", "title": "數字不對", "body": "臺中市少一區", "component": slug, "identity": "公司"})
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

	id := strconv.FormatInt(issue, 10)
	adminPath := "/api/v1/admin/feedback/" + id
	repliesPath := adminPath + "/replies"
	for _, r := range []struct{ method, path string }{
		{"GET", "/api/v1/admin/feedback"},
		{"GET", adminPath},
		{"PUT", adminPath},
		{"POST", repliesPath},
		{"PATCH", repliesPath + "/1"},
		{"GET", "/api/v1/admin/reply-signature"},
		{"PUT", "/api/v1/admin/reply-signature"},
	} {
		if w := e.send(r.method, r.path, a, map[string]any{"status": "done", "body": "x", "signature": "x"}); w.Code != http.StatusForbidden {
			t.Errorf("user %s %s: %d, want 403", r.method, r.path, w.Code)
		}
		if w := e.send(r.method, r.path, "", map[string]any{"body": "x"}); w.Code != http.StatusUnauthorized {
			t.Errorf("anonymous %s %s: %d, want 401", r.method, r.path, w.Code)
		}
	}
	if w := e.send("PUT", adminPath, admin, map[string]any{"status": "forwarded"}); w.Code != http.StatusBadRequest {
		t.Errorf("forwarded without agency: %d, want 400", w.Code)
	}
	if w := e.send("PUT", adminPath, admin, map[string]any{"status": "forwarded", "forwarded_to": []string{"環境部", " 環境部 ", "經濟部"}, "dataset_name": " 停水公告 "}); w.Code != http.StatusNoContent {
		t.Fatalf("forward: %d %s", w.Code, w.Body)
	}
	f := decode[feedbackDetail](t, e.send("GET", "/api/v1/feedback/"+id, "", nil))
	if f.Status != "forwarded" || len(f.ForwardedTo) != 2 || f.ForwardedAt == nil || f.DatasetName != "停水公告" || len(f.Replies) != 0 {
		t.Errorf("forwarded: %+v", f)
	}
	listMeta := func(query string) ([]feedbackItem, map[string]any) {
		t.Helper()
		w := e.send("GET", "/api/v1/feedback?"+query, "", nil)
		if w.Code != http.StatusOK {
			t.Fatalf("list %s: %d %s", query, w.Code, w.Body)
		}
		var out struct {
			Data []feedbackItem
			Meta map[string]any
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Data, out.Meta
	}
	if l, meta := listMeta("kind=issue&status=forwarded&agency=" + url.QueryEscape("經濟部")); len(l) != 1 || meta["total"] != float64(1) || len(meta["agencies"].([]any)) != 2 {
		t.Errorf("filter forwarded: %+v %v", l, meta)
	}
	if l, meta := listMeta("kind=issue&status=open"); len(l) != 0 || meta["total"] != float64(0) {
		t.Errorf("filter open: %+v %v", l, meta)
	}
	if l, _ := listMeta("kind=issue&agency=" + url.QueryEscape("交通部")); len(l) != 0 {
		t.Errorf("filter other agency: %+v", l)
	}
	e.send("PUT", "/api/v1/me/feedback/"+strconv.FormatInt(want, 10)+"/vote", b, nil)
	if l, _ := listMeta("sort=votes_desc"); len(l) < 2 || l[0].ID != want {
		t.Errorf("sort by votes: %+v", l)
	}
	for range 2 {
		if w := e.send("POST", "/api/v1/feedback/"+strconv.FormatInt(want, 10)+"/view", "", nil); w.Code != http.StatusNoContent {
			t.Errorf("view: %d %s", w.Code, w.Body)
		}
	}
	if l, _ := listMeta("sort=views_desc"); len(l) < 2 || l[0].ID != want || l[0].Views != 2 {
		t.Errorf("sort by views: %+v", l)
	}
	if l, _ := listMeta("sort=id_asc"); len(l) < 2 || l[0].ID > l[1].ID {
		t.Errorf("sort by id asc: %+v", l)
	}
	for _, bad := range []string{"sort=title", "status=closed", "agency=" + strings.Repeat("字", 41)} {
		if w := e.send("GET", "/api/v1/feedback?"+bad, "", nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", bad, w.Code)
		}
	}
	if all := decode[[]adminFeedback](t, e.send("GET", "/api/v1/admin/feedback", admin, nil)); len(all[0].Agencies) == 0 && len(all[1].Agencies) == 0 && len(all[2].Agencies) == 0 {
		t.Errorf("no suggested agencies: %+v", all)
	}
	if w := e.send("PUT", adminPath, admin, map[string]any{"status": "done"}); w.Code != http.StatusBadRequest {
		t.Errorf("done without reply: %d, want 400", w.Code)
	}

	if w := e.send("POST", repliesPath, admin, map[string]any{"body": " "}); w.Code != http.StatusBadRequest {
		t.Errorf("empty reply: %d, want 400", w.Code)
	}
	first := decode[struct{ ID int64 }](t, e.send("POST", repliesPath, admin, map[string]any{"body": "已轉交"})).ID
	sig := decode[struct{ Signature, Default string }](t, e.send("PUT", "/api/v1/admin/reply-signature", admin, map[string]any{"signature": " 臺灣儀表板 客服 "}))
	if sig.Signature != "臺灣儀表板 客服" || sig.Default != "臺灣儀表板" {
		t.Errorf("signature: %+v", sig)
	}
	if w := e.send("PUT", "/api/v1/admin/reply-signature", admin, map[string]any{"signature": strings.Repeat("字", 31)}); w.Code != http.StatusBadRequest {
		t.Errorf("long signature: %d, want 400", w.Code)
	}
	second := decode[struct{ ID int64 }](t, e.send("POST", repliesPath, admin, map[string]any{"body": "已修正"})).ID
	if w := e.send("PUT", adminPath, admin, map[string]any{"status": "done", "forwarded_to": []string{"環境部"}}); w.Code != http.StatusNoContent {
		t.Fatalf("done: %d %s", w.Code, w.Body)
	}
	d := decode[feedbackDetail](t, e.send("GET", "/api/v1/feedback/"+id, "", nil))
	if len(d.Replies) != 2 || d.Replies[0].Signature != "臺灣儀表板" || d.Replies[1].Signature != "臺灣儀表板 客服" ||
		d.Replies[1].Body != "已修正" || d.Status != "done" || d.RepliedAt == nil || d.Body != "臺中市少一區" || d.Identity != "" {
		t.Errorf("detail: %+v", d)
	}

	replyPath := func(rid int64) string { return repliesPath + "/" + strconv.FormatInt(rid, 10) }
	if w := e.send("PATCH", replyPath(first), admin, map[string]any{"body": "已轉交給環境部"}); w.Code != http.StatusNoContent {
		t.Fatalf("edit reply: %d %s", w.Code, w.Body)
	}
	if w := e.send("PATCH", replyPath(second), admin, map[string]any{"hidden": true}); w.Code != http.StatusNoContent {
		t.Fatalf("hide reply: %d", w.Code)
	}
	if w := e.send("PATCH", "/api/v1/admin/feedback/"+strconv.FormatInt(want, 10)+"/replies/"+strconv.FormatInt(first, 10), admin, map[string]any{"hidden": true}); w.Code != http.StatusNotFound {
		t.Errorf("reply of another feedback: %d, want 404", w.Code)
	}
	if w := e.send("PATCH", replyPath(first), admin, map[string]any{}); w.Code != http.StatusBadRequest {
		t.Errorf("empty patch: %d, want 400", w.Code)
	}
	d = decode[feedbackDetail](t, e.send("GET", "/api/v1/feedback/"+id, "", nil))
	if len(d.Replies) != 1 || d.Replies[0].Body != "已轉交給環境部" || d.Replies[0].EditedAt == nil || d.Replies[0].Hidden {
		t.Errorf("after edit and hide: %+v", d.Replies)
	}
	full := decode[adminFeedback](t, e.send("GET", adminPath, admin, nil))
	if len(full.Replies) != 2 || !full.Replies[1].Hidden {
		t.Errorf("admin detail replies: %+v", full.Replies)
	}

	if w := e.send("PUT", adminPath, admin, map[string]any{"status": "done", "hidden": true, "hidden_note": "重複"}); w.Code != http.StatusNoContent {
		t.Fatalf("hide: %d", w.Code)
	}
	if w := e.send("GET", "/api/v1/feedback/"+id, "", nil); w.Code != http.StatusNotFound {
		t.Errorf("hidden detail: %d, want 404", w.Code)
	}
	if w := e.send("GET", adminPath, admin, nil); w.Code != http.StatusOK {
		t.Errorf("admin hidden detail: %d, want 200", w.Code)
	}
	if w := e.send("PUT", "/api/v1/me/feedback/"+id+"/vote", b, nil); w.Code != http.StatusNotFound {
		t.Errorf("vote hidden: %d, want 404", w.Code)
	}
	all := decode[[]adminFeedback](t, e.send("GET", "/api/v1/admin/feedback", admin, nil))
	if len(all) != 3 || all[len(all)-1].UserName == "" {
		t.Errorf("admin list: %+v", all)
	}
}
