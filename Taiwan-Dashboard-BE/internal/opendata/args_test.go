// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package opendata

import "testing"

func TestUsedArgs(t *testing.T) {
	if got := usedArgs(`SELECT 1`, []any{1, 2}); len(got) != 0 {
		t.Errorf("no placeholders: %v", got)
	}
	if got := usedArgs(`SELECT $1, $2 WHERE $4 > 0`, []any{1, 2, 3, 4, 5}); len(got) != 4 {
		t.Errorf("up to $4: %v", got)
	}
	if got := usedArgs(`SELECT $12`, []any{1}); len(got) != 1 {
		t.Errorf("more placeholders than args: %v", got)
	}
}
