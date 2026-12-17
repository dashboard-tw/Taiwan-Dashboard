// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	avatarTTL     = 6 * time.Hour
	avatarMaxSize = 512 << 10
	avatarEntries = 5000
)

type avatarEntry struct {
	data  []byte
	ctype string
	at    time.Time
}

// avatarCache fetches Gravatar images on the server so browsers never contact Gravatar.
type avatarCache struct {
	base   string
	client *http.Client
	mu     sync.Mutex
	items  map[int64]avatarEntry
}

func newAvatarCache() *avatarCache {
	return &avatarCache{base: "https://gravatar.com/avatar/", client: &http.Client{Timeout: 5 * time.Second},
		items: map[int64]avatarEntry{}}
}

func gravatarHash(email string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(sum[:])
}

func (a *avatarCache) get(ctx context.Context, userID int64, email func() (string, error)) (avatarEntry, error) {
	a.mu.Lock()
	e, ok := a.items[userID]
	a.mu.Unlock()
	if ok && time.Since(e.at) < avatarTTL {
		return e, nil
	}
	addr, err := email()
	if err != nil {
		return avatarEntry{}, err
	}
	e = avatarEntry{at: time.Now()}
	if addr != "" {
		e.data, e.ctype, err = a.fetch(ctx, gravatarHash(addr))
		if err != nil {
			slog.Warn("gravatar", "error", err)
			return avatarEntry{}, nil
		}
	}
	a.mu.Lock()
	if len(a.items) >= avatarEntries {
		a.items = map[int64]avatarEntry{}
	}
	a.items[userID] = e
	a.mu.Unlock()
	return e, nil
}

func (a *avatarCache) fetch(ctx context.Context, hash string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.base+hash+"?s=160&d=404", nil)
	if err != nil {
		return nil, "", err
	}
	res, err := a.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, "", nil
	}
	ctype := res.Header.Get("Content-Type")
	switch {
	case res.StatusCode != http.StatusOK:
		return nil, "", &httpStatusError{res.StatusCode}
	case ctype != "image/png" && ctype != "image/jpeg" && ctype != "image/gif" && ctype != "image/webp":
		return nil, "", nil
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, avatarMaxSize+1))
	if err != nil || len(data) > avatarMaxSize {
		return nil, "", err
	}
	return data, ctype, nil
}

type httpStatusError struct{ code int }

func (e *httpStatusError) Error() string { return "gravatar status " + http.StatusText(e.code) }

func (h meHandlers) avatar(c *gin.Context) {
	u := h.user(c)
	e, err := h.avatars.get(c.Request.Context(), u.ID, func() (string, error) {
		return h.store.UserEmail(c.Request.Context(), u.ID)
	})
	if err != nil {
		meFail(c, err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	if e.data == nil {
		writeError(c, http.StatusNotFound, "no_avatar", "沒有頭像")
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, e.ctype, e.data)
}
