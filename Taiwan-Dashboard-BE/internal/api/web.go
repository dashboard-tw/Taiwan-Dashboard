// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/component"
)

func noIndex() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Robots-Tag", "noindex, nofollow")
		c.Next()
	}
}

func robots(indexable bool, base string) gin.HandlerFunc {
	body := "User-agent: *\nDisallow: /\n"
	if indexable {
		body = "User-agent: *\nDisallow: /api/\nDisallow: /admin\nDisallow: /me\nDisallow: /embed/\n"
		if base != "" {
			body += "\nSitemap: " + base + "/sitemap.xml\n"
		}
	}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=3600")
		c.String(http.StatusOK, body)
	}
}

func webHandler(dir, base string, catalog catalogFunc, headExtra string) gin.HandlerFunc {
	root, _ := filepath.Abs(dir)
	index := filepath.Join(root, "index.html")
	terrainDir := filepath.Join(filepath.Dir(root), "terrain")
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/") || p == "/api" || strings.HasPrefix(p, "/downloads/") ||
			(c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead) {
			writeError(c, http.StatusNotFound, "not_found", "找不到這個路徑")
			return
		}
		webHeaders(c, p)
		if strings.HasPrefix(p, "/assets/terrain/") {
			serveTerrain(c, terrainDir, strings.TrimPrefix(p, "/assets/terrain/"))
			return
		}
		name := filepath.Join(root, filepath.FromSlash(path.Clean("/"+p)))
		if name != root && strings.HasPrefix(name, root+string(filepath.Separator)) {
			if st, err := os.Stat(name); err == nil && !st.IsDir() {
				if strings.HasPrefix(p, "/assets/") {
					c.Header("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					c.Header("Cache-Control", "public, max-age=3600")
				}
				http.ServeFile(c.Writer, c.Request, name)
				return
			}
		}
		if strings.HasPrefix(p, "/assets/") {
			c.Header("Cache-Control", "no-store")
			c.String(http.StatusNotFound, "not found")
			return
		}
		page, err := os.ReadFile(index)
		if err != nil {
			writeError(c, http.StatusNotFound, "not_found", "找不到這個路徑")
			return
		}
		var cat *component.Catalog
		if catalog != nil {
			cat = catalog(c.Request.Context())
		}
		out := injectBody(renderIndex(page, lookupPage(cat, p), base, p), root, p, cat)
		if headExtra != "" && !adminPage(p) {
			out = bytes.Replace(out, []byte("</head>"), []byte(headExtra+"</head>"), 1)
		}
		c.Header("Cache-Control", "no-cache")
		c.Header("Content-Security-Policy", pageCSP(out, p))
		if strings.HasPrefix(base, "https://") {
			c.Header("Strict-Transport-Security", "max-age=31536000")
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", out)
	}
}

var inlineScript = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

func pageCSP(page []byte, p string) string {
	src := []string{"'self'"}
	for _, m := range inlineScript.FindAllSubmatch(page, -1) {
		sum := sha256.Sum256(m[1])
		src = append(src, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	}
	// 後台只執行本站的腳本和登入用的人機驗證
	src = append(src, "https://challenges.cloudflare.com")
	if !adminPage(p) {
		src = append(src, "https://www.googletagmanager.com", "https://*.google-analytics.com", "https://static.cloudflareinsights.com",
			"https://www.youtube.com")
	}
	csp := "script-src " + strings.Join(src, " ") + "; worker-src 'self' blob:; object-src 'none'; base-uri 'none'"
	if !strings.HasPrefix(p, "/embed/") {
		csp += "; frame-ancestors 'self'"
	}
	return csp
}

func adminPage(p string) bool { return p == "/admin" || strings.HasPrefix(p, "/admin/") }

func webHeaders(c *gin.Context, p string) {
	h := c.Writer.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	if !strings.HasPrefix(p, "/embed/") {
		h.Set("X-Frame-Options", "SAMEORIGIN")
	}
	// 警報測試頁不給搜尋引擎收錄；robots.txt 不擋，讓搜尋引擎看得到這個標頭
	if p == "/test" || strings.HasPrefix(p, "/test/") || p == "/data-access" {
		h.Set("X-Robots-Tag", "noindex, nofollow")
	}
}

func fromLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func clientInfo(behindCloudflare bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		info := auth.Client{UserAgent: c.Request.UserAgent()}
		if behindCloudflare && fromLoopback(c.Request.RemoteAddr) {
			h := c.Request.Header
			info.Country, info.Region, info.City = h.Get("CF-IPCountry"), h.Get("CF-Region"), h.Get("CF-IPCity")
		}
		c.Request = c.Request.WithContext(auth.WithClient(c.Request.Context(), info))
		c.Next()
	}
}
