// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/mcpserver"
	"dashboard.tw/backend/internal/opendata"
	"dashboard.tw/backend/internal/screen"
)

type mcpMeter struct {
	store  *auth.Store
	limits *keyLimits
}

func (m mcpMeter) Admit(ctx context.Context, req *mcp.CallToolRequest) (mcpserver.Charge, error) {
	var owner *auth.KeyOwner
	if req != nil && req.Extra != nil && req.Extra.TokenInfo != nil {
		owner, _ = req.Extra.TokenInfo.Extra["owner"].(*auth.KeyOwner)
	}
	if owner == nil {
		return nil, mcpserver.UserErrorf("this tool needs an API credential")
	}
	ctx = context.WithoutCancel(ctx)
	reject := func() {
		if err := m.store.RejectAPIKey(ctx, owner); err != nil {
			slog.Error("count rejected mcp call", "error", err)
		}
	}
	if ok, wait := m.limits.allow(owner); !ok {
		reject()
		return nil, mcpserver.UserErrorf("per-minute API limit (%d) reached; retry in %d seconds", owner.Tier.PerMinute, int(wait.Seconds())+1)
	}
	if !m.limits.enter(owner) {
		reject()
		return nil, mcpserver.UserErrorf("too many requests at once; at most %d may run at the same time", MaxConcurrent)
	}
	used, ok, err := m.store.UseAPIKey(ctx, owner)
	if err != nil {
		m.limits.leave(owner)
		slog.Error("count mcp call", "error", err)
		return nil, mcpserver.UserErrorf("internal error, please retry later")
	}
	if !ok {
		m.limits.leave(owner)
		reject()
		if used.Bytes >= owner.Tier.BytesPerDay {
			return nil, mcpserver.UserErrorf("today's API traffic (%d MB) is used up; it resets at midnight Taiwan time. search, list_datasets and describe_dataset still work", owner.Tier.BytesPerDay>>20)
		}
		return nil, mcpserver.UserErrorf("today's API requests (%d) are used up; they reset at midnight Taiwan time. search, list_datasets and describe_dataset still work", owner.Tier.PerDay)
	}
	return &mcpCharge{ctx: ctx, m: m, owner: owner, used: used}, nil
}

type mcpCharge struct {
	ctx   context.Context
	m     mcpMeter
	owner *auth.KeyOwner
	used  auth.Usage
	once  sync.Once
}

func (c *mcpCharge) Traffic(bytes int) {
	if err := c.m.store.AddTraffic(c.ctx, c.owner, int64(bytes)); err != nil {
		slog.Error("count mcp traffic", "error", err)
	}
	c.m.limits.notify.UsageHigh(c.owner.UserID, auth.Usage{Requests: c.used.Requests, Bytes: c.used.Bytes + int64(bytes)}, c.owner.Tier)
}

func (c *mcpCharge) Release() {
	c.once.Do(func() { c.m.limits.leave(c.owner) })
}

func registerMCP(r *gin.Engine, store *auth.Store, open *opendata.Service, scr *screen.Service, limits *keyLimits,
	spec opendata.SpecOptions, site, version string) {
	openAPI := func(ctx context.Context) map[string]any {
		o := spec
		o.Names = map[string]string{}
		if list, err := open.List(ctx); err == nil {
			for _, s := range list {
				o.Names[s.ID] = s.Name
			}
		}
		return opendata.OpenAPI(o)
	}
	srv := mcpserver.New(mcpserver.Deps{Open: open, Screen: scr, Site: site, Version: version,
		Meter: mcpMeter{store: store, limits: limits}, OpenAPI: openAPI})
	h := mcpserver.Handler(srv, mcpserver.HTTPOptions{
		Verify: func(ctx context.Context, token string, _ *http.Request) (*mcpauth.TokenInfo, error) {
			var o *auth.KeyOwner
			var err error
			if id, secret, ok := strings.Cut(token, ":"); ok {
				o, err = store.LookupClient(ctx, id, secret)
			} else {
				o, err = store.LookupMCPToken(ctx, token)
			}
			if errors.Is(err, auth.ErrNoKey) || errors.Is(err, auth.ErrInvalidClient) {
				return nil, mcpauth.ErrInvalidToken
			}
			if err != nil {
				return nil, err
			}
			if err := store.TouchKey(ctx, o.KeyID); err != nil {
				slog.Error("touch api key", "error", err)
			}
			return &mcpauth.TokenInfo{UserID: strconv.FormatInt(o.UserID, 10), Expiration: o.Expires,
				Scopes: []string{auth.OAuthScope}, Extra: map[string]any{"owner": o}}, nil
		},
		ResourceMetadataURL: site + "/.well-known/oauth-protected-resource/mcp",
		OnToolCall: func(ctx context.Context, userID, tool string) {
			id, err := strconv.ParseInt(userID, 10, 64)
			if err != nil {
				return
			}
			if err := store.CountMCPCall(context.WithoutCancel(ctx), id, tool); err != nil {
				slog.Error("count mcp call", "error", err)
			}
		},
	})
	wrapped := gin.WrapH(h)
	perIP := newLimiter(600, 300).middleware()
	r.Any("/mcp", perIP, wrapped)
	r.Any("/mcp/sse", perIP, wrapped)
}
