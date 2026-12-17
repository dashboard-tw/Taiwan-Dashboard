// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"log/slog"

	"dashboard.tw/backend/internal/api"
	"dashboard.tw/backend/internal/appattest"
	"dashboard.tw/backend/internal/config"
)

func appAccess(cfg config.Config, appDB *sql.DB) *api.AppAccess {
	if cfg.AppAttestAppID == "" && cfg.AppDevSecret == "" {
		return nil
	}
	a := &api.AppAccess{DevSecret: cfg.AppDevSecret, DB: appDB}
	if cfg.EmailKey != nil {
		h := hmac.New(sha256.New, cfg.EmailKey)
		h.Write([]byte("app-access-v1"))
		a.Secret = h.Sum(nil)
	} else {
		a.Secret = make([]byte, 32)
		_, _ = rand.Read(a.Secret)
		slog.Warn("EMAIL_KEY is not set: app tokens stop working after a restart")
	}
	if cfg.AppAttestAppID != "" {
		a.Verifier = &appattest.Verifier{
			AppID: cfg.AppAttestAppID, Roots: appattest.AppleRoots(), AllowDev: cfg.AppAttestAllowDev,
		}
		slog.Info("app attest enabled", "app", cfg.AppAttestAppID, "development", cfg.AppAttestAllowDev)
	}
	if cfg.AppDevSecret != "" {
		slog.Info("app dev tokens enabled")
	}
	return a
}
