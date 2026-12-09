// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package enso

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestCurrentRun(t *testing.T) {
	old := currentArea
	currentArea.West, currentArea.South, currentArea.East, currentArea.North, currentArea.Step = 178, 0, 182, 2, 2
	t.Cleanup(func() { currentArea = old })

	db := testdb.New(t)
	dir := t.TempDir()
	body := `[` +
		`{"current":{"time":"2026-12-09T07:45","ocean_current_velocity":3.6,"ocean_current_direction":90}},` +
		`{"current":{"time":"2026-12-09T07:45","ocean_current_velocity":3.6,"ocean_current_direction":0}},` +
		`{"current":{"time":"2026-12-09T07:45","ocean_current_velocity":null,"ocean_current_direction":null}},` +
		`{"current":{"time":"2026-12-09T07:45","ocean_current_velocity":1.8,"ocean_current_direction":180}},` +
		`{"current":{"time":"2026-12-09T07:45","ocean_current_velocity":1.8,"ocean_current_direction":270}},` +
		`{"current":{"time":"2026-12-09T07:45","ocean_current_velocity":0,"ocean_current_direction":0}}]`
	if err := os.WriteFile(filepath.Join(dir, "m.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := pipelinetest.NewServer(t, map[string]string{"/marine": filepath.Join(dir, "m.json")})
	env := srv.Env(db, time.Date(2026, 12, 9, 16, 0, 0, 0, pipeline.Taipei))
	img := t.TempDir()
	p := &CurrentPipeline{URL: srv.URL + "/marine", Dir: img}
	ctx := context.Background()

	if _, err := db.Exec(`INSERT INTO data.weather_image (product, observed_at, file, width, height, bytes, sha256)
		VALUES ('current_layer', '2026-12-01', 'current_layer/20261201T0000Z.png', 1, 1, 1, 'x')`); err != nil {
		t.Fatal(err)
	}
	res, err := p.Run(ctx, env)
	if err != nil {
		t.Fatal(err)
	}
	if res.RowsFetched != 1 || res.RowsInserted != 1 {
		t.Errorf("fetched %d inserted %d", res.RowsFetched, res.RowsInserted)
	}
	var n int
	var east float64
	if err := db.QueryRow(`SELECT count(*), max(east) FROM data.weather_image WHERE product = 'current_layer'`).Scan(&n, &east); err != nil {
		t.Fatal(err)
	}
	if n != 1 || east != 182 {
		t.Errorf("frames %d east %v", n, east)
	}
	f, err := os.Open(filepath.Join(img, "current_layer", "20261209T0700Z.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if m.Bounds().Dx() != 3 || m.Bounds().Dy() != 2 {
		t.Fatalf("size %v", m.Bounds())
	}
	// 1 m/s 往東
	if r, g, _, _ := m.At(0, 0).RGBA(); r>>8 != 191 || g>>8 != 127 {
		t.Errorf("east flow %d %d", r>>8, g>>8)
	}
	// 1 m/s 往北
	if r, g, _, _ := m.At(1, 0).RGBA(); r>>8 != 127 || g>>8 != 191 {
		t.Errorf("north flow %d %d", r>>8, g>>8)
	}
	if _, _, _, a := m.At(2, 0).RGBA(); a != 0 {
		t.Error("land must be transparent")
	}
	if res, err = p.Run(ctx, env); err != nil || res.RowsInserted != 0 {
		t.Errorf("same hour must not be stored twice %+v, %v", res, err)
	}
}

func TestCurrentWrap(t *testing.T) {
	old := currentArea
	currentArea.West, currentArea.South, currentArea.East, currentArea.North, currentArea.Step = -180, 0, 180, 0, 120
	t.Cleanup(func() { currentArea = old })

	db := testdb.New(t)
	dir := t.TempDir()
	body := `[` +
		`{"current":{"time":"2026-12-09T07:45","ocean_current_velocity":3.6,"ocean_current_direction":90}},` +
		`{"current":{"time":"2026-12-09T07:45","ocean_current_velocity":3.6,"ocean_current_direction":0}},` +
		`{"current":{"time":"2026-12-09T07:45","ocean_current_velocity":3.6,"ocean_current_direction":180}}]`
	if err := os.WriteFile(filepath.Join(dir, "m.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := pipelinetest.NewServer(t, map[string]string{"/marine": filepath.Join(dir, "m.json")})
	img := t.TempDir()
	p := &CurrentPipeline{URL: srv.URL + "/marine", Dir: img}
	if _, err := p.Run(context.Background(), srv.Env(db, time.Date(2026, 12, 9, 16, 0, 0, 0, pipeline.Taipei))); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(img, "current_layer", "20261209T0700Z.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if m.Bounds().Dx() != 4 {
		t.Fatalf("width %d", m.Bounds().Dx())
	}
	if m.At(3, 0) != m.At(0, 0) {
		t.Error("last column must repeat the first")
	}
}

func TestCurrentTimeout(t *testing.T) {
	p := &CurrentPipeline{}
	a := currentArea
	pts := int((a.East-a.West)/a.Step) * (int((a.North-a.South)/a.Step) + 1)
	batches := (pts + currentBatch - 1) / currentBatch
	if need := time.Duration(batches) * 4 * time.Minute; p.RunTimeout() < need {
		t.Errorf("timeout %v shorter than %v", p.RunTimeout(), need)
	}
}
