// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package auth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

const appleKeysURL = appleIssuer + "/auth/keys"

var ErrAppleToken = errors.New("apple identity token rejected")

type AppleVerifier struct {
	Audience string
	Client   *http.Client
	KeysURL  string
	Now      func() time.Time

	mu      sync.Mutex
	keys    map[string]*rsa.PublicKey
	fetched time.Time
}

func (v *AppleVerifier) now() time.Time {
	if v.Now != nil {
		return v.Now()
	}
	return time.Now()
}

func (v *AppleVerifier) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if k, ok := v.keys[kid]; ok && v.now().Sub(v.fetched) < 24*time.Hour {
		return k, nil
	}
	if !v.fetched.IsZero() && v.now().Sub(v.fetched) < time.Minute {
		if k, ok := v.keys[kid]; ok {
			return k, nil
		}
		return nil, fmt.Errorf("%w: unknown key", ErrAppleToken)
	}
	keys, err := v.fetch(ctx)
	if err != nil {
		return nil, err
	}
	v.keys, v.fetched = keys, v.now()
	if k, ok := keys[kid]; ok {
		return k, nil
	}
	return nil, fmt.Errorf("%w: unknown key", ErrAppleToken)
}

func (v *AppleVerifier) fetch(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	u := v.KeysURL
	if u == "" {
		u = appleKeysURL
	}
	c := v.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	var body struct {
		Keys []struct {
			Kid, Kty, Alg, N, E string
		} `json:"keys"`
	}
	if err := doJSON(c, req, &body); err != nil {
		return nil, fmt.Errorf("apple keys: %w", err)
	}
	out := map[string]*rsa.PublicKey{}
	for _, k := range body.Keys {
		if k.Kty != "RSA" {
			continue
		}
		n, err1 := base64.RawURLEncoding.DecodeString(k.N)
		e, err2 := base64.RawURLEncoding.DecodeString(k.E)
		if err1 != nil || err2 != nil || len(e) == 0 || len(e) > 4 {
			continue
		}
		out[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	if len(out) == 0 {
		return nil, errors.New("apple keys: none")
	}
	return out, nil
}

type appleNativeClaims struct {
	Iss           string `json:"iss"`
	Aud           any    `json:"aud"`
	Sub           string `json:"sub"`
	Exp           int64  `json:"exp"`
	Iat           int64  `json:"iat"`
	Nonce         string `json:"nonce"`
	Email         string `json:"email"`
	EmailVerified any    `json:"email_verified"`
}

func audienceHas(aud any, want string) bool {
	switch a := aud.(type) {
	case string:
		return a == want
	case []any:
		for _, x := range a {
			if s, ok := x.(string); ok && s == want {
				return true
			}
		}
	}
	return false
}

func NonceHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// Verify checks a Sign in with Apple identity token from the app. rawNonce is the value the app hashed into the request.
func (v *AppleVerifier) Verify(ctx context.Context, token, rawNonce string) (Identity, error) {
	bad := func(why string) (Identity, error) { return Identity{}, fmt.Errorf("%w: %s", ErrAppleToken, why) }
	if v.Audience == "" {
		return bad("no audience configured")
	}
	if len(token) > 4096 || rawNonce == "" || len(rawNonce) > 200 {
		return bad("malformed")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return bad("malformed")
	}
	enc := base64.RawURLEncoding
	hb, err1 := enc.DecodeString(parts[0])
	cb, err2 := enc.DecodeString(parts[1])
	sig, err3 := enc.DecodeString(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return bad("malformed")
	}
	var h struct{ Alg, Kid string }
	if json.Unmarshal(hb, &h) != nil || h.Alg != "RS256" || h.Kid == "" {
		return bad("algorithm")
	}
	key, err := v.key(ctx, h.Kid)
	if err != nil {
		return Identity{}, err
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], sig) != nil {
		return bad("signature")
	}
	var cl appleNativeClaims
	if json.Unmarshal(cb, &cl) != nil {
		return bad("claims")
	}
	now := v.now().Unix()
	switch {
	case cl.Iss != appleIssuer:
		return bad("issuer")
	case !audienceHas(cl.Aud, v.Audience):
		return bad("audience")
	case cl.Exp == 0 || now > cl.Exp:
		return bad("expired")
	case cl.Iat > now+60:
		return bad("issued in the future")
	case cl.Sub == "" || len(cl.Sub) > 200:
		return bad("subject")
	case subtle.ConstantTimeCompare([]byte(cl.Nonce), []byte(NonceHash(rawNonce))) != 1:
		return bad("nonce")
	}
	id := Identity{Subject: cl.Sub, Name: "Apple 使用者"}
	if fmt.Sprint(cl.EmailVerified) == "true" {
		id.Email = cl.Email
	}
	return id, nil
}
