// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"dashboard.tw/backend/internal/config"
	"dashboard.tw/backend/internal/r2"
)

func r2Client(cfg config.Config) *r2.Client {
	if cfg.R2Endpoint == "" || cfg.R2Bucket == "" || cfg.R2AccessKeyID == "" || cfg.R2SecretAccessKey == "" {
		return nil
	}
	return &r2.Client{Endpoint: cfg.R2Endpoint, Bucket: cfg.R2Bucket, AccessKey: cfg.R2AccessKeyID, SecretKey: cfg.R2SecretAccessKey}
}
