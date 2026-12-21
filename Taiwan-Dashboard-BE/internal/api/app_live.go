// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/push"
)

func (p *AppPush) liveActivity(c *gin.Context) {
	var t push.LiveToken
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	if err := json.NewDecoder(c.Request.Body).Decode(&t); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_body", "內容格式不對")
		return
	}
	if err := p.Engine.SaveLiveToken(c.Request.Context(), t); err != nil {
		pushError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
