// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package appattest

import (
	"crypto/sha256"
	"errors"
	"testing"

	"dashboard.tw/backend/internal/appattest/fake"
)

const testAppID = "ABCDE12345.tw.example.app"

func TestAttestationAndAssertion(t *testing.T) {
	f := fake.NewApple(t)
	v := &Verifier{AppID: testAppID, Roots: f.Roots}
	d := fake.NewDevice()
	cdh := sha256.Sum256([]byte("challenge"))
	key, err := v.VerifyAttestation(d.KeyID, f.Attest(t, d, testAppID, cdh[:], fake.Options{}), cdh[:])
	if err != nil {
		t.Fatal(err)
	}
	if key.Environment != EnvProduction || !key.PublicKey.Equal(&d.Key.PublicKey) {
		t.Fatalf("key = %+v", key)
	}
	cdh2 := sha256.Sum256([]byte("second"))
	n, err := v.VerifyAssertion(key.PublicKey, fake.Assert(d, testAppID, 1, cdh2[:]), cdh2[:], 0)
	if err != nil || n != 1 {
		t.Fatalf("assertion = %d %v", n, err)
	}
	if _, err := v.VerifyAssertion(key.PublicKey, fake.Assert(d, testAppID, 1, cdh2[:]), cdh2[:], 1); !errors.Is(err, ErrInvalid) {
		t.Error("replayed counter accepted")
	}
	if _, err := v.VerifyAssertion(key.PublicKey, fake.Assert(d, "OTHER12345.tw.example.app", 2, cdh2[:]), cdh2[:], 1); err == nil {
		t.Error("other app accepted")
	}
	if _, err := v.VerifyAssertion(key.PublicKey, fake.Assert(fake.NewDevice(), testAppID, 2, cdh2[:]), cdh2[:], 1); err == nil {
		t.Error("other device accepted")
	}
	if _, err := v.VerifyAssertion(key.PublicKey, fake.Assert(d, testAppID, 2, cdh2[:]), cdh[:], 1); err == nil {
		t.Error("other client data accepted")
	}
	if _, err := v.VerifyAssertion(key.PublicKey, fake.AssertSingleHash(d, testAppID, 2, cdh2[:]), cdh2[:], 1); err == nil {
		t.Error("a signature over the nonce digest itself must be rejected")
	}
}

func TestAttestationRejects(t *testing.T) {
	f := fake.NewApple(t)
	d := fake.NewDevice()
	cdh := sha256.Sum256([]byte("challenge"))
	other := sha256.Sum256([]byte("other"))
	cases := map[string]func() (*Verifier, []byte, []byte, []byte){
		"wrong app": func() (*Verifier, []byte, []byte, []byte) {
			return &Verifier{AppID: testAppID, Roots: f.Roots}, d.KeyID, f.Attest(t, d, "X.tw.example.app", cdh[:], fake.Options{}), cdh[:]
		},
		"wrong challenge": func() (*Verifier, []byte, []byte, []byte) {
			return &Verifier{AppID: testAppID, Roots: f.Roots}, d.KeyID, f.Attest(t, d, testAppID, cdh[:], fake.Options{}), other[:]
		},
		"wrong key id": func() (*Verifier, []byte, []byte, []byte) {
			return &Verifier{AppID: testAppID, Roots: f.Roots}, fake.NewDevice().KeyID, f.Attest(t, d, testAppID, cdh[:], fake.Options{}), cdh[:]
		},
		"other root": func() (*Verifier, []byte, []byte, []byte) {
			return &Verifier{AppID: testAppID, Roots: fake.NewApple(t).Roots}, d.KeyID, f.Attest(t, d, testAppID, cdh[:], fake.Options{}), cdh[:]
		},
		"real apple root": func() (*Verifier, []byte, []byte, []byte) {
			return &Verifier{AppID: testAppID, Roots: AppleRoots()}, d.KeyID, f.Attest(t, d, testAppID, cdh[:], fake.Options{}), cdh[:]
		},
		"dev not allowed": func() (*Verifier, []byte, []byte, []byte) {
			return &Verifier{AppID: testAppID, Roots: f.Roots}, d.KeyID, f.Attest(t, d, testAppID, cdh[:], fake.Options{AAGUID: fake.AAGUIDDevelopment}), cdh[:]
		},
		"counter not zero": func() (*Verifier, []byte, []byte, []byte) {
			return &Verifier{AppID: testAppID, Roots: f.Roots}, d.KeyID, f.Attest(t, d, testAppID, cdh[:], fake.Options{Counter: 3}), cdh[:]
		},
		"bad nonce": func() (*Verifier, []byte, []byte, []byte) {
			return &Verifier{AppID: testAppID, Roots: f.Roots}, d.KeyID, f.Attest(t, d, testAppID, cdh[:], fake.Options{Nonce: make([]byte, 32)}), cdh[:]
		},
		"cred id mismatch": func() (*Verifier, []byte, []byte, []byte) {
			return &Verifier{AppID: testAppID, Roots: f.Roots}, d.KeyID, f.Attest(t, d, testAppID, cdh[:], fake.Options{CredID: make([]byte, 32)}), cdh[:]
		},
		"garbage": func() (*Verifier, []byte, []byte, []byte) {
			return &Verifier{AppID: testAppID, Roots: f.Roots}, d.KeyID, []byte{0xff, 0x00}, cdh[:]
		},
	}
	for name, mk := range cases {
		v, id, att, h := mk()
		if _, err := v.VerifyAttestation(id, att, h); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestDevelopmentEnvironment(t *testing.T) {
	f := fake.NewApple(t)
	d := fake.NewDevice()
	cdh := sha256.Sum256([]byte("c"))
	v := &Verifier{AppID: testAppID, Roots: f.Roots, AllowDev: true}
	key, err := v.VerifyAttestation(d.KeyID, f.Attest(t, d, testAppID, cdh[:], fake.Options{AAGUID: fake.AAGUIDDevelopment}), cdh[:])
	if err != nil || key.Environment != EnvDevelopment {
		t.Fatalf("key = %+v, err = %v", key, err)
	}
}

func TestAppleRootLoads(t *testing.T) {
	block := AppleRoots()
	if block == nil {
		t.Fatal("no root")
	}
}

func TestCBORLimits(t *testing.T) {
	for _, b := range [][]byte{{0x5a, 0xff, 0xff, 0xff, 0xff}, {0x9b, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, {0x81}, {0x01, 0x02}} {
		if _, err := decodeCBOR(b); err == nil {
			t.Errorf("%x decoded", b)
		}
	}
	deep := make([]byte, 40)
	for i := range deep {
		deep[i] = 0x81
	}
	if _, err := decodeCBOR(append(deep, 0x01)); err == nil {
		t.Error("deep nesting decoded")
	}
}
