// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// 警報音效：管理員在後台上傳，網站播放警報時優先使用，沒有檔案就用內建的合成音效。
// 檔案放在 IMAGE_DIR/alert-sound/{kind}.{mp3,wav,ogg}。

var alertSoundKinds = []string{"quake", "tsunami", "rain", "typhoon", "other"}

// alertSoundKind 回傳白名單裡的同名字串，路徑只用這個值。
func alertSoundKind(s string) (string, bool) {
	for _, k := range alertSoundKinds {
		if k == s {
			return k, true
		}
	}
	return "", false
}

const maxAlertSound = 2 << 20

var alertSoundExt = map[string]string{"audio/mpeg": "mp3", "audio/wave": "wav", "application/ogg": "ogg"}
var alertSoundType = map[string]string{"mp3": "audio/mpeg", "wav": "audio/wav", "ogg": "audio/ogg"}

func alertSoundPath(dir, kind string) (string, string) {
	for ext, typ := range alertSoundType {
		p := filepath.Join(dir, "alert-sound", kind+"."+ext)
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			return p, typ
		}
	}
	return "", ""
}

// saveAlertSound 檢查並寫入音檔，回傳副檔名；失敗時回傳 HTTP 狀態與訊息。
func saveAlertSound(dir, kind string, body io.Reader) (string, int, string) {
	b, err := io.ReadAll(io.LimitReader(body, maxAlertSound+1))
	if err != nil {
		return "", http.StatusBadRequest, "讀不到上傳的檔案"
	}
	if len(b) > maxAlertSound {
		return "", http.StatusRequestEntityTooLarge, "音檔不能超過 2 MB"
	}
	ext := alertSoundExt[http.DetectContentType(b)]
	if ext == "" {
		return "", http.StatusBadRequest, "只接受 MP3、WAV 或 OGG 音檔"
	}
	d := filepath.Join(dir, "alert-sound")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return "", http.StatusInternalServerError, "存檔失敗"
	}
	tmp := filepath.Join(d, "."+kind+".upload")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return "", http.StatusInternalServerError, "存檔失敗"
	}
	for e := range alertSoundType {
		_ = os.Remove(filepath.Join(d, kind+"."+e))
	}
	if err := os.Rename(tmp, filepath.Join(d, kind+"."+ext)); err != nil {
		return "", http.StatusInternalServerError, "存檔失敗"
	}
	return ext, http.StatusOK, ""
}

func registerAlertSounds(g *gin.RouterGroup, dir string) {
	g.GET("/alert-sounds/:kind", allowParams(), func(c *gin.Context) {
		p, typ := "", ""
		if kind, ok := alertSoundKind(c.Param("kind")); ok {
			p, typ = alertSoundPath(dir, kind)
		}
		if p == "" {
			writeError(c, http.StatusNotFound, "not_found", "沒有這個音效")
			return
		}
		c.Header("Cache-Control", "public, max-age=60")
		c.Header("Content-Type", typ)
		http.ServeFile(c.Writer, c.Request, p)
	})
}

func (h adminHandlers) alertSounds(c *gin.Context) {
	out := map[string]bool{}
	for _, k := range alertSoundKinds {
		p, _ := alertSoundPath(h.imageDir, k)
		out[k] = p != ""
	}
	c.JSON(http.StatusOK, gin.H{"data": out})
}

func (h adminHandlers) uploadAlertSound(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	kind, known := alertSoundKind(c.Param("kind"))
	if !known || h.imageDir == "" {
		writeError(c, http.StatusNotFound, "not_found", "沒有這個音效類型")
		return
	}
	ext, status, msg := saveAlertSound(h.imageDir, kind, c.Request.Body)
	if status != http.StatusOK {
		writeError(c, status, "upload_failed", msg)
		return
	}
	h.audit(c.Request.Context(), u.ID, c, "alert_sound.upload", kind, map[string]any{"type": ext})
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"kind": kind, "type": ext}})
}

func (h adminHandlers) deleteAlertSound(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	kind, known := alertSoundKind(c.Param("kind"))
	if !known || h.imageDir == "" {
		writeError(c, http.StatusNotFound, "not_found", "沒有這個音效類型")
		return
	}
	for e := range alertSoundType {
		_ = os.Remove(filepath.Join(h.imageDir, "alert-sound", kind+"."+e))
	}
	h.audit(c.Request.Context(), u.ID, c, "alert_sound.delete", kind, nil)
	c.Status(http.StatusNoContent)
}
