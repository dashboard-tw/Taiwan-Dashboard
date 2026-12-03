// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package mcpserver

import (
	"strings"
	"testing"
)

func TestCleanOut(t *testing.T) {
	long := strings.Repeat("字", maxField+50)
	v, _, err := cleanOut(map[string]any{
		"rows": []map[string]any{{"name": "石門‮水庫\x07", "n": 1.5, "note": long}},
		"text": long,
	})
	if err != nil {
		t.Fatal(err)
	}
	m := v.(map[string]any)
	row := m["rows"].([]any)[0].(map[string]any)
	if row["name"] != "石門水庫" {
		t.Errorf("name = %q", row["name"])
	}
	if n := len([]rune(row["note"].(string))); n != maxField+1 {
		t.Errorf("note has %d runes", n)
	}
	if row["n"].(interface{ String() string }).String() != "1.5" {
		t.Errorf("n = %v", row["n"])
	}
	if m["text"] != long {
		t.Error("the fetch text was cut")
	}
	if got := cleanText("a\nb\tc", false); got != "a\nb\tc" {
		t.Errorf("newlines removed: %q", got)
	}
}
