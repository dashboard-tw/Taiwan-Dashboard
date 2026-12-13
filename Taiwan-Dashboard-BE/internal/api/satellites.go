// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import "github.com/gin-gonic/gin"

const cacheSatellites = "public, max-age=1800, stale-while-revalidate=3600, stale-if-error=86400"

func (h screenHandlers) satellites(c *gin.Context) {
	b, err := h.svc.Satellites(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	respond(c, "application/json; charset=utf-8", b, false, cacheSatellites)
}
