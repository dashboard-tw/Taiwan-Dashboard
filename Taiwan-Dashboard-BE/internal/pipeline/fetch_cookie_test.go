// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetcherKeepsCookiesAcrossRedirects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie("cdn"); err != nil {
			http.SetCookie(w, &http.Cookie{Name: "cdn", Value: "1", Path: "/"})
			http.Redirect(w, r, r.URL.Path, http.StatusPermanentRedirect)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	f := NewFetcher("test")
	f.Client.Transport = srv.Client().Transport
	b, err := f.Get(context.Background(), srv.URL+"/a.csv", srv.URL+"/a.csv")
	if err != nil || string(b) != "ok" {
		t.Fatalf("got %q, %v", b, err)
	}
}
