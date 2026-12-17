// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/opendata"
	"dashboard.tw/backend/internal/r2"
	"dashboard.tw/backend/internal/screen"
)

type Deps struct {
	DB                       Pinger
	Version                  string
	Screen                   *screen.Service
	ClientIPHeader           string
	RatePerMinute, RateBurst int
	Auth                     AuthDeps
	Admin                    AdminDeps
	OpenData                 *opendata.Service
	DownloadDir              string
	DownloadStore            *r2.Client
	ImageDir                 string
	ImageProxy               *url.URL
	WebDir                   string
	Indexable                bool
	AppleAppID               string
	AppleAppStoreID          string
	AndroidPackage           string
	AndroidCertSHA256        string
	AppAccess                *AppAccess
	AppPush                  *AppPush
	AppleVerifier            *auth.AppleVerifier
	Role                     string
}

// APIVersion is the public API version shown in the OpenAPI spec and to MCP clients.
// The build version stays private and is only shown to administrators.
const APIVersion = "1.0.0"

func NewRouter(deps Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), clientInfo(strings.EqualFold(deps.ClientIPHeader, "CF-Connecting-IP")))
	_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1"})
	r.Use(func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8<<20)
		}
		c.Next()
	})
	r.RemoteIPHeaders = nil
	if deps.ClientIPHeader != "" {
		r.RemoteIPHeaders = []string{deps.ClientIPHeader}
	}

	if deps.Role != "" {
		r.Use(roleGate(deps.Role))
	}
	if !deps.Indexable {
		r.Use(noIndex())
	}
	siteURL := ""
	if len(deps.Auth.Origins) > 0 {
		siteURL = deps.Auth.Origins[0]
	}
	getHead := func(path string, h gin.HandlerFunc) {
		r.GET(path, h)
		r.HEAD(path, h)
	}
	getHead("/robots.txt", robots(deps.Indexable, siteURL))
	if appleAppIDPattern.MatchString(deps.AppleAppID) {
		getHead(aasaPath, appleAppSiteAssociation(deps.AppleAppID))
	}
	if links, ok := androidAssetLinks(deps.AndroidPackage, deps.AndroidCertSHA256); ok {
		getHead(assetLinksPath, links)
	}
	if siteURL != "" {
		getHead(ardPath, ardManifest(siteURL))
		getHead("/.well-known/ai-catalog.json", ardManifest(siteURL))
	}
	if deps.Screen != nil {
		getHead("/sitemap.xml", sitemap(deps.Screen, siteURL))
		getHead("/llms.txt", llmsTxt(deps.Screen, siteURL))
	}

	v1 := r.Group("/api/v1")
	v1.GET("/health", health(deps.DB))

	if deps.Auth.Store != nil {
		deps.Auth.ImageDir = deps.ImageDir
		deps.Auth.App = deps.AppAccess
		deps.Auth.AppStore, deps.Auth.PlayStore = storeLinks(deps.AppleAppStoreID, deps.AndroidPackage)
		registerAuth(v1, deps.Auth)
		registerMe(v1, deps.Auth)
		registerAdmin(v1, deps.Auth, deps.Admin, deps.Version)
		if deps.AppAccess != nil {
			registerAppAccess(v1, deps.AppAccess)
			registerAppAuth(v1, &AppAuth{Auth: deps.Auth, Access: deps.AppAccess, Apple: deps.AppleVerifier})
			if deps.AppPush != nil {
				deps.AppPush.Users = deps.Auth.Store
				registerAppPush(v1, deps.AppAccess, deps.AppPush)
			}
		}
		v1.GET("/apps", publicApps(deps.Auth.Store.DB))
		v1.GET("/partners", allowParams(), publicPartners(deps.Auth.Store.DB))
		v1.GET("/partners/badges/:code", allowParams(), publicBadge(deps.Auth.Store.DB))
		v1.GET("/feedback/options", feedbackOptions)
		v1.GET("/feedback", publicFeedback(deps.Auth.Store.DB))
		v1.GET("/feedback/:id", publicFeedbackDetail(deps.Auth.Store.DB))
		v1.POST("/feedback/:id/view", private(), newLimiter(60, 30).middleware(), deps.Auth.sameOrigin(), recordFeedbackView(deps.Auth.Store.DB))
		if deps.Auth.MailWebhookToken != "" && deps.Auth.Notify.Enabled() {
			v1.POST("/hooks/brevo", newLimiter(600, 300).middleware(), brevoWebhook(deps.Auth.Notify, deps.Auth.MailWebhookToken))
		}
		if deps.ImageDir != "" {
			registerAppImages(v1, deps.ImageDir)
		}
		limits := &keyLimits{byTi: map[int]*limiter{}, notify: deps.Auth.Notify}
		if deps.OpenData != nil {
			free, partner := auth.Tiers[auth.TierFree], auth.Tiers[auth.TierPartner]
			spec := opendata.SpecOptions{
				Version: APIVersion, PerDay: free.PerDay, PerMinute: free.PerMinute,
				MBPerDay: int(free.BytesPerDay >> 20), TokenHours: int(auth.TokenTTL.Hours()),
				PartnerPerDay: partner.PerDay, PartnerPerMinute: partner.PerMinute,
				PartnerMBPerDay: int(partner.BytesPerDay >> 20),
				Downloads:       deps.DownloadDir != "",
			}
			registerOpenData(v1, deps.Auth.Store, deps.OpenData, limits, spec)
			if deps.Screen != nil {
				site := siteOf(deps.Auth.Origins)
				registerMCPOAuth(r, v1, deps.Auth, site)
				registerMCP(r, deps.Auth.Store, deps.OpenData, deps.Screen, limits, spec, site, APIVersion)
			}
		}
		if deps.DownloadDir != "" {
			registerDownloads(r, deps.Auth.Store, deps.DownloadDir, deps.DownloadStore, limits)
		}
	}

	if deps.Screen != nil {
		perMinute, burst := deps.RatePerMinute, deps.RateBurst
		if perMinute <= 0 {
			perMinute = 600
		}
		if burst <= 0 {
			burst = 300
		}
		screenGroup := v1.Group("", newLimiter(perMinute, burst).middleware(), deps.AppAccess.requireAppToken())
		registerScreen(screenGroup, deps.Screen, siteURL)
		screenGroup.POST("/presence", newPresence(deps.Screen.App).handle)
		if deps.ImageDir != "" || deps.ImageProxy != nil {
			registerImages(screenGroup, deps.ImageDir, deps.ImageProxy)
		}
	}

	if deps.WebDir != "" {
		var catalog catalogFunc
		if deps.Screen != nil {
			catalog = func(ctx context.Context) *component.Catalog {
				cat, _, err := deps.Screen.Catalog(ctx)
				if err != nil {
					return nil
				}
				return cat
			}
		}
		r.NoRoute(webHandler(deps.WebDir, siteURL, catalog, appBannerMeta(deps.AppleAppStoreID)))
	} else {
		r.NoRoute(func(c *gin.Context) {
			writeError(c, http.StatusNotFound, "not_found", "找不到這個路徑")
		})
	}
	return r
}
