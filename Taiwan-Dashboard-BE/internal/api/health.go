// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type healthStatus struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

func health(db Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		body := healthStatus{Status: "ok", Database: "ok"}
		status := http.StatusOK
		if err := db.Ping(c.Request.Context()); err != nil {
			body.Status = "degraded"
			body.Database = "unavailable"
			status = http.StatusServiceUnavailable
		}
		c.Header("Cache-Control", "no-store")
		writeData(c, status, body, nil)
	}
}
