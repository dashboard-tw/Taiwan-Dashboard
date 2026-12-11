// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package arch

import (
	"go/build"
	"path/filepath"
	"strings"
	"testing"
)

const module = "dashboard.tw/backend/"

var serving = []string{"api", "mcpserver", "opendata", "screen", "auth", "notify", "hooks", "mail"}

func TestServingCodeDoesNotImportSources(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, start := range serving {
		path := []string{module + "internal/" + start}
		seen := map[string]bool{}
		var walk func(pkg string)
		walk = func(pkg string) {
			if seen[pkg] {
				return
			}
			seen[pkg] = true
			if strings.HasPrefix(pkg, module+"internal/sources") {
				t.Errorf("%s imports the data sources: %s", start, strings.Join(path, " -> "))
				return
			}
			p, err := build.ImportDir(filepath.Join(root, strings.TrimPrefix(pkg, module)), 0)
			if err != nil {
				t.Fatalf("%s: %v", pkg, err)
			}
			for _, imp := range p.Imports {
				if strings.HasPrefix(imp, module) {
					path = append(path, imp)
					walk(imp)
					path = path[:len(path)-1]
				}
			}
		}
		walk(path[0])
		if start == "api" && len(seen) < 10 {
			t.Errorf("%s: only %d packages checked", start, len(seen))
		}
	}
}
