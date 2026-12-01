// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAlertSoundKind(t *testing.T) {
	for _, s := range []string{"quake", "other"} {
		if k, ok := alertSoundKind(s); !ok || k != s {
			t.Errorf("alertSoundKind(%q) = %q, %v", s, k, ok)
		}
	}
	for _, s := range []string{"", "../quake", "quake/../x", "QUAKE", "quake.mp3"} {
		if _, ok := alertSoundKind(s); ok {
			t.Errorf("alertSoundKind(%q) accepted", s)
		}
	}
}

func TestAlertSoundServe(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "alert-sound"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "alert-sound", "quake.mp3"), []byte("ID3"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret.mp3"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	registerAlertSounds(r.Group("/api"), dir)
	for path, want := range map[string]int{
		"/api/alert-sounds/quake":           http.StatusOK,
		"/api/alert-sounds/rain":            http.StatusNotFound,
		"/api/alert-sounds/..%2Fsecret":     http.StatusNotFound,
		"/api/alert-sounds/%2E%2E%2Fsecret": http.StatusNotFound,
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != want {
			t.Errorf("GET %s = %d, want %d", path, w.Code, want)
		}
	}
}
