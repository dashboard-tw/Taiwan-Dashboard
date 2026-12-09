// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"

	"github.com/gin-gonic/gin"
)

var imageName = regexp.MustCompile(`^\d{8}T\d{4}Z(-f\d{2})?\.(jpg|png)$`)

var imageProducts = map[string]bool{"radar": true, "satellite": true, "radar_layer": true, "cloud_layer": true, "wind_layer": true,
	"sst_anom_layer": true, "current_layer": true, "candidate": true}

// 選舉候選人照片：縣市代碼-號次.jpg
var candidateName = regexp.MustCompile(`^\d{5}-\d{1,2}\.jpg$`)

func validImage(product, file string) bool {
	if product == "candidate" {
		return candidateName.MatchString(file)
	}
	return imageProducts[product] && imageName.MatchString(file)
}

func registerImages(g *gin.RouterGroup, dir string) {
	g.GET("/images/:product/:file", allowParams(), func(c *gin.Context) {
		product, file := c.Param("product"), c.Param("file")
		if !validImage(product, file) {
			writeError(c, http.StatusNotFound, "not_found", "找不到這張影像")
			return
		}
		path := filepath.Join(dir, product, file)
		if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
			writeError(c, http.StatusNotFound, "not_found", "找不到這張影像")
			return
		}
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		c.Header("X-Content-Type-Options", "nosniff")
		c.File(path)
	})
}

func registerImageProxy(g *gin.RouterGroup, base *url.URL) {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(base)
			r.Out.URL.Path = path.Join("/", base.Path, r.In.Header.Get(imagePathHeader))
			r.Out.URL.RawPath = ""
			r.Out.Header.Del(imagePathHeader)
		},
		ModifyResponse: func(res *http.Response) error {
			if res.StatusCode == http.StatusOK {
				res.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
				res.Header.Set("X-Content-Type-Options", "nosniff")
			} else {
				res.Header.Del("Cache-Control")
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			w.WriteHeader(http.StatusBadGateway)
		},
	}
	g.GET("/images/:product/:file", allowParams(), func(c *gin.Context) {
		product, file := c.Param("product"), c.Param("file")
		if !validImage(product, file) {
			writeError(c, http.StatusNotFound, "not_found", "找不到這張影像")
			return
		}
		c.Request.Header.Set(imagePathHeader, product+"/"+file)
		proxy.ServeHTTP(c.Writer, c.Request)
	})
}

const imagePathHeader = "X-Dashboardtw-Image-Path"
