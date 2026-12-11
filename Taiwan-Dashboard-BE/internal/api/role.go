// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	RoleSite   = "site"
	RoleAPI    = "api"
	RoleMCP    = "mcp"
	RoleNotify = "notify"
)

func RoleOf(path string) string {
	switch {
	case path == "/mcp", strings.HasPrefix(path, "/mcp/"),
		path == "/oauth/register", path == "/oauth/token", path == "/oauth/revoke",
		strings.HasPrefix(path, "/.well-known/oauth-"),
		strings.HasPrefix(path, "/.well-known/openid-configuration"):
		return RoleMCP
	case path == "/api/v1/datasets", strings.HasPrefix(path, "/api/v1/datasets/"),
		path == "/api/v1/openapi.json", path == "/api/v1/catalog", path == "/api/v1/auth/token",
		strings.HasPrefix(path, "/downloads/"):
		return RoleAPI
	case path == "/api/v1/hooks/brevo":
		return RoleNotify
	}
	return RoleSite
}

func sharedPath(path string) bool {
	return path == "/api/v1/health" || path == "/robots.txt"
}

func roleGate(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		if sharedPath(p) || RoleOf(p) == role {
			c.Next()
			return
		}
		writeError(c, http.StatusNotFound, "not_found", "找不到這個路徑")
	}
}
