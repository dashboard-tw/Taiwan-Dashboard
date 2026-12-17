// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/jwt"
)

const fcmScope = "https://www.googleapis.com/auth/firebase.messaging"

type FCM struct {
	ProjectID string
	Tokens    oauth2.TokenSource
	Client    *http.Client
	BaseURL   string // tests only
}

type serviceAccount struct {
	ProjectID   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

// NewFCM reads a Firebase service account JSON, given as text or as base64 of the text.
func NewFCM(ctx context.Context, credentials string, client *http.Client) (*FCM, error) {
	raw := strings.TrimSpace(credentials)
	if !strings.HasPrefix(raw, "{") {
		b, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, errors.New("FCM_CREDENTIALS is neither JSON nor base64")
		}
		raw = string(b)
	}
	var sa serviceAccount
	if err := json.Unmarshal([]byte(raw), &sa); err != nil {
		return nil, fmt.Errorf("FCM_CREDENTIALS: %w", err)
	}
	if sa.ProjectID == "" || sa.ClientEmail == "" || sa.PrivateKey == "" {
		return nil, errors.New("FCM_CREDENTIALS is missing project_id, client_email or private_key")
	}
	if sa.TokenURI == "" {
		sa.TokenURI = "https://oauth2.googleapis.com/token"
	}
	cfg := &jwt.Config{Email: sa.ClientEmail, PrivateKey: []byte(sa.PrivateKey), Scopes: []string{fcmScope}, TokenURL: sa.TokenURI}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, client)
	return &FCM{ProjectID: sa.ProjectID, Tokens: oauth2.ReuseTokenSource(nil, cfg.TokenSource(ctx)), Client: client}, nil
}

func (f *FCM) Send(ctx context.Context, m Message) error {
	if f == nil || f.Tokens == nil {
		return ErrNotConfigured
	}
	tok, err := f.Tokens.Token()
	if err != nil {
		return &RetryError{Err: fmt.Errorf("FCM token: %w", err)}
	}
	base := f.BaseURL
	if base == "" {
		base = "https://fcm.googleapis.com"
	}
	data := map[string]string{"template": m.TemplateKey}
	if m.Component != "" {
		data["component"] = m.Component
	}
	if m.County != "" {
		data["county"] = m.County
	}
	body, _ := json.Marshal(map[string]any{"message": map[string]any{
		"token":        m.Token,
		"notification": map[string]string{"title": m.Title, "body": m.Body},
		"data":         data,
		"android": map[string]any{
			"priority":     "high",
			"ttl":          "86400s",
			"collapse_key": m.TemplateKey,
			"notification": map[string]any{"tag": collapseID(m.EventKey), "channel_id": m.TemplateKey, "default_sound": true},
		},
	}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/projects/"+f.ProjectID+"/messages:send", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	tok.SetAuthHeader(req)
	res, err := f.Client.Do(req)
	if err != nil {
		return &RetryError{Err: err}
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(res.Body, 8192))
	if res.StatusCode == http.StatusOK {
		return nil
	}
	var e struct {
		Error struct {
			Status  string `json:"status"`
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.Unmarshal(out, &e)
	code := e.Error.Status
	for _, d := range e.Error.Details {
		if d.ErrorCode != "" {
			code = d.ErrorCode
		}
	}
	err = fmt.Errorf("FCM %d %s", res.StatusCode, code)
	switch {
	case code == "UNREGISTERED" || res.StatusCode == http.StatusNotFound:
		return fmt.Errorf("%w: %v", ErrUnregistered, err)
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500 || code == "UNAVAILABLE" || code == "INTERNAL":
		return &RetryError{Err: err, After: retryAfter(res)}
	}
	return err
}
