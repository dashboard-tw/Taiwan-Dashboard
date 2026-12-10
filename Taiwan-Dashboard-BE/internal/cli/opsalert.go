// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"context"
	"log/slog"
	"net/http"

	"dashboard.tw/backend/internal/hooks"
)

func opsAlert(webhook string) func(context.Context, string, string) {
	if webhook == "" {
		return nil
	}
	return opsAlertWith(hooks.SafeClient(), webhook)
}

func opsAlertWith(c *http.Client, webhook string) func(context.Context, string, string) {
	return func(ctx context.Context, title, text string) {
		m := hooks.Message{Title: title, Text: text, Level: hooks.LevelError}
		if err := hooks.Send(ctx, c, "discord", hooks.Target{URL: webhook}, "ops", m); err != nil {
			slog.Warn("ops alert not sent", "error", err)
		}
	}
}
