// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package enso

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/sources/weather"
)

const DefaultSSTURL = "https://coastwatch.pfeg.noaa.gov/erddap/griddap/ncdcOisst21NrtAgg.nc"

const (
	SSTProduct = "sst_anom_layer"
	sstMonths  = 24
	sstMax     = 4.0
	sstMinDays = 20
)

// SSTPipeline 把 NOAA OISST 每日海溫距平平均成月資料，畫成熱帶太平洋的距平圖
type SSTPipeline struct {
	URL string
	Dir string // IMAGE_DIR
}

func (p *SSTPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           SSTProduct,
		Name:         "太平洋海溫距平圖",
		SourceAgency: "美國國家海洋暨大氣總署 國家環境資訊中心（NOAA NCEI）",
		SourceURL:    "https://www.ncei.noaa.gov/products/optimum-interpolation-sst",
		License:      "可免費使用與再散布",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   70 * 24 * time.Hour,
	}
}

func sstQuery(month time.Time) string {
	last := month.AddDate(0, 1, -1)
	return fmt.Sprintf("?anom%%5B(%s):1:(%s)%%5D%%5B(0.0)%%5D%%5B(-30.0):4:(30.0)%%5D%%5B(120.0):4:(280.0)%%5D",
		month.Format(time.DateOnly)+"T12:00:00Z", last.Format(time.DateOnly)+"T12:00:00Z")
}

func (p *SSTPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	if p.Dir == "" {
		return res, errors.New("IMAGE_DIR 沒有設定")
	}
	now := env.Now().UTC()
	this := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	newest := this.AddDate(0, -1, 0)
	if now.Sub(this) < 4*24*time.Hour {
		newest = this.AddDate(0, -2, 0)
	}
	oldest := newest.AddDate(0, -(sstMonths - 1), 0)
	for m := oldest; !m.After(newest); m = m.AddDate(0, 1, 0) {
		exists, err := weather.FrameExists(ctx, env, SSTProduct, m)
		if err != nil {
			return res, err
		}
		if exists {
			res.ObserveTime(m)
			continue
		}
		url := p.URL + sstQuery(m)
		body, err := env.Fetch.Get(ctx, url, url)
		if err != nil {
			return res, fmt.Errorf("%s：%w", m.Format("2006-01"), err)
		}
		res.RowsFetched++
		g, err := monthMean(body)
		if err != nil {
			return res, fmt.Errorf("%s：%w", m.Format("2006-01"), err)
		}
		data, err := g.render()
		if err != nil {
			return res, err
		}
		bounds := g.bounds()
		if err := weather.SaveFrame(ctx, env, p.Dir, weather.Frame{Product: SSTProduct, ObservedAt: m,
			Ext: ".png", Data: data, Width: g.w, Height: g.h, Bounds: &bounds}); err != nil {
			return res, err
		}
		res.RowsInserted++
		res.ObserveTime(m)
	}
	if err := p.prune(ctx, env, oldest); err != nil {
		res.Warnf("清除舊影像失敗：%v", err)
	}
	return res, nil
}

func (p *SSTPipeline) prune(ctx context.Context, env pipeline.Env, before time.Time) error {
	rows, err := env.DB.QueryContext(ctx,
		`DELETE FROM data.weather_image WHERE product = $1 AND observed_at < $2 RETURNING file`, SSTProduct, before)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			return err
		}
		if err := os.Remove(filepath.Join(p.Dir, filepath.FromSlash(f))); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return rows.Err()
}

type sstGrid struct {
	w, h     int
	lat, lon []float64
	v        []float64 // 由南往北、由西往東，沒有資料是 NaN
}

func validAnom(v float64) bool {
	return !math.IsNaN(v) && v >= -12 && v <= 12 && math.Abs(v+9.99) > 0.001
}

func monthMean(body []byte) (*sstGrid, error) {
	f, err := readNetCDF(body)
	if err != nil {
		return nil, err
	}
	lat, err := f.floats("latitude")
	if err != nil {
		return nil, err
	}
	lon, err := f.floats("longitude")
	if err != nil {
		return nil, err
	}
	times, err := f.floats("time")
	if err != nil {
		return nil, err
	}
	anom, err := f.floats("anom")
	if err != nil {
		return nil, err
	}
	if len(times) < sstMinDays {
		return nil, fmt.Errorf("只有 %d 天的資料，這個月還不完整", len(times))
	}
	n := len(lat) * len(lon)
	if n < 4 || len(anom) != n*len(times) {
		return nil, errors.New("格點數量不對")
	}
	g := &sstGrid{w: len(lon), h: len(lat), lat: lat, lon: lon, v: make([]float64, n)}
	land := 0
	for i := 0; i < n; i++ {
		sum, cnt := 0.0, 0
		for d := range times {
			if v := anom[d*n+i]; validAnom(v) {
				sum += v
				cnt++
			}
		}
		if cnt*2 < len(times) {
			g.v[i] = math.NaN()
			land++
			continue
		}
		g.v[i] = sum / float64(cnt)
	}
	if land*2 > n {
		return nil, fmt.Errorf("只有 %d/%d 個格點有資料", n-land, n)
	}
	return g, nil
}

func (g *sstGrid) bounds() [4]float64 {
	dx := (g.lon[g.w-1] - g.lon[0]) / float64(g.w-1)
	dy := (g.lat[g.h-1] - g.lat[0]) / float64(g.h-1)
	south, north := math.Min(g.lat[0], g.lat[g.h-1]), math.Max(g.lat[0], g.lat[g.h-1])
	return [4]float64{g.lon[0] - dx/2, south - math.Abs(dy)/2, g.lon[g.w-1] + dx/2, north + math.Abs(dy)/2}
}

var sstStops = []struct {
	v float64
	c [3]uint8
}{
	{-4, [3]uint8{0x21, 0x66, 0xac}},
	{-2, [3]uint8{0x67, 0xa9, 0xcf}},
	{-0.5, [3]uint8{0xd1, 0xe5, 0xf0}},
	{0, [3]uint8{0xf7, 0xf7, 0xf7}},
	{0.5, [3]uint8{0xfd, 0xdb, 0xc7}},
	{2, [3]uint8{0xef, 0x8a, 0x62}},
	{4, [3]uint8{0xb2, 0x18, 0x2b}},
}

func sstColor(v float64) color.NRGBA {
	v = math.Max(-sstMax, math.Min(sstMax, v))
	for i := 1; i < len(sstStops); i++ {
		a, b := sstStops[i-1], sstStops[i]
		if v <= b.v {
			t := (v - a.v) / (b.v - a.v)
			mix := func(k int) uint8 { return uint8(math.Round(float64(a.c[k]) + t*(float64(b.c[k])-float64(a.c[k])))) }
			return color.NRGBA{mix(0), mix(1), mix(2), 255}
		}
	}
	c := sstStops[len(sstStops)-1].c
	return color.NRGBA{c[0], c[1], c[2], 255}
}

func (g *sstGrid) render() ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, g.w, g.h))
	northUp := g.lat[0] < g.lat[g.h-1]
	for y := 0; y < g.h; y++ {
		row := y
		if northUp {
			row = g.h - 1 - y
		}
		for x := 0; x < g.w; x++ {
			v := g.v[row*g.w+x]
			if math.IsNaN(v) {
				img.SetNRGBA(x, y, color.NRGBA{128, 128, 128, 140})
				continue
			}
			img.SetNRGBA(x, y, sstColor(v))
		}
	}
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
