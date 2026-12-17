// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestAvatarCache(t *testing.T) {
	known := gravatarHash("someone@example.com")
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Query().Get("d") != "404" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		switch strings.TrimPrefix(r.URL.Path, "/") {
		case known:
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("png"))
		case gravatarHash("html@example.com"):
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<p>"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	a := newAvatarCache()
	a.base, a.client = srv.URL+"/", srv.Client()
	ctx := context.Background()
	mail := func(s string) func() (string, error) { return func() (string, error) { return s, nil } }

	if gravatarHash(" SomeOne@Example.com ") != known {
		t.Error("hash is not normalised")
	}
	e, err := a.get(ctx, 1, mail("someone@example.com"))
	if err != nil || string(e.data) != "png" || e.ctype != "image/png" {
		t.Fatalf("found = %q %q %v", e.data, e.ctype, err)
	}
	if e, _ = a.get(ctx, 1, mail("someone@example.com")); string(e.data) != "png" || hits.Load() != 1 {
		t.Errorf("cache missed, hits = %d", hits.Load())
	}
	if e, _ = a.get(ctx, 2, mail("nobody@example.com")); e.data != nil {
		t.Error("missing avatar returned data")
	}
	if e, _ = a.get(ctx, 3, mail("html@example.com")); e.data != nil {
		t.Error("non-image accepted")
	}
	before := hits.Load()
	if e, _ = a.get(ctx, 4, mail("")); e.data != nil || hits.Load() != before {
		t.Error("account without email contacted Gravatar")
	}
}
