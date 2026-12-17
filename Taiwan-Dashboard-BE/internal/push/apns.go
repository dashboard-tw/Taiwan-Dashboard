// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Message is one notification for one device.
type Message struct {
	Token       string
	Sandbox     bool
	Title       string
	Body        string
	TemplateKey string
	EventKey    string
	Component   string
	County      string
	Sound       string
}

var (
	// ErrUnregistered means the token no longer works and the device should go.
	ErrUnregistered = errors.New("推播 token 已失效")
	// ErrNotConfigured means this platform has no keys on this server.
	ErrNotConfigured = errors.New("沒有設定這個平台的推播金鑰")
)

// RetryError is a failure worth trying again.
type RetryError struct {
	Err   error
	After time.Duration
}

func (e *RetryError) Error() string { return e.Err.Error() }
func (e *RetryError) Unwrap() error { return e.Err }

type Sender interface {
	Send(ctx context.Context, m Message) error
}

const (
	apnsProduction = "https://api.push.apple.com"
	apnsSandbox    = "https://api.sandbox.push.apple.com"
)

type APNs struct {
	KeyID   string
	TeamID  string
	Topic   string
	Key     *ecdsa.PrivateKey
	Client  *http.Client
	BaseURL string // tests only
	Now     func() time.Time

	mu      sync.Mutex
	jwt     string
	jwtTime time.Time
}

// ParseP8 reads an APNs .p8 key given as PEM text or as base64 of the PEM text.
func ParseP8(s string) (*ecdsa.PrivateKey, error) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "-----") {
		raw, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, errors.New("APNS_KEY is neither PEM nor base64")
		}
		s = string(raw)
	}
	block, _ := pem.Decode([]byte(s))
	if block == nil {
		return nil, errors.New("APNS_KEY has no PEM block")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("APNS_KEY: %w", err)
	}
	ec, ok := k.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("APNS_KEY is not an EC key")
	}
	return ec, nil
}

func (a *APNs) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

func (a *APNs) token() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	if a.jwt != "" && now.Sub(a.jwtTime) < 50*time.Minute {
		return a.jwt, nil
	}
	enc := base64.RawURLEncoding
	header, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": a.KeyID})
	claims, _ := json.Marshal(map[string]any{"iss": a.TeamID, "iat": now.Unix()})
	signing := enc.EncodeToString(header) + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, a.Key, sum[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	a.jwt, a.jwtTime = signing+"."+enc.EncodeToString(sig), now
	return a.jwt, nil
}

func collapseID(eventKey string) string {
	if len(eventKey) <= 64 {
		return eventKey
	}
	sum := sha256.Sum256([]byte(eventKey))
	return hex.EncodeToString(sum[:32])
}

func (a *APNs) Send(ctx context.Context, m Message) error {
	if a == nil || a.Key == nil {
		return ErrNotConfigured
	}
	base := a.BaseURL
	if base == "" {
		base = apnsProduction
		if m.Sandbox {
			base = apnsSandbox
		}
	}
	sound := m.Sound
	if sound == "" {
		sound = "default"
	}
	p := map[string]any{
		"aps": map[string]any{
			"alert":              map[string]string{"title": m.Title, "body": m.Body},
			"sound":              sound,
			"thread-id":          m.TemplateKey,
			"interruption-level": "active",
		},
		"template": m.TemplateKey,
	}
	if m.Component != "" {
		p["component"] = m.Component
	}
	if m.County != "" {
		p["county"] = m.County
	}
	payload, _ := json.Marshal(p)
	jwt, err := a.token()
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/3/device/"+m.Token, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("authorization", "bearer "+jwt)
	req.Header.Set("apns-topic", a.Topic)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-priority", "10")
	req.Header.Set("apns-expiration", strconv.FormatInt(a.now().Add(24*time.Hour).Unix(), 10))
	if m.EventKey != "" {
		req.Header.Set("apns-collapse-id", collapseID(m.EventKey))
	}
	res, err := a.Client.Do(req)
	if err != nil {
		return &RetryError{Err: err}
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	if res.StatusCode == http.StatusOK {
		return nil
	}
	var reason struct {
		Reason string `json:"reason"`
	}
	_ = json.Unmarshal(body, &reason)
	err = fmt.Errorf("APNs %d %s", res.StatusCode, reason.Reason)
	switch {
	case res.StatusCode == http.StatusGone,
		reason.Reason == "BadDeviceToken", reason.Reason == "Unregistered", reason.Reason == "DeviceTokenNotForTopic":
		return fmt.Errorf("%w: %v", ErrUnregistered, err)
	case reason.Reason == "ExpiredProviderToken":
		a.mu.Lock()
		a.jwt = ""
		a.mu.Unlock()
		return &RetryError{Err: err}
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500:
		return &RetryError{Err: err, After: retryAfter(res)}
	}
	return err
}

func retryAfter(res *http.Response) time.Duration {
	if s, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && s > 0 && s < 3600 {
		return time.Duration(s) * time.Second
	}
	return 0
}
