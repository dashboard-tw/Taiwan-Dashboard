// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/db"
	"dashboard.tw/backend/internal/push"
	"dashboard.tw/backend/internal/screen"
)

// AppPush serves the app's notification and diagnostics endpoints.
type AppPush struct {
	Engine *push.Engine
	Screen *screen.Service
	DB     *sql.DB
	Now    func() time.Time
	Users  *auth.Store

	mu    sync.Mutex
	day   string
	count map[string]int
}

const (
	maxDiagnosticBytes = 1 << 20
	diagnosticsPerDay  = 20
)

func (p *AppPush) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

func registerAppPush(v1 *gin.RouterGroup, a *AppAccess, p *AppPush) {
	g := v1.Group("", private(), newLimiter(60, 20).middleware(), a.mustAppToken())
	g.GET("/notifications/catalog", p.catalog)
	g.PUT("/devices/:id", p.saveDevice)
	g.PUT("/devices/:id/subscriptions", p.subscriptions)
	g.DELETE("/devices/:id", p.deleteDevice)
	g.POST("/diagnostics", p.diagnostics)
	g.GET("/app/push/digest", p.getDigest)
	g.PUT("/app/push/digest", p.putDigest)
	g.POST("/app/push/live-activity", p.liveActivity)
}

func (p *AppPush) getDigest(c *gin.Context) {
	d, err := p.Engine.GetDigest(c.Request.Context(), c.Query("device_id"))
	if err != nil {
		pushError(c, err)
		return
	}
	writeData(c, http.StatusOK, d, nil)
}

func (p *AppPush) homeSlugs(c *gin.Context) func(string) bool {
	if p.Screen == nil {
		return nil
	}
	cat, _, err := p.Screen.Catalog(c.Request.Context())
	if err != nil {
		return nil
	}
	home := map[string]bool{}
	if d := cat.Dashboard("home"); d != nil {
		for _, it := range d.Components {
			home[it.Component] = true
		}
	}
	return func(slug string) bool { return home[slug] }
}

func (p *AppPush) putDigest(c *gin.Context) {
	var body struct {
		DeviceID string `json:"device_id"`
		push.Digest
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8<<10)
	if err := json.NewDecoder(c.Request.Body).Decode(&body); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_body", "內容格式不對")
		return
	}
	if err := p.Engine.SaveDigest(c.Request.Context(), body.DeviceID, body.Digest, p.homeSlugs(c)); err != nil {
		pushError(c, err)
		return
	}
	d, err := p.Engine.GetDigest(c.Request.Context(), body.DeviceID)
	if err != nil {
		pushError(c, err)
		return
	}
	writeData(c, http.StatusOK, d, nil)
}

func pushError(c *gin.Context, err error) {
	var fe *push.FieldError
	switch {
	case errors.As(err, &fe):
		writeError(c, http.StatusBadRequest, "invalid_"+fe.Field, fe.Message)
	case errors.Is(err, push.ErrNoDevice):
		writeError(c, http.StatusNotFound, "device_not_found", "找不到這台裝置")
	default:
		slog.Error("app push", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "伺服器發生錯誤")
	}
}

func (p *AppPush) catalog(c *gin.Context) {
	var unit func(string) string
	if p.Screen != nil {
		unit = push.ScreenSource{Svc: p.Screen}.Unit(c.Request.Context())
	}
	list, err := p.Engine.Catalog(c.Request.Context(), unit)
	if err != nil {
		pushError(c, err)
		return
	}
	writeData(c, http.StatusOK, list, nil)
}

func (p *AppPush) saveDevice(c *gin.Context) {
	var d push.Device
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	if err := json.NewDecoder(c.Request.Body).Decode(&d); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_body", "內容格式不對")
		return
	}
	d.ID = c.Param("id")
	if err := d.Validate(); err != nil {
		pushError(c, err)
		return
	}
	if d.County != "" && p.Screen != nil {
		if cat, _, err := p.Screen.Catalog(c.Request.Context()); err == nil && !cat.IsCounty(d.County) {
			writeError(c, http.StatusBadRequest, "invalid_county", "縣市代碼不存在")
			return
		}
	}
	if bearer, ok := bearerToken(c); ok {
		if p.Users == nil {
			writeError(c, http.StatusUnauthorized, "app_session_invalid", "請重新登入")
			return
		}
		s, err := p.Users.LookupAppAccess(c.Request.Context(), bearer)
		if errors.Is(err, auth.ErrNoSession) {
			writeError(c, http.StatusUnauthorized, "app_session_invalid", "請重新登入")
			return
		}
		if err != nil {
			pushError(c, err)
			return
		}
		d.UserID = s.User.ID
	}
	if err := p.Engine.SaveDevice(c.Request.Context(), d); err != nil {
		pushError(c, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"id": d.ID}, nil)
}

