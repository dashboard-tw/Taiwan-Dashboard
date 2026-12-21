// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// SendLive 送一則即時動態推播
func (a *APNs) SendLive(ctx context.Context, m LiveMessage) error {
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
	payload, err := json.Marshal(m.Payload)
	if err != nil {
		return err
	}
	jwt, err := a.token()
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/3/device/"+m.Token, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("authorization", "bearer "+jwt)
	req.Header.Set("apns-topic", a.Topic+".push-type.liveactivity")
	req.Header.Set("apns-push-type", "liveactivity")
	req.Header.Set("apns-priority", "10")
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
	case res.StatusCode == http.StatusGone, reason.Reason == "BadDeviceToken", reason.Reason == "Unregistered":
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
