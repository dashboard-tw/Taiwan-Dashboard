// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package appattest verifies Apple App Attest attestations and assertions.
package appattest

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/asn1"
	"encoding/binary"
	"errors"
	"time"
)

//go:embed apple_root.pem
var appleRootPEM []byte

// AppleRoots holds the Apple App Attestation Root CA.
func AppleRoots() *x509.CertPool {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(appleRootPEM) {
		panic("appattest: bad embedded root")
	}
	return pool
}

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

var (
	aaguidDevelopment = []byte("appattestdevelop")
	aaguidProduction  = append([]byte("appattest"), make([]byte, 7)...)
	nonceOID          = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 8, 2}
	ErrInvalid        = errors.New("appattest: verification failed")
)

// Verifier checks attestations for one app.
type Verifier struct {
	AppID    string
	Roots    *x509.CertPool
	AllowDev bool
	Now      func() time.Time
}

// Key is a verified device key.
type Key struct {
	PublicKey   *ecdsa.PublicKey
	Environment string
}

func (v *Verifier) now() time.Time {
	if v.Now != nil {
		return v.Now()
	}
	return time.Now()
}

// VerifyAttestation checks an attestation object for keyID made over clientDataHash.
func (v *Verifier) VerifyAttestation(keyID, attestation, clientDataHash []byte) (Key, error) {
	raw, err := decodeCBOR(attestation)
	if err != nil {
		return Key{}, ErrInvalid
	}
	obj, _ := raw.(map[string]any)
	if f, _ := obj["fmt"].(string); f != "apple-appattest" {
		return Key{}, ErrInvalid
	}
	authData, _ := obj["authData"].([]byte)
	stmt, _ := obj["attStmt"].(map[string]any)
	x5c, _ := stmt["x5c"].([]any)
	if len(authData) < 55 || len(x5c) < 2 {
		return Key{}, ErrInvalid
	}
	var certs []*x509.Certificate
	for _, c := range x5c {
		der, ok := c.([]byte)
		if !ok {
			return Key{}, ErrInvalid
		}
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			return Key{}, ErrInvalid
		}
		certs = append(certs, cert)
	}
	inter := x509.NewCertPool()
	for _, c := range certs[1:] {
		inter.AddCert(c)
	}
	leaf := certs[0]
	if _, err := leaf.Verify(x509.VerifyOptions{
		Roots: v.Roots, Intermediates: inter, CurrentTime: v.now(),
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}); err != nil {
		return Key{}, ErrInvalid
	}

	h := sha256.New()
	h.Write(authData)
	h.Write(clientDataHash)
	nonce := h.Sum(nil)
	var got []byte
	for _, ext := range leaf.Extensions {
		if ext.Id.Equal(nonceOID) {
			var seq struct {
				Nonce []byte `asn1:"tag:1,explicit"`
			}
			if _, err := asn1.Unmarshal(ext.Value, &seq); err != nil {
				return Key{}, ErrInvalid
			}
			got = seq.Nonce
		}
	}
	if !bytes.Equal(got, nonce) {
		return Key{}, ErrInvalid
	}

	pub, ok := leaf.PublicKey.(*ecdsa.PublicKey)
	if !ok || pub.Curve != elliptic.P256() {
		return Key{}, ErrInvalid
	}
	point, err := pub.ECDH()
	if err != nil {
		return Key{}, ErrInvalid
	}
	if sum := sha256.Sum256(point.Bytes()); !bytes.Equal(sum[:], keyID) {
		return Key{}, ErrInvalid
	}

	appHash := sha256.Sum256([]byte(v.AppID))
	if !bytes.Equal(authData[:32], appHash[:]) {
		return Key{}, ErrInvalid
	}
	if binary.BigEndian.Uint32(authData[33:37]) != 0 {
		return Key{}, ErrInvalid
	}
	env := ""
	switch aaguid := authData[37:53]; {
	case bytes.Equal(aaguid, aaguidProduction):
		env = EnvProduction
	case bytes.Equal(aaguid, aaguidDevelopment) && v.AllowDev:
		env = EnvDevelopment
	default:
		return Key{}, ErrInvalid
	}
	n := int(binary.BigEndian.Uint16(authData[53:55]))
	if len(authData) < 55+n || !bytes.Equal(authData[55:55+n], keyID) {
		return Key{}, ErrInvalid
	}
	return Key{PublicKey: pub, Environment: env}, nil
}

// VerifyAssertion checks an assertion made over clientDataHash and returns its counter.
// The counter must be greater than last.
func (v *Verifier) VerifyAssertion(pub *ecdsa.PublicKey, assertion, clientDataHash []byte, last uint32) (uint32, error) {
	raw, err := decodeCBOR(assertion)
	if err != nil {
		return 0, ErrInvalid
	}
	obj, _ := raw.(map[string]any)
	sig, _ := obj["signature"].([]byte)
	authData, _ := obj["authenticatorData"].([]byte)
	if len(sig) == 0 || len(authData) < 37 {
		return 0, ErrInvalid
	}
	h := sha256.New()
	h.Write(authData)
	h.Write(clientDataHash)
	digest := sha256.Sum256(h.Sum(nil))
	if !ecdsa.VerifyASN1(pub, digest[:], sig) {
		return 0, ErrInvalid
	}
	appHash := sha256.Sum256([]byte(v.AppID))
	if !bytes.Equal(authData[:32], appHash[:]) {
		return 0, ErrInvalid
	}
	counter := binary.BigEndian.Uint32(authData[33:37])
	if counter <= last {
		return 0, ErrInvalid
	}
	return counter, nil
}
