// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"

	"dashboard.tw/backend/internal/pipeline"
)

// lineHandler 把 worker 的日誌寫成「時間  資料集  內容」的短行
type lineHandler struct {
	mu      *sync.Mutex
	w       io.Writer
	dataset string
	attrs   []slog.Attr
	prefix  string
}

func newLineHandler(w io.Writer) *lineHandler {
	return &lineHandler{mu: &sync.Mutex{}, w: w}
}

func (h *lineHandler) Enabled(_ context.Context, l slog.Level) bool { return l >= slog.LevelInfo }

func (h *lineHandler) WithAttrs(as []slog.Attr) slog.Handler {
	n := *h
	n.attrs = append([]slog.Attr(nil), h.attrs...)
	for _, a := range as {
		if a.Key == "dataset" && h.prefix == "" {
			n.dataset = a.Value.String()
			continue
		}
		a.Key = h.prefix + a.Key
		n.attrs = append(n.attrs, a)
	}
	return &n
}

func (h *lineHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	n := *h
	n.prefix = h.prefix + name + "."
	return &n
}

func (h *lineHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString(r.Time.In(pipeline.Taipei).Format("15:04:05"))
	b.WriteString("  ")
	dataset := h.dataset
	var rest []string
	add := func(a slog.Attr) {
		if a.Key == "dataset" && dataset == "" {
			dataset = a.Value.String()
			return
		}
		rest = append(rest, fmt.Sprintf("%s=%s", a.Key, quote(a.Value.String())))
	}
	for _, a := range h.attrs {
		add(a)
	}
	r.Attrs(func(a slog.Attr) bool {
		a.Key = h.prefix + a.Key
		add(a)
		return true
	})
	switch {
	case dataset != "":
	case r.Level >= slog.LevelError:
		b.WriteString("錯誤  ")
	case r.Level >= slog.LevelWarn:
		b.WriteString("警告  ")
	}
	if dataset != "" {
		fmt.Fprintf(&b, "%-20s ", dataset)
	}
	b.WriteString(r.Message)
	for _, s := range rest {
		b.WriteString("  ")
		b.WriteString(s)
	}
	b.WriteByte('\n')
	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.w, b.String())
	return err
}

func quote(s string) string {
	if s == "" || strings.ContainsAny(s, " \t\n\"=") {
		return fmt.Sprintf("%q", s)
	}
	return s
}
