// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"strconv"
	"testing"

	"dashboard.tw/backend/internal/auth"
)

func TestBadgeCodeAlphabet(t *testing.T) {
	for range 200 {
		code, err := newBadgeCode()
		if err != nil {
			t.Fatal(err)
		}
		if !badgeCodeRe.MatchString(code) {
			t.Fatalf("code %q does not match", code)
		}
	}
}

func TestPartnerBadgeLifecycle(t *testing.T) {
	e := newAdminEnv(t)
	admin := e.signInAs(t, auth.RoleAdmin, "active")

	w := e.send("POST", "/api/v1/admin/partners", admin, map[string]any{
		"name": "測試單位", "group": "data", "description": "提供資料", "url": "https://example.org/", "listed": true, "sort": 5,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	id := strconv.FormatInt(decode[struct{ ID int64 }](t, w).ID, 10)

	if w := e.send("POST", "/api/v1/admin/partners", admin, map[string]any{"name": "x", "group": "data", "url": "http://a"}); w.Code != http.StatusBadRequest {
		t.Errorf("http url accepted: %d", w.Code)
	}

	w = e.send("POST", "/api/v1/admin/partners/"+id+"/badges", admin, map[string]any{"kind": "data"})
	if w.Code != http.StatusCreated {
		t.Fatalf("issue: %d %s", w.Code, w.Body)
	}
	code := decode[struct{ Code string }](t, w).Code
	if !badgeCodeRe.MatchString(code) {
		t.Fatalf("code %q", code)
	}
	if w := e.send("POST", "/api/v1/admin/partners/"+id+"/badges", admin, map[string]any{"kind": "data"}); w.Code != http.StatusConflict {
		t.Errorf("second active badge of the same kind: %d", w.Code)
	}

	w = e.send("GET", "/api/v1/partners/badges/"+code, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("public badge: %d %s", w.Code, w.Body)
	}
	b := decode[publicBadgeOut](t, w)
	if b.Partner.Name != "測試單位" || b.Kind != "data" || b.RevokedAt != nil {
		t.Errorf("public badge = %+v", b)
	}
	if w := e.send("GET", "/api/v1/partners/badges/NOTACODE0000", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("unknown code: %d", w.Code)
	}

	list := decode[[]partnerRow](t, e.send("GET", "/api/v1/partners", "", nil))
	found := false
	for _, p := range list {
		if p.Name == "測試單位" {
			found = len(p.Badges) == 1 && p.Logo == ""
		}
	}
	if !found {
		t.Errorf("public list misses the new partner or its badge: %+v", list)
	}

	if w := e.send("POST", "/api/v1/admin/partner-badges/"+code+"/revoke", admin, map[string]any{"reason": "合作結束"}); w.Code != http.StatusNoContent {
		t.Fatalf("revoke: %d %s", w.Code, w.Body)
	}
	if w := e.send("POST", "/api/v1/admin/partner-badges/"+code+"/revoke", admin, map[string]any{"reason": ""}); w.Code != http.StatusNotFound {
		t.Errorf("revoking twice: %d", w.Code)
	}
	if b := decode[publicBadgeOut](t, e.send("GET", "/api/v1/partners/badges/"+code, "", nil)); b.RevokedAt == nil {
		t.Error("revoked badge still looks valid")
	}
	if w := e.send("POST", "/api/v1/admin/partners/"+id+"/badges", admin, map[string]any{"kind": "data"}); w.Code != http.StatusCreated {
		t.Errorf("re-issuing after revoke: %d", w.Code)
	}

	if w := e.send("DELETE", "/api/v1/admin/partners/"+id, admin, nil); w.Code != http.StatusConflict {
		t.Errorf("deleting a partner with badges: %d", w.Code)
	}
}

func TestPartnerMembersSeeTheirBadges(t *testing.T) {
	e := newAdminEnv(t)
	admin := e.signInAs(t, auth.RoleAdmin, "active")
	member := e.signInAs(t, auth.RoleUser, "active")
	other := e.signInAs(t, auth.RoleUser, "active")
	var memberID int64
	if err := e.db.QueryRow(`SELECT id FROM app.users ORDER BY id DESC OFFSET 1 LIMIT 1`).Scan(&memberID); err != nil {
		t.Fatal(err)
	}
	var pid int64
	if err := e.db.QueryRow(`SELECT id FROM app.partner WHERE name = 'NothingHost'`).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/admin/partners/" + strconv.FormatInt(pid, 10) + "/members"
	if w := e.send("POST", path, admin, map[string]any{"user_id": memberID}); w.Code != http.StatusNoContent {
		t.Fatalf("add member: %d %s", w.Code, w.Body)
	}

	mine := decode[[]partnerRow](t, e.send("GET", "/api/v1/me/partners", member, nil))
	if len(mine) != 1 || mine[0].Name != "NothingHost" || len(mine[0].Badges) != 1 || mine[0].Badges[0].Code != "ZPWFZJNREZPU" {
		t.Errorf("member sees %+v", mine)
	}
	if theirs := decode[[]partnerRow](t, e.send("GET", "/api/v1/me/partners", other, nil)); len(theirs) != 0 {
		t.Errorf("non-member sees %+v", theirs)
	}

	if w := e.send("DELETE", path+"/"+strconv.FormatInt(memberID, 10), admin, nil); w.Code != http.StatusNoContent {
		t.Fatalf("remove member: %d", w.Code)
	}
	if mine := decode[[]partnerRow](t, e.send("GET", "/api/v1/me/partners", member, nil)); len(mine) != 0 {
		t.Errorf("removed member still sees %+v", mine)
	}
}

func TestPartnerApplicationFlow(t *testing.T) {
	e := newAdminEnv(t)
	admin := e.signInAs(t, auth.RoleAdmin, "active")
	user := e.signInAs(t, auth.RoleUser, "active")
	form := func(name, kind string) map[string]any {
		return map[string]any{
			"org_type": "nonprofit", "name": name, "url": "https://opendata.example/", "intro": "整理開放資料的社群",
			"contact_name": "王小明", "contact_title": "", "contact_phone": "02-1234 5678", "kind": kind,
			"description": "提供縣市資料", "wants": "", "period": "long", "start_month": "2027-01", "badge_url": "",
			"listed": false, "agreed": true,
		}
	}
	apply := form("開放資料社", "data")
	bad := form("開放資料社", "data")
	bad["agreed"] = false
	if w := e.send("POST", "/api/v1/me/partner-applications", user, bad); w.Code != http.StatusBadRequest {
		t.Errorf("apply without agreeing: %d", w.Code)
	}
	bad = form("開放資料社", "data")
	bad["contact_name"] = " "
	if w := e.send("POST", "/api/v1/me/partner-applications", user, bad); w.Code != http.StatusBadRequest {
		t.Errorf("apply without a contact: %d", w.Code)
	}

	w := e.send("POST", "/api/v1/me/partner-applications", user, apply)
	if w.Code != http.StatusCreated {
		t.Fatalf("apply: %d %s", w.Code, w.Body)
	}
	first := strconv.FormatInt(decode[struct{ ID int64 }](t, w).ID, 10)
	if w := e.send("POST", "/api/v1/me/partner-applications", user, apply); w.Code != http.StatusConflict {
		t.Errorf("second pending application: %d", w.Code)
	}
	if w := e.send("POST", "/api/v1/me/partner-applications/"+first+"/withdraw", user, nil); w.Code != http.StatusNoContent {
		t.Fatalf("withdraw: %d", w.Code)
	}

	w = e.send("POST", "/api/v1/me/partner-applications", user, apply)
	second := strconv.FormatInt(decode[struct{ ID int64 }](t, w).ID, 10)
	if w := e.send("POST", "/api/v1/admin/partner-applications/"+second+"/approve", admin, map[string]any{"group": "nope"}); w.Code != http.StatusBadRequest {
		t.Errorf("approve with a bad group: %d", w.Code)
	}
	w = e.send("POST", "/api/v1/admin/partner-applications/"+second+"/approve", admin,
		map[string]any{"group": "data", "description": "提供縣市資料", "note": "歡迎"})
	if w.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", w.Code, w.Body)
	}
	got := decode[struct {
		PartnerID int64 `json:"partner_id"`
		Code      string
	}](t, w)
	if !badgeCodeRe.MatchString(got.Code) || got.PartnerID == 0 {
		t.Fatalf("approve result %+v", got)
	}
	if w := e.send("POST", "/api/v1/admin/partner-applications/"+second+"/reject", admin, map[string]any{"note": "x"}); w.Code != http.StatusConflict {
		t.Errorf("rejecting an approved application: %d", w.Code)
	}

	mine := decode[[]partnerRow](t, e.send("GET", "/api/v1/me/partners", user, nil))
	if len(mine) != 1 || mine[0].Name != "開放資料社" || mine[0].Listed || len(mine[0].Badges) != 1 || mine[0].Badges[0].Code != got.Code {
		t.Errorf("applicant sees %+v", mine)
	}
	apps := decode[[]partnerApplication](t, e.send("GET", "/api/v1/me/partner-applications", user, nil))
	if len(apps) != 2 || apps[0].Status != "approved" || apps[0].ReviewNote != "歡迎" || apps[0].BadgeCode != got.Code || apps[1].Status != "withdrawn" {
		t.Errorf("applications = %+v", apps)
	}

	w = e.send("POST", "/api/v1/me/partner-applications", user, form("x", "tech"))
	third := strconv.FormatInt(decode[struct{ ID int64 }](t, w).ID, 10)
	if w := e.send("POST", "/api/v1/admin/partner-applications/"+third+"/request-info", admin, map[string]any{"note": ""}); w.Code != http.StatusBadRequest {
		t.Errorf("request info without a note: %d", w.Code)
	}
	if w := e.send("POST", "/api/v1/admin/partner-applications/"+third+"/request-info", admin, map[string]any{"note": "請補充資料集"}); w.Code != http.StatusNoContent {
		t.Fatalf("request info: %d %s", w.Code, w.Body)
	}
	if w := e.send("POST", "/api/v1/me/partner-applications", user, apply); w.Code != http.StatusConflict {
		t.Errorf("new application while one needs info: %d", w.Code)
	}
	if apps := decode[[]partnerApplication](t, e.send("GET", "/api/v1/me/partner-applications", user, nil)); apps[0].Status != "needs_info" || apps[0].ReviewNote != "請補充資料集" {
		t.Errorf("after request info %+v", apps[0])
	}
	edit := form("x 團隊", "tech")
	if w := e.send("PUT", "/api/v1/me/partner-applications/"+third, user, edit); w.Code != http.StatusNoContent {
		t.Fatalf("update: %d %s", w.Code, w.Body)
	}
	if apps := decode[[]partnerApplication](t, e.send("GET", "/api/v1/me/partner-applications", user, nil)); apps[0].Status != "pending" || apps[0].Name != "x 團隊" || apps[0].UpdatedAt == nil {
		t.Errorf("after update %+v", apps[0])
	}
	if w := e.send("PUT", "/api/v1/me/partner-applications/"+second, user, edit); w.Code != http.StatusNotFound {
		t.Errorf("updating an approved application: %d", w.Code)
	}
	if w := e.send("POST", "/api/v1/admin/partner-applications/"+third+"/reject", admin, map[string]any{"note": " "}); w.Code != http.StatusBadRequest {
		t.Errorf("reject without a reason: %d", w.Code)
	}
	if w := e.send("POST", "/api/v1/admin/partner-applications/"+third+"/reject", admin, map[string]any{"note": "資料不足"}); w.Code != http.StatusNoContent {
		t.Errorf("reject: %d", w.Code)
	}
	if list := decode[[]partnerApplication](t, e.send("GET", "/api/v1/admin/partner-applications", admin, nil)); len(list) != 3 {
		t.Errorf("admin sees %d applications", len(list))
	}
}
