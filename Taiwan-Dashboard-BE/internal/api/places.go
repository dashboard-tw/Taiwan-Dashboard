// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const cachePlaces = "public, max-age=3600, stale-while-revalidate=86400, stale-if-error=86400"

func (h screenHandlers) placeCategories(c *gin.Context) {
	list, err := h.svc.PlaceCategoryList(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	respondJSON(c, gin.H{"data": list}, false, cachePublic)
}

func (h screenHandlers) placePoints(c *gin.Context) {
	p, err := h.svc.PlacePoints(c.Request.Context(), c.Param("category"))
	if err != nil {
		h.fail(c, err)
		return
	}
	cc := cachePlaces
	if len(p.IDs) == 0 {
		cc = cachePublic
	}
	respondJSON(c, gin.H{"data": p}, false, cc)
}

func (h screenHandlers) placeDetail(c *gin.Context) {
	d, err := h.svc.PlaceDetail(c.Request.Context(), c.Param("category"), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	respondJSON(c, gin.H{"data": d}, false, cachePublic)
}

func (h screenHandlers) placesNearby(c *gin.Context) {
	var in struct {
		Lat        *float64 `json:"lat"`
		Lon        *float64 `json:"lon"`
		Categories []string `json:"categories"`
		Q          string   `json:"q"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || in.Lat == nil || in.Lon == nil {
		noStore(c)
		writeError(c, http.StatusBadRequest, "invalid_location", "位置格式不正確")
		return
	}
	if len(in.Categories) == 0 || len(in.Categories) > 30 {
		noStore(c)
		writeError(c, http.StatusBadRequest, "invalid_category", "請選擇分類")
		return
	}
	list, err := h.svc.NearbyPlaces(c.Request.Context(), *in.Lon, *in.Lat, in.Categories, in.Q)
	if err != nil {
		h.fail(c, err)
		return
	}
	noStore(c)
	c.JSON(http.StatusOK, gin.H{"data": list})
}
