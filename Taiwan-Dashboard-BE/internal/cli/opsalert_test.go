// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpsAlertPostsDiscordEmbed(t *testing.T) {
	var got struct {
		Embeds []struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		} `json:"embeds"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	opsAlertWith(srv.Client(), srv.URL)(context.Background(), "大量下載檔匯出或上傳失敗", "flight: 2026-11: upload: 503")
	if len(got.Embeds) != 1 || got.Embeds[0].Title != "大量下載檔匯出或上傳失敗" || got.Embeds[0].Description != "flight: 2026-11: upload: 503" {
		t.Fatalf("body = %+v", got)
	}
}

func TestOpsAlertDisabledWithoutWebhook(t *testing.T) {
	if opsAlert("") != nil {
		t.Fatal("want nil alert")
	}
}
