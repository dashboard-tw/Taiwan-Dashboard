// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

var terrainPath = regexp.MustCompile(`^(\d{1,2})/(\d{1,5})/(\d{1,5})\.png$`)

var seaTile = sync.OnceValue(func() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 128, 0, 0, 255
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
})

// serveTerrain 送出 terrarium 地形圖磚。海面沒有檔案，回傳高度 0 的圖磚。
func serveTerrain(c *gin.Context, dir, rel string) {
	m := terrainPath.FindStringSubmatch(rel)
	if m == nil {
		c.Header("Cache-Control", "no-store")
		c.String(http.StatusNotFound, "not found")
		return
	}
	if z, _ := strconv.Atoi(m[1]); z > 14 {
		c.Header("Cache-Control", "no-store")
		c.String(http.StatusNotFound, "not found")
		return
	}
	c.Header("Cache-Control", "public, max-age=2592000")
	name := filepath.Join(dir, m[1], m[2], m[3]+".png")
	if st, err := os.Stat(name); err == nil && !st.IsDir() {
		http.ServeFile(c.Writer, c.Request, name)
		return
	}
	c.Data(http.StatusOK, "image/png", seaTile())
}
