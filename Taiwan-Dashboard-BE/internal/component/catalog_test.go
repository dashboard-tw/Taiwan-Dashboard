// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package component

import (
	"encoding/json"
	"testing"
)

func TestScopesWithoutQueriesIsEmptyList(t *testing.T) {
	b, err := json.Marshal((&Component{}).Scopes())
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "[]" {
		t.Fatalf("got %s, want []", b)
	}
}
