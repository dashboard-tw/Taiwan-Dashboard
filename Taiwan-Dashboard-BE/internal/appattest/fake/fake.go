// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package fake builds App Attest data signed by a test root, for tests.
package fake

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"math/big"
	"sort"
	"testing"
	"time"
)

var (
	nonceOID          = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 8, 2}
	AAGUIDProduction  = append([]byte("appattest"), make([]byte, 7)...)
	AAGUIDDevelopment = []byte("appattestdevelop")
)

func CBOR(v any) []byte {
	head := func(major byte, n uint64) []byte {
		switch {
		case n < 24:
			return []byte{major<<5 | byte(n)}
		case n < 1<<8:
			return []byte{major<<5 | 24, byte(n)}
		case n < 1<<16:
			return []byte{major<<5 | 25, byte(n >> 8), byte(n)}
		default:
			return []byte{major<<5 | 26, byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)}
		}
	}
	switch x := v.(type) {
	case []byte:
		return append(head(2, uint64(len(x))), x...)
	case string:
		return append(head(3, uint64(len(x))), x...)
	case []any:
		out := head(4, uint64(len(x)))
		for _, e := range x {
			out = append(out, CBOR(e)...)
		}
		return out
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := head(5, uint64(len(x)))
		for _, k := range keys {
			out = append(out, CBOR(k)...)
			out = append(out, CBOR(x[k])...)
		}
		return out
	}
	panic("unsupported")
}

type Apple struct {
	Roots    *x509.CertPool
	inter    *x509.Certificate
	interKey *ecdsa.PrivateKey
}

func NewApple(t *testing.T) *Apple {
	t.Helper()
	rootKey, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test Root"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	rootDER, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &rootKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	root, _ := x509.ParseCertificate(rootDER)
	interKey, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	itpl := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "Test Intermediate"},
		NotBefore: tpl.NotBefore, NotAfter: tpl.NotAfter,
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	interDER, err := x509.CreateCertificate(rand.Reader, itpl, root, &interKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	inter, _ := x509.ParseCertificate(interDER)
	pool := x509.NewCertPool()
	pool.AddCert(root)
	return &Apple{Roots: pool, inter: inter, interKey: interKey}
}

type Device struct {
	Key   *ecdsa.PrivateKey
	KeyID []byte
}

func NewDevice() Device {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	p, _ := k.PublicKey.ECDH()
	id := sha256.Sum256(p.Bytes())
	return Device{Key: k, KeyID: id[:]}
}

type Options struct {
	AAGUID  []byte
	Counter uint32
	Nonce   []byte
	CredID  []byte
}

func (f *Apple) Attest(t *testing.T, d Device, appID string, clientDataHash []byte, o Options) []byte {
	t.Helper()
	if o.AAGUID == nil {
		o.AAGUID = AAGUIDProduction
	}
	if o.CredID == nil {
		o.CredID = d.KeyID
	}
	app := sha256.Sum256([]byte(appID))
	auth := append([]byte{}, app[:]...)
	auth = append(auth, 0x40)
	auth = binary.BigEndian.AppendUint32(auth, o.Counter)
	auth = append(auth, o.AAGUID...)
	auth = binary.BigEndian.AppendUint16(auth, uint16(len(o.CredID)))
	auth = append(auth, o.CredID...)
	nonce := o.Nonce
	if nonce == nil {
		h := sha256.New()
		h.Write(auth)
		h.Write(clientDataHash)
		nonce = h.Sum(nil)
	}
	ext, _ := asn1.Marshal(struct {
		Nonce []byte `asn1:"tag:1,explicit"`
	}{nonce})
	ltpl := &x509.Certificate{
		SerialNumber: big.NewInt(3), Subject: pkix.Name{CommonName: "device"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		ExtraExtensions: []pkix.Extension{{Id: nonceOID, Value: ext}},
	}
	leaf, err := x509.CreateCertificate(rand.Reader, ltpl, f.inter, &d.Key.PublicKey, f.interKey)
	if err != nil {
		t.Fatal(err)
	}
	return CBOR(map[string]any{
		"fmt":      "apple-appattest",
		"attStmt":  map[string]any{"x5c": []any{leaf, f.inter.Raw}, "receipt": []byte{1}},
		"authData": auth,
	})
}

func Assert(d Device, appID string, counter uint32, clientDataHash []byte) []byte {
	app := sha256.Sum256([]byte(appID))
	auth := append(app[:], 0x40)
	auth = binary.BigEndian.AppendUint32(auth, counter)
	h := sha256.New()
	h.Write(auth)
	h.Write(clientDataHash)
	digest := sha256.Sum256(h.Sum(nil))
	sig, _ := ecdsa.SignASN1(rand.Reader, d.Key, digest[:])
	return CBOR(map[string]any{"signature": sig, "authenticatorData": auth})
}

// AssertSingleHash 是舊的錯誤簽法，只雜湊一次，用來確認驗證會拒絕
func AssertSingleHash(d Device, appID string, counter uint32, clientDataHash []byte) []byte {
	app := sha256.Sum256([]byte(appID))
	auth := append(app[:], 0x40)
	auth = binary.BigEndian.AppendUint32(auth, counter)
	h := sha256.New()
	h.Write(auth)
	h.Write(clientDataHash)
	sig, _ := ecdsa.SignASN1(rand.Reader, d.Key, h.Sum(nil))
	return CBOR(map[string]any{"signature": sig, "authenticatorData": auth})
}
