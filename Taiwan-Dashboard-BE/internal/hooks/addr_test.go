// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package hooks

import (
	"net"
	"testing"
)

func TestPublicIP(t *testing.T) {
	for s, want := range map[string]bool{
		"8.8.8.8": true, "2606:4700:4700::1111": true,
		"127.0.0.1": false, "10.1.2.3": false, "100.64.0.1": false, "169.254.169.254": false,
		"172.20.1.1": false, "::1": false, "::ffff:127.0.0.1": false, "64:ff9b::7f00:1": false,
		"2002:7f00:1::": false, "2001:0:4136:e378::": false, "fd00::1": false, "fe80::1": false,
		"0.0.0.0": false, "224.0.0.1": false,
	} {
		if got := PublicIP(net.ParseIP(s)); got != want {
			t.Errorf("PublicIP(%s) = %v", s, got)
		}
	}
	if PublicIP(net.IPv4(192, 168, 1, 1)) {
		t.Error("a home network address was allowed")
	}
}
