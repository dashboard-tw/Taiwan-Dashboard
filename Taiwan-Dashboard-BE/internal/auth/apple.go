// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const appleIssuer = "https://appleid.apple.com"

type AppleConfig struct {
	ClientID, TeamID, KeyID, PrivateKey string
}

func (c AppleConfig) Enabled() bool {
	return c.ClientID != "" && c.TeamID != "" && c.KeyID != "" && c.PrivateKey != ""
}

func Apple(cfg AppleConfig) (*OAuthProvider, error) {
	key, err := parseAppleKey(cfg.PrivateKey)
	if err != nil {
		return nil, err
	}
	p := &OAuthProvider{
		Provider:    Provider{ID: "apple", Label: "使用 Apple 登入"},
		ClientID:    cfg.ClientID,
		AuthURL:     appleIssuer + "/auth/authorize",
		TokenURL:    appleIssuer + "/auth/token",
		Scopes:      []string{"name", "email"},
		ExtraParams: url.Values{"response_mode": {"form_post"}},
		NoPKCE:      true,
		FormPost:    true,
	}
	p.signIn = func(ctx context.Context, c *http.Client, code, redirectURI string, now time.Time) (Identity, error) {
		secret, err := appleClientSecret(key, cfg, now)
		if err != nil {
			return Identity{}, err
		}
		return appleExchange(ctx, c, p, secret, code, redirectURI, now)
	}
	return p, nil
}

func parseAppleKey(s string) (*ecdsa.PrivateKey, error) {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "BEGIN") {
		raw, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, errors.New("apple private key: not PEM or base64")
		}
		s = string(raw)
	}
	s = strings.ReplaceAll(s, `\n`, "\n")
	block, _ := pem.Decode([]byte(s))
	if block == nil {
		return nil, errors.New("apple private key: no PEM block")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("apple private key: %w", err)
	}
	ec, ok := k.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("apple private key: not an EC key")
	}
	return ec, nil
}

func appleClientSecret(key *ecdsa.PrivateKey, cfg AppleConfig, now time.Time) (string, error) {
	header, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": cfg.KeyID})
	claims, _ := json.Marshal(map[string]any{
		"iss": cfg.TeamID,
		"iat": now.Unix(),
		"exp": now.Add(5 * time.Minute).Unix(),
		"aud": appleIssuer,
		"sub": cfg.ClientID,
	})
	enc := base64.RawURLEncoding
	signing := enc.EncodeToString(header) + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, key, sum[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return signing + "." + enc.EncodeToString(sig), nil
}

type appleClaims struct {
	Iss           string `json:"iss"`
	Aud           string `json:"aud"`
	Sub           string `json:"sub"`
	Exp           int64  `json:"exp"`
	Email         string `json:"email"`
	EmailVerified any    `json:"email_verified"`
}

func appleExchange(ctx context.Context, c *http.Client, p *OAuthProvider, secret, code, redirectURI string, now time.Time) (Identity, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"client_id":     {p.ClientID},
		"client_secret": {secret},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return Identity{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	var body struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
	}
	if err := doJSON(c, req, &body); err != nil {
		return Identity{}, fmt.Errorf("apple token: %w", err)
	}
	if body.IDToken == "" {
		return Identity{}, fmt.Errorf("apple token: no id token (%s)", truncate(body.Error, 60))
	}
	parts := strings.Split(body.IDToken, ".")
	if len(parts) != 3 {
		return Identity{}, errors.New("apple token: malformed id token")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Identity{}, errors.New("apple token: bad id token payload")
	}
	var cl appleClaims
	if err := json.Unmarshal(raw, &cl); err != nil {
		return Identity{}, errors.New("apple token: bad id token claims")
	}
	if cl.Iss != appleIssuer || cl.Aud != p.ClientID {
		return Identity{}, errors.New("apple token: wrong issuer or audience")
	}
	if cl.Exp == 0 || now.Unix() > cl.Exp+60 {
		return Identity{}, errors.New("apple token: id token expired")
	}
	id := Identity{Subject: cl.Sub, Name: "Apple 使用者"}
	if v := fmt.Sprint(cl.EmailVerified); v == "true" {
		id.Email = cl.Email
	}
	return id, nil
}
