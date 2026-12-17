// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

const aasaPath = "/.well-known/apple-app-site-association"

var (
	appleAppIDPattern = regexp.MustCompile(`^[A-Z0-9]{10}\.[A-Za-z0-9.-]+$`)
	appStoreIDPattern = regexp.MustCompile(`^[0-9]{6,12}$`)
	androidPkgPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)
	certSHA256Pattern = regexp.MustCompile(`^([0-9A-F]{2}:){31}[0-9A-F]{2}$`)
)

const assetLinksPath = "/.well-known/assetlinks.json"

func androidAssetLinks(pkg, certs string) (gin.HandlerFunc, bool) {
	if !androidPkgPattern.MatchString(pkg) {
		return nil, false
	}
	var fps []string
	for _, f := range strings.Split(certs, ",") {
		f = strings.ToUpper(strings.TrimSpace(f))
		if !certSHA256Pattern.MatchString(f) {
			return nil, false
		}
		fps = append(fps, f)
	}
	body := []gin.H{{
		"relation": []string{"delegate_permission/common.handle_all_urls"},
		"target":   gin.H{"namespace": "android_app", "package_name": pkg, "sha256_cert_fingerprints": fps},
	}}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=3600")
		c.JSON(200, body)
	}, true
}

var appLinkExcludes = []string{
	"/api/*", "/admin", "/admin/*", "/me", "/me/*", "/auth/*", "/oauth/*", "/login",
	"/embed/*", "/mcp", "/mcp/*", "/downloads/*", "/assets/*", "/.well-known/*",
}

func appleAppSiteAssociation(appID string) gin.HandlerFunc {
	components := make([]gin.H, 0, len(appLinkExcludes)+1)
	for _, p := range appLinkExcludes {
		components = append(components, gin.H{"/": p, "exclude": true})
	}
	components = append(components, gin.H{"/": "*"})
	body := gin.H{"applinks": gin.H{"details": []gin.H{{"appIDs": []string{appID}, "components": components}}}}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=3600")
		c.JSON(200, body)
	}
}

func storeLinks(storeID, pkg string) (appStore, playStore string) {
	if appStoreIDPattern.MatchString(storeID) {
		appStore = "https://apps.apple.com/app/id" + storeID
	}
	if androidPkgPattern.MatchString(pkg) {
		playStore = "https://play.google.com/store/apps/details?id=" + pkg
	}
	return appStore, playStore
}

func appBannerMeta(storeID string) string {
	if !appStoreIDPattern.MatchString(storeID) {
		return ""
	}
	return `<meta name="apple-itunes-app" content="app-id=` + storeID + `">`
}
