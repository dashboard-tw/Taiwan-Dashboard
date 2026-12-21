// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"compress/gzip"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/db"
	"dashboard.tw/backend/internal/push"
)

func registerAdminPush(g *gin.RouterGroup, e *push.Engine, recent gin.HandlerFunc) {
	h := adminPush{e: e}
	g.GET("/push/templates", h.templates)
	g.POST("/push/templates", recent, h.save)
	g.PUT("/push/templates/:id", recent, h.save)
	g.POST("/push/preview", h.preview)
	g.POST("/push/test", h.test)
	g.GET("/push/stats", h.stats)
	g.GET("/diagnostics", h.diagnostics)
	g.GET("/diagnostics/:id/raw", h.diagnosticRaw)
}

type adminPush struct{ e *push.Engine }

func (h adminPush) templates(c *gin.Context) {
	list, err := h.e.Templates(c.Request.Context())
	if err != nil {
		adminFail(c, err)
		return
	}
	writeData(c, http.StatusOK, list, nil)
}

func (h adminPush) save(c *gin.Context) {
	var t push.Template
	if !bindJSON(c, &t) {
		return
	}
	t.ID = 0
	if s := c.Param("id"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil || id <= 0 {
			writeError(c, http.StatusBadRequest, "invalid_id", "編號不對")
			return
		}
		t.ID = id
	}
	t.Normalize()
	if err := t.Validate(); err != nil {
		pushError(c, err)
		return
	}
	err := h.e.SaveTemplate(c.Request.Context(), &t)
	var fe *push.FieldError
	switch {
	case errors.As(err, &fe):
		pushError(c, err)
		return
	case errors.Is(err, push.ErrDuplicateKey):
		writeError(c, http.StatusConflict, "invalid_key", err.Error())
		return
	case errors.Is(err, sql.ErrNoRows):
		writeError(c, http.StatusNotFound, "not_found", "找不到這個範本")
		return
	case err != nil:
		adminFail(c, err)
		return
	}
	writeData(c, http.StatusOK, t, nil)
}

func (h adminPush) preview(c *gin.Context) {
	var t push.Template
	if !bindJSON(c, &t) {
		return
	}
	t.Normalize()
	if err := t.Validate(); err != nil {
		pushError(c, err)
		return
	}
	items, err := h.e.Preview(c.Request.Context(), t)
	if err != nil {
		writeError(c, http.StatusBadRequest, "preview_failed", err.Error())
		return
	}
	writeData(c, http.StatusOK, items, nil)
}

func (h adminPush) test(c *gin.Context) {
	var in struct {
		DeviceID string `json:"device_id"`
		Template string `json:"template"`
		Title    string `json:"title"`
		Body     string `json:"body"`
	}
	if !bindJSON(c, &in) {
		return
	}
	if !push.ValidDeviceID(in.DeviceID) {
		writeError(c, http.StatusBadRequest, "invalid_device_id", "裝置代碼要是 UUID")
		return
	}
	if err := push.CheckText(in.Title, 60); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_title", err.Error())
		return
	}
	if err := push.CheckText(in.Body, 180); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if err := h.e.QueueTestAs(c.Request.Context(), strings.ToLower(in.DeviceID), in.Template, in.Title, in.Body); err != nil {
		pushError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h adminPush) stats(c *gin.Context) {
	s, err := h.e.Stats(c.Request.Context())
	if err != nil {
		adminFail(c, err)
		return
	}
	writeData(c, http.StatusOK, s, nil)
}

type diagnosticRow struct {
	ID          int64     `json:"id"`
	Kind        string    `json:"kind"`
	AppVersion  string    `json:"app_version"`
	OSVersion   string    `json:"os_version"`
	DeviceModel string    `json:"device_model"`
	Crashes     int       `json:"crashes"`
	Hangs       int       `json:"hangs"`
	Size        int       `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
}

type diagnosticGroup struct {
	AppVersion  string `json:"app_version"`
	DeviceModel string `json:"device_model"`
	Reports     int    `json:"reports"`
	Crashes     int    `json:"crashes"`
	Hangs       int    `json:"hangs"`
}

func (h adminPush) diagnostics(c *gin.Context) {
	ctx := c.Request.Context()
	recent := []diagnosticRow{}
	groups := []diagnosticGroup{}
	err := db.AsSystem(ctx, h.e.DB, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
			SELECT id, kind, app_version, os_version, device_model, crashes, hangs, size, created_at
			  FROM app.app_diagnostic ORDER BY id DESC LIMIT 200`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var r diagnosticRow
			if err := rows.Scan(&r.ID, &r.Kind, &r.AppVersion, &r.OSVersion, &r.DeviceModel, &r.Crashes, &r.Hangs, &r.Size, &r.CreatedAt); err != nil {
				rows.Close()
				return err
			}
			recent = append(recent, r)
		}
		rows.Close()
		rows, err = tx.QueryContext(ctx, `
			SELECT app_version, device_model, count(*), sum(crashes), sum(hangs)
			  FROM app.app_diagnostic WHERE kind = 'diagnostic'
			 GROUP BY 1, 2 ORDER BY 4 DESC, 5 DESC, 1 DESC LIMIT 100`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var g diagnosticGroup
			if err := rows.Scan(&g.AppVersion, &g.DeviceModel, &g.Reports, &g.Crashes, &g.Hangs); err != nil {
				return err
			}
			groups = append(groups, g)
		}
		return rows.Err()
	})
	if err != nil {
		adminFail(c, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"recent": recent, "groups": groups}, nil)
}

func (h adminPush) diagnosticRaw(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_id", "編號不對")
		return
	}
	ctx := c.Request.Context()
	var gz []byte
	err = db.AsSystem(ctx, h.e.DB, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `SELECT payload_gz FROM app.app_diagnostic WHERE id = $1`, id).Scan(&gz)
	})
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "找不到這筆資料")
		return
	}
	if err != nil {
		adminFail(c, err)
		return
	}
	z, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		adminFail(c, err)
		return
	}
	raw, err := io.ReadAll(z)
	if err != nil {
		adminFail(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="diagnostic-`+strconv.FormatInt(id, 10)+`.json"`)
	c.Data(http.StatusOK, "application/json", raw)
}
