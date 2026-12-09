// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package enso

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func writeTile(t *testing.T, path string, filled bool) {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, 256, 256),
		color.Palette{color.NRGBA{}, color.NRGBA{200, 30, 40, 255}, color.NRGBA{40, 90, 200, 255}})
	if filled {
		for i := range img.Pix {
			img.Pix[i] = uint8(1 + i%2)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestSSTTiles(t *testing.T) {
	r := sstTiles(2)
	if r != (tileRange{2, 2, 5, 1, 2}) {
		t.Errorf("tiles %+v", r)
	}
	b := r.bounds()
	if b[0] != 0 || b[2] != 360 || b[1] > -60 || b[3] < 60 {
		t.Errorf("bounds %v", b)
	}
}

func TestSSTRun(t *testing.T) {
	db := testdb.New(t)
	dir := t.TempDir()
	full, empty := filepath.Join(dir, "full.png"), filepath.Join(dir, "empty.png")
	writeTile(t, full, true)
	writeTile(t, empty, false)
	routes := map[string]string{}
	for m := time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC); m.Before(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)); m = m.AddDate(0, 1, 0) {
		for _, d := range []int{14, 15} {
			file := full
			if m.Format("2006-01") == "2025-06" && d == 15 {
				file = empty
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					routes[fmt.Sprintf("/gibs/%s/GoogleMapsCompatible_Level7/1/%d/%d.png", m.AddDate(0, 0, d-1).Format(time.DateOnly), y, x)] = file
				}
			}
		}
	}
	srv := pipelinetest.NewServer(t, routes)
	env := srv.Env(db, time.Date(2026, 12, 9, 3, 0, 0, 0, pipeline.Taipei))
	img := t.TempDir()
	p := &SSTPipeline{URL: srv.URL + "/gibs", Dir: img, Zoom: 1}
	ctx := context.Background()

	if _, err := db.Exec(`INSERT INTO data.weather_image (product, observed_at, file, width, height, bytes, sha256)
		VALUES ('sst_anom_layer', '2020-01-01', 'sst_anom_layer/2020-01.png', 1, 1, 1, 'x'),
		       ('sst_anom_layer', '2026-11-01', 'sst_anom_layer/20261101T0000Z.png', 1, 1, 1, 'y')`); err != nil {
		t.Fatal(err)
	}
	res, err := p.Run(ctx, env)
	if err != nil {
		t.Fatal(err)
	}
	if res.RowsFetched != 25 || res.RowsInserted != 24 {
		t.Errorf("fetched %d inserted %d", res.RowsFetched, res.RowsInserted)
	}
	if got := res.LastObservedAt.UTC().Format(time.DateOnly); got != "2026-11-15" {
		t.Errorf("observed %s", got)
	}
	var n, fallback int
	var first time.Time
	var west, east float64
	if err := db.QueryRow(`SELECT count(*), min(observed_at), min(west), max(east),
		count(*) FILTER (WHERE observed_at = '2025-06-14 09:00Z') FROM data.weather_image WHERE product = 'sst_anom_layer'`).
		Scan(&n, &first, &west, &east, &fallback); err != nil {
		t.Fatal(err)
	}
	if n != 24 || first.UTC().Format(time.DateOnly) != "2024-12-15" || west != 0 || east != 360 || fallback != 1 {
		t.Errorf("frames %d from %s %v..%v fallback %d", n, first, west, east, fallback)
	}
	f, err := os.Open(filepath.Join(img, "sst_anom_layer", "20261115T0900Z.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if m.Bounds().Dx() != 512 || m.Bounds().Dy() != 512 {
		t.Errorf("mosaic %v", m.Bounds())
	}
	if _, _, _, a := m.At(0, 0).RGBA(); a != 0 {
		t.Error("edges must fade out")
	}
	if _, _, _, a := m.At(256, 256).RGBA(); a != 0xffff {
		t.Error("center must stay opaque")
	}
	if _, _, _, a := m.At(0, 256).RGBA(); a != 0xffff {
		t.Error("left edge must not fade")
	}
	if res, err = p.Run(ctx, env); err != nil || res.RowsFetched != 0 {
		t.Errorf("existing months must not be fetched again %+v, %v", res, err)
	}
}
