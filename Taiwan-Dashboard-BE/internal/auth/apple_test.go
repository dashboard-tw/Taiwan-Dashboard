// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"
)

func pemOf(t *testing.T, key any) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func TestParseAppleKeyFormats(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := pemOf(t, key)
	for name, in := range map[string]string{
		"pem":         p,
		"escaped pem": strings.ReplaceAll(strings.TrimSpace(p), "\n", `\n`),
		"base64":      base64.StdEncoding.EncodeToString([]byte(p)),
	} {
		got, err := parseAppleKey(in)
		if err != nil || !got.Equal(key) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}

func TestParseAppleKeyRejectsBadInput(t *testing.T) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	for name, in := range map[string]string{
		"garbage": "not a key!",
		"rsa":     pemOf(t, rsaKey),
	} {
		if _, err := parseAppleKey(in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestAppleConfigEnabled(t *testing.T) {
	full := AppleConfig{ClientID: "a", TeamID: "b", KeyID: "c", PrivateKey: "d"}
	if !full.Enabled() {
		t.Error("full config not enabled")
	}
	full.KeyID = ""
	if full.Enabled() {
		t.Error("partial config enabled")
	}
}
