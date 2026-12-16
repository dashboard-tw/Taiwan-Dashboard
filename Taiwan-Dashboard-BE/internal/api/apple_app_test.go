// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAppleAppSiteAssociation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter(Deps{AppleAppID: "ABCDE12345.tw.example.app"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", aasaPath, nil))
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("aasa = %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	var body struct {
		Applinks struct {
			Details []struct {
				AppIDs     []string         `json:"appIDs"`
				Components []map[string]any `json:"components"`
			} `json:"details"`
		} `json:"applinks"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body.Applinks.Details) != 1 {
		t.Fatalf("body = %s", w.Body.String())
	}
	d := body.Applinks.Details[0]
	if d.AppIDs[0] != "ABCDE12345.tw.example.app" {
		t.Errorf("appIDs = %v", d.AppIDs)
	}
	last := d.Components[len(d.Components)-1]
	if last["/"] != "*" || last["exclude"] != nil {
		t.Errorf("last component = %v", last)
	}
	excluded := map[string]bool{}
	for _, c := range d.Components {
		if c["exclude"] == true {
			excluded[c["/"].(string)] = true
		}
	}
	for _, p := range []string{"/api/*", "/me/*", "/admin/*", "/auth/*", "/oauth/*", "/embed/*"} {
		if !excluded[p] {
			t.Errorf("%s is not excluded", p)
		}
	}
}

func TestAppleAppSiteAssociationNeedsValidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, id := range []string{"", "tw.example.app", "abc.tw.example.app"} {
		r := NewRouter(Deps{AppleAppID: id})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", aasaPath, nil))
		if w.Code == http.StatusOK {
			t.Errorf("%q: served", id)
		}
	}
}

func TestAppBanner(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html><head><title>t</title></head><body></body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	get := func(storeID, p string) string {
		r := gin.New()
		r.NoRoute(webHandler(dir, "", nil, appBannerMeta(storeID)))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		return w.Body.String()
	}
	const meta = `<meta name="apple-itunes-app" content="app-id=1234567890">`
	if !strings.Contains(get("1234567890", "/weather"), meta+"</head>") {
		t.Error("banner missing")
	}
	if strings.Contains(get("1234567890", "/admin"), "apple-itunes-app") {
		t.Error("banner on admin page")
	}
	for _, bad := range []string{"", "12ab", `1"><script>`} {
		if strings.Contains(get(bad, "/"), "apple-itunes-app") {
			t.Errorf("%q: banner shown", bad)
		}
	}
}

func TestAndroidAssetLinks(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fp := strings.TrimSuffix(strings.Repeat("ab:", 32), ":")
	r := NewRouter(Deps{AndroidPackage: "tw.example.app", AndroidCertSHA256: fp})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", assetLinksPath, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("assetlinks = %d", w.Code)
	}
	var body []struct {
		Relation []string `json:"relation"`
		Target   struct {
			Namespace   string   `json:"namespace"`
			PackageName string   `json:"package_name"`
			Certs       []string `json:"sha256_cert_fingerprints"`
		} `json:"target"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body) != 1 {
		t.Fatalf("body = %s", w.Body.String())
	}
	tg := body[0].Target
	if tg.Namespace != "android_app" || tg.PackageName != "tw.example.app" || len(tg.Certs) != 1 || tg.Certs[0] != strings.ToUpper(fp) {
		t.Errorf("target = %+v", tg)
	}
}

func TestAndroidAssetLinksNeedsValidConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fp := strings.TrimSuffix(strings.Repeat("AB:", 32), ":")
	for _, c := range [][2]string{{"", fp}, {"tw.example.app", ""}, {"tw.example.app", "AB:CD"}, {"Bad Package", fp}} {
		r := NewRouter(Deps{AndroidPackage: c[0], AndroidCertSHA256: c[1]})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", assetLinksPath, nil))
		if w.Code == http.StatusOK {
			t.Errorf("%v: served", c)
		}
	}
}
