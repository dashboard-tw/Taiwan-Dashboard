// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

var errTurnstile = errors.New("turnstile verification failed")

func (a AuthDeps) turnstileOn() bool { return a.TurnstileSecret != "" && a.TurnstileSiteKey != "" }

func (a AuthDeps) verifyTurnstile(ctx context.Context, token, ip, action string) error {
	if !a.turnstileOn() {
		return nil
	}
	if token == "" || len(token) > 2048 {
		return errTurnstile
	}
	endpoint := a.turnstileURL
	if endpoint == "" {
		endpoint = turnstileVerifyURL
	}
	form := url.Values{"secret": {a.TurnstileSecret}, "response": {token}}
	if ip != "" {
		form.Set("remoteip", ip)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := a.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("siteverify status %d", res.StatusCode)
	}
	var out struct {
		Success  bool   `json:"success"`
		Action   string `json:"action"`
		Hostname string `json:"hostname"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return err
	}
	if !out.Success || out.Action != action || !a.turnstileHost(out.Hostname) {
		return errTurnstile
	}
	return nil
}

// turnstileHost accepts only the hostnames of this site's public origins.
func (a AuthDeps) turnstileHost(host string) bool {
	for _, o := range a.Origins {
		if u, err := url.Parse(o); err == nil && u.Hostname() != "" && strings.EqualFold(u.Hostname(), host) {
			return true
		}
	}
	return false
}

// TurnstileHeader carries the Turnstile token on account and permission changes.
const TurnstileHeader = "X-Turnstile-Token"

// turnstile checks the token of one protected surface. The action must match the frontend's lib/turnstile.ts.
func (a AuthDeps) turnstile(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !a.turnstileOn() || appSessionOf(c) != nil {
			return
		}
		if err := a.verifyTurnstile(c.Request.Context(), c.GetHeader(TurnstileHeader), c.ClientIP(), action); err != nil {
			if !errors.Is(err, errTurnstile) {
				slog.Error("turnstile", "error", err)
			}
			writeError(c, http.StatusForbidden, "turnstile_failed", "人機驗證沒有通過，請再試一次")
			return
		}
	}
}
