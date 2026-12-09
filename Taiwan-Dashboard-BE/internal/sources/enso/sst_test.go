// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package enso

import (
	"bytes"
	"context"
	"encoding/binary"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

// fakeNC 產生 days 天、2×3 格的 NetCDF。西北角是陸地，其餘距平是 1 到 5
func fakeNC(days int) []byte {
	var b bytes.Buffer
	u32 := func(v uint32) { binary.Write(&b, binary.BigEndian, v) }
	name := func(s string) {
		u32(uint32(len(s)))
		b.WriteString(s)
		for b.Len()%4 != 0 {
			b.WriteByte(0)
		}
	}
	lat := []float32{-0.5, 0.5}
	lon := []float32{179.5, 180.5, 181.5}
	type v struct {
		name string
		dims []uint32
		typ  uint32
		data []byte
	}
	enc := func(xs any) []byte {
		var o bytes.Buffer
		binary.Write(&o, binary.BigEndian, xs)
		return o.Bytes()
	}
	times := make([]float64, days)
	var anom []float32
	for d := range times {
		times[d] = float64(d * 86400)
		for i := 0; i < 6; i++ {
			a := float32(i)
			if i == 3 {
				a = -9.99
			}
			anom = append(anom, a)
		}
	}
	vars := []v{
		{"time", []uint32{0}, 6, enc(times)},
		{"latitude", []uint32{2}, 5, enc(lat)},
		{"longitude", []uint32{3}, 5, enc(lon)},
		{"anom", []uint32{0, 1, 2, 3}, 5, enc(anom)},
	}
	b.WriteString("CDF\x01")
	u32(0)
	u32(10)
	u32(4)
	for _, d := range []struct {
		n string
		l int
	}{{"time", days}, {"zlev", 1}, {"latitude", 2}, {"longitude", 3}} {
		name(d.n)
		u32(uint32(d.l))
	}
	u32(0)
	u32(0)
	u32(11)
	u32(uint32(len(vars)))
	headLen := b.Len()
	for _, x := range vars {
		headLen += 4 + (len(x.name)+3)&^3 + 4 + 4*len(x.dims) + 8 + 4 + 4 + 4
	}
	off := headLen
	for _, x := range vars {
		name(x.name)
		u32(uint32(len(x.dims)))
		for _, d := range x.dims {
			u32(d)
		}
		u32(0)
		u32(0)
		u32(x.typ)
		u32(uint32(len(x.data)))
		u32(uint32(off))
		off += len(x.data)
	}
	for _, x := range vars {
		b.Write(x.data)
	}
	return b.Bytes()
}

func TestSSTQuery(t *testing.T) {
	got := sstQuery(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC))
	want := "?anom%5B(2026-10-01T12:00:00Z):1:(2026-10-31T12:00:00Z)%5D%5B(0.0)%5D%5B(-30.0):4:(30.0)%5D%5B(120.0):4:(280.0)%5D"
	if got != want {
		t.Errorf("query %s", got)
	}
}

func TestMonthMean(t *testing.T) {
	g, err := monthMean(fakeNC(26))
	if err != nil {
		t.Fatal(err)
	}
	if g.w != 3 || g.h != 2 || g.v[1] != 1 || g.v[5] != 5 || !math.IsNaN(g.v[3]) {
		t.Errorf("grid %+v", g)
	}
	if b := g.bounds(); b != [4]float64{179, -1, 182, 1} {
		t.Errorf("bounds %v", b)
	}
	data, err := g.render()
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a == 0xffff {
		t.Error("land must be translucent")
	}
	if r, _, bl, _ := img.At(2, 0).RGBA(); r <= bl {
		t.Error("warm water must be red")
	}
	if _, err := monthMean(fakeNC(19)); err == nil {
		t.Error("incomplete month must fail")
	}
	if _, err := readNetCDF([]byte("not a netcdf")); err == nil {
		t.Error("bad file must fail")
	}
}

func TestSSTRun(t *testing.T) {
	db := testdb.New(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "month.nc"), fakeNC(31), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := pipelinetest.NewServer(t, map[string]string{"/sst.nc": filepath.Join(dir, "month.nc")})
	env := srv.Env(db, time.Date(2026, 12, 9, 3, 0, 0, 0, pipeline.Taipei))
	img := t.TempDir()
	p := &SSTPipeline{URL: srv.URL + "/sst.nc", Dir: img}
	ctx := context.Background()

	if _, err := db.Exec(`INSERT INTO data.weather_image (product, observed_at, file, width, height, bytes, sha256)
		VALUES ('sst_anom_layer', '2020-01-01', 'sst_anom_layer/2020-01.png', 1, 1, 1, 'x')`); err != nil {
		t.Fatal(err)
	}
	res, err := p.Run(ctx, env)
	if err != nil {
		t.Fatal(err)
	}
	if res.RowsFetched != 24 || res.RowsInserted != 24 {
		t.Errorf("fetched %d inserted %d", res.RowsFetched, res.RowsInserted)
	}
	if got := res.LastObservedAt.Format("2006-01"); got != "2026-11" {
		t.Errorf("observed %s", got)
	}
	var n int
	var first time.Time
	var east float64
	if err := db.QueryRow(`SELECT count(*), min(observed_at), max(east) FROM data.weather_image WHERE product = 'sst_anom_layer'`).
		Scan(&n, &first, &east); err != nil {
		t.Fatal(err)
	}
	if n != 24 || first.UTC().Format("2006-01") != "2024-12" || east != 182 {
		t.Errorf("frames %d from %s east %v", n, first, east)
	}
	if _, err := os.Stat(filepath.Join(img, "sst_anom_layer", "20261101T0000Z.png")); err != nil {
		t.Error(err)
	}
	if res, err = p.Run(ctx, env); err != nil || res.RowsFetched != 0 {
		t.Errorf("existing months must not be fetched again %+v, %v", res, err)
	}
}
