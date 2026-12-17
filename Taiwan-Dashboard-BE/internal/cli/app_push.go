// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"dashboard.tw/backend/internal/api"
	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/config"
	"dashboard.tw/backend/internal/push"
	"dashboard.tw/backend/internal/screen"
)

func pushEngine(ctx context.Context, cfg config.Config, appDB *sql.DB, svc *screen.Service) (*push.Engine, error) {
	if cfg.AppAttestAppID == "" && cfg.AppDevSecret == "" {
		return nil, nil
	}
	e := &push.Engine{DB: appDB, Source: push.ScreenSource{Svc: svc}}
	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, ForceAttemptHTTP2: true},
	}
	switch {
	case cfg.APNsKey != "" && cfg.APNsKeyID != "" && cfg.APNsTeamID != "":
		key, err := push.ParseP8(cfg.APNsKey)
		if err != nil {
			return nil, err
		}
		e.APNs = &push.APNs{KeyID: cfg.APNsKeyID, TeamID: cfg.APNsTeamID, Topic: cfg.APNsTopic, Key: key, Client: client}
		slog.Info("push: APNs enabled", "topic", cfg.APNsTopic)
	case cfg.APNsKey != "" || cfg.APNsKeyID != "" || cfg.APNsTeamID != "":
		return nil, errors.New("APNS_KEY, APNS_KEY_ID and APNS_TEAM_ID must all be set")
	}
	if cfg.FCMCredentials != "" {
		f, err := push.NewFCM(ctx, cfg.FCMCredentials, client)
		if err != nil {
			return nil, err
		}
		e.FCM = f
		slog.Info("push: FCM enabled", "project", f.ProjectID)
	}
	return e, nil
}

func appPush(e *push.Engine, svc *screen.Service, appDB *sql.DB) *api.AppPush {
	if e == nil {
		return nil
	}
	return &api.AppPush{Engine: e, Screen: svc, DB: appDB}
}

func appleVerifier(cfg config.Config) *auth.AppleVerifier {
	aud := cfg.AppleAppAudience
	if aud == "" {
		if _, bundle, ok := strings.Cut(cfg.AppAttestAppID, "."); ok {
			aud = bundle
		}
	}
	if aud == "" {
		return nil
	}
	return &auth.AppleVerifier{Audience: aud, Client: &http.Client{Timeout: 10 * time.Second}}
}
