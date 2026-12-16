// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestServeTerrain(t *testing.T) {
	gin.SetMode(gin.TestMode)
	base := t.TempDir()
	web := filepath.Join(base, "web")
	tile := filepath.Join(base, "terrain", "11", "1712", "873.png")
	if err := os.MkdirAll(filepath.Dir(tile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(web, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tile, []byte("tile"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.NoRoute(webHandler(web, "", nil, ""))
	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		return w
	}

	if w := get("/assets/terrain/11/1712/873.png"); w.Code != 200 || w.Body.String() != "tile" {
		t.Errorf("existing tile: %d %q", w.Code, w.Body.String())
	}
	w := get("/assets/terrain/11/1700/800.png")
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("sea tile: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	img, err := png.Decode(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if r, g, b, _ := img.At(10, 10).RGBA(); r>>8 != 128 || g != 0 || b != 0 {
		t.Errorf("sea tile is not 0 m: %d %d %d", r>>8, g, b)
	}
	for _, p := range []string{"/assets/terrain/../web/x.png", "/assets/terrain/20/1/1.png", "/assets/terrain/a/b/c.png"} {
		if w := get(p); w.Code != 404 {
			t.Errorf("%s = %d", p, w.Code)
		}
	}
}