func (p *AppPush) subscriptions(c *gin.Context) {
	if !push.ValidDeviceID(c.Param("id")) {
		writeError(c, http.StatusBadRequest, "invalid_id", "裝置代碼要是 UUID")
		return
	}
	var body struct {
		Subscriptions []push.Subscription `json:"subscriptions"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	if err := json.NewDecoder(c.Request.Body).Decode(&body); err != nil || len(body.Subscriptions) > 100 {
		writeError(c, http.StatusBadRequest, "invalid_body", "內容格式不對")
		return
	}
	subs, err := p.Engine.ReplaceSubscriptions(c.Request.Context(), c.Param("id"), body.Subscriptions)
	if err != nil {
		pushError(c, err)
		return
	}
	writeData(c, http.StatusOK, subs, nil)
}

func (p *AppPush) deleteDevice(c *gin.Context) {
	if !push.ValidDeviceID(c.Param("id")) {
		writeError(c, http.StatusBadRequest, "invalid_id", "裝置代碼要是 UUID")
		return
	}
	if err := p.Engine.DeleteDevice(c.Request.Context(), c.Param("id")); err != nil {
		pushError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// allow counts reports per token subject for the current day, in memory only.
func (p *AppPush) allow(subject []byte) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	day := p.now().In(taipei).Format("2006-01-02")
	if p.day != day || p.count == nil {
		p.day, p.count = day, map[string]int{}
	}
	sum := sha256.Sum256(append([]byte(day), subject...))
	k := hex.EncodeToString(sum[:8])
	if p.count[k] >= diagnosticsPerDay {
		return false
	}
	p.count[k]++
	return true
}

var (
	taipei   = time.FixedZone("Asia/Taipei", 8*3600)
	diagText = regexp.MustCompile(`^[\p{L}\p{N} .,_()+\-]{1,60}$`)
)

type diagnosticReport struct {
	Kind        string          `json:"kind"`
	AppVersion  string          `json:"app_version"`
	OSVersion   string          `json:"os_version"`
	DeviceModel string          `json:"device_model"`
	Payload     json.RawMessage `json:"payload"`
}

func readBody(c *gin.Context) ([]byte, error) {
	r := io.Reader(http.MaxBytesReader(c.Writer, c.Request.Body, maxDiagnosticBytes))
	if strings.EqualFold(c.GetHeader("Content-Encoding"), "gzip") {
		z, err := gzip.NewReader(r)
		if err != nil {
			return nil, err
		}
		defer z.Close()
		r = z
	}
	b, err := io.ReadAll(io.LimitReader(r, maxDiagnosticBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxDiagnosticBytes {
		return nil, errors.New("too large")
	}
	return b, nil
}

func countList(payload json.RawMessage, key string) int {
	var m map[string]json.RawMessage
	if json.Unmarshal(payload, &m) != nil {
		return 0
	}
	var list []json.RawMessage
	if json.Unmarshal(m[key], &list) != nil {
		return 0
	}
	return len(list)
}

func (p *AppPush) diagnostics(c *gin.Context) {
	raw, err := readBody(c)
	if err != nil {
		writeError(c, http.StatusRequestEntityTooLarge, "too_large", "內容超過 1 MB")
		return
	}
	var r diagnosticReport
	if err := json.Unmarshal(raw, &r); err != nil || len(r.Payload) == 0 || r.Payload[0] != '{' {
		writeError(c, http.StatusBadRequest, "invalid_body", "內容格式不對")
		return
	}
	if (r.Kind != "diagnostic" && r.Kind != "metric") || !diagText.MatchString(r.AppVersion) ||
		!diagText.MatchString(r.OSVersion) || !diagText.MatchString(r.DeviceModel) {
		writeError(c, http.StatusBadRequest, "invalid_body", "缺少版本或型號")
		return
	}
	subject, _ := c.Get(appSubjectKey)
	sb, _ := subject.([]byte)
	if !p.allow(sb) {
		writeError(c, http.StatusTooManyRequests, "rate_limited", "今天送太多次了")
		return
	}
	var crashes, hangs int
	if r.Kind == "diagnostic" {
		crashes, hangs = countList(r.Payload, "crashDiagnostics"), countList(r.Payload, "hangDiagnostics")
	}
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	_, _ = z.Write(r.Payload)
	_ = z.Close()
	err = db.AsSystem(c.Request.Context(), p.DB, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(c.Request.Context(), `
			INSERT INTO app.app_diagnostic (kind, app_version, os_version, device_model, crashes, hangs, payload_gz, size)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			r.Kind, r.AppVersion, r.OSVersion, r.DeviceModel, crashes, hangs, buf.Bytes(), len(r.Payload))
		return err
	})
	if err != nil {
		pushError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
