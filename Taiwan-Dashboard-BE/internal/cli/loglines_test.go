// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"bytes"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"testing"
)

func TestLineHandler(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(newLineHandler(&buf))
	log.With("dataset", "radar_image").Info("+1       資料 10:30    2.0s")
	log.With("dataset", "nhi_clinic").Error("失敗     3.0s", "error", errors.New("HTTP 503"))
	log.Warn("CWA_API_KEY is not set")
	log.Info("worker started", "pipelines", 12)

	stamp := regexp.MustCompile(`(?m)^\d\d:\d\d:\d\d  `)
	got := stamp.ReplaceAllString(buf.String(), "")
	want := strings.Join([]string{
		"radar_image          +1       資料 10:30    2.0s",
		`nhi_clinic           失敗     3.0s  error="HTTP 503"`,
		"警告  CWA_API_KEY is not set",
		"worker started  pipelines=12",
		"",
	}, "\n")
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
