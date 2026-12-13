// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import "testing"

func TestVerifiedBrand(t *testing.T) {
	cases := []struct {
		id       string
		metadata bool
		redirect []string
		want     string
	}{
		{"https://claude.ai/oauth/mcp-oauth-client-metadata", true, nil, "claude"},
		{"https://antigravity.google/oauth/client-metadata.json", true, nil, "antigravity"},
		{"https://chatgpt.com/oauth/client.json", true, nil, "chatgpt"},
		{"https://evil.example/claude.ai", true, nil, ""},
		{"https://claude.ai/oauth/mcp-oauth-client-metadata", false, []string{"https://evil.example/cb"}, ""},
		{"dcr-1", false, []string{"https://chatgpt.com/connector_platform_oauth_redirect"}, "chatgpt"},
		{"dcr-2", false, []string{"https://chatgpt.com/cb", "https://evil.example/cb"}, ""},
		{"dcr-3", false, []string{"https://vscode.dev/redirect", "http://127.0.0.1:33418"}, "vscode"},
		{"dcr-4", false, []string{"http://127.0.0.1:33418"}, ""},
		{"dcr-5", false, []string{"cursor://anysphere.cursor-mcp/oauth/callback"}, "cursor"},
		{"dcr-6", false, []string{"https://chatgpt.com.evil.example/cb"}, ""},
		{"dcr-7", false, nil, ""},
	}
	for _, c := range cases {
		if got := verifiedBrand(c.id, c.metadata, c.redirect); got != c.want {
			t.Errorf("verifiedBrand(%q, %v, %v) = %q, want %q", c.id, c.metadata, c.redirect, got, c.want)
		}
	}
}
