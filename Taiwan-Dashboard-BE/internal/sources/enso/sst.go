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

	"golang.org/x/sync/errgroup"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/sources/weather"
)

const DefaultSSTURL = "https://gibs.earthdata.nasa.gov/wmts/epsg3857/best/GHRSST_L4_MUR_Sea_Surface_Temperature_Anomalies/default"

const (
	SSTProduct = "sst_anom_layer"
	sstMonths  = 24
	sstZoom    = 2
	sstTile    = 256
)

var (
	sstExtent = [4]float64{0, -60, 360, 60}
	sstDays   = []int{15, 14, 16, 13, 17}
)

// SSTPipeline 每月取 NASA GIBS 的 MUR 海溫距平圖磚，拼成太平洋的距平圖
type SSTPipeline struct {
	URL  string
	Dir  string // IMAGE_DIR
	Zoom int
}

func (p *SSTPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           SSTProduct,
		Name:         "太平洋海溫距平圖",
		SourceAgency: "美國國家航空暨太空總署 噴射推進實驗室（NASA JPL）",
		SourceURL:    "https://podaac.jpl.nasa.gov/dataset/MUR-JPL-L4-GLOB-v4.1",
		License:      "可免費使用與再散布",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   70 * 24 * time.Hour,
	}
}

type tileRange struct {
	z, x0, x1, y0, y1 int
}

func sstTiles(z int) tileRange {
	n := float64(int(1) << z)
	tx := func(lon float64) float64 { return (lon + 180) / 360 * n }
	ty := func(lat float64) float64 {
		r := lat * math.Pi / 180
		return (1 - math.Log(math.Tan(r)+1/math.Cos(r))/math.Pi) / 2 * n
	}
	return tileRange{z,
		int(math.Floor(tx(sstExtent[0]))), int(math.Ceil(tx(sstExtent[2]))) - 1,
		int(math.Floor(ty(sstExtent[3]))), int(math.Ceil(ty(sstExtent[1]))) - 1}
}

func (r tileRange) bounds() [4]float64 {
	n := float64(int(1) << r.z)
	lat := func(y int) float64 { return math.Atan(math.Sinh(math.Pi*(1-2*float64(y)/n))) * 180 / math.Pi }
	return [4]float64{float64(r.x0)/n*360 - 180, lat(r.y1 + 1), float64(r.x1+1)/n*360 - 180, lat(r.y0)}
}

func (p *SSTPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	if p.Dir == "" {
		return res, errors.New("IMAGE_DIR 沒有設定")
	}
	z := p.Zoom
	if z == 0 {
		z = sstZoom
	}
	tiles := sstTiles(z)
	now := env.Now().UTC()
	newest := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	if now.Before(newest.AddDate(0, 0, sstDays[0]+2)) {
		newest = newest.AddDate(0, -1, 0)
	}
	oldest := newest.AddDate(0, -(sstMonths - 1), 0)
	for m := oldest; !m.After(newest); m = m.AddDate(0, 1, 0) {
		have, err := p.haveMonth(ctx, env, m)
		if err != nil {
			return res, err
		}
		if !have.IsZero() {
			res.ObserveTime(have)
			continue
		}
		var data []byte
		var w, h int
		var day time.Time
		for _, d := range sstDays {
			day = m.AddDate(0, 0, d-1).Add(9 * time.Hour)
			if day.After(now) {
				continue
			}
			img, err := p.mosaic(ctx, env, tiles, day)
			if err != nil {
				return res, fmt.Errorf("%s：%w", day.Format(time.DateOnly), err)
			}
			res.RowsFetched++
			if coverage(img) < 0.3 {
				continue
			}
			var buf bytes.Buffer
			if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, feather(img)); err != nil {
				return res, err
			}
			data, w, h = buf.Bytes(), img.Bounds().Dx(), img.Bounds().Dy()
			break
		}
		if data == nil {
			res.Warnf("%s 沒有可用的影像", m.Format("2006-01"))
			continue
		}
		b := tiles.bounds()
		if err := weather.SaveFrame(ctx, env, p.Dir, weather.Frame{Product: SSTProduct, ObservedAt: day,
			Ext: ".png", Data: data, Width: w, Height: h, Bounds: &b}); err != nil {
			return res, err
		}
		res.RowsInserted++
		res.ObserveTime(day)
	}
	if err := pruneProduct(ctx, env, p.Dir, SSTProduct,
		`(observed_at < $2 OR EXTRACT(DAY FROM observed_at AT TIME ZONE 'UTC') NOT BETWEEN 10 AND 20)`, oldest); err != nil {
		res.Warnf("清除舊影像失敗：%v", err)
	}
	return res, nil
}

const monthFrame = `product = $1 AND observed_at >= $2 AND observed_at < $3
	AND EXTRACT(DAY FROM observed_at AT TIME ZONE 'UTC') BETWEEN 10 AND 20`

func (p *SSTPipeline) haveMonth(ctx context.Context, env pipeline.Env, m time.Time) (time.Time, error) {
	var t *time.Time
	err := env.DB.QueryRowContext(ctx, `SELECT max(observed_at) FROM data.weather_image WHERE `+monthFrame,
		SSTProduct, m, m.AddDate(0, 1, 0)).Scan(&t)
	if err != nil || t == nil {
		return time.Time{}, err
	}
	return *t, nil
}

func (p *SSTPipeline) mosaic(ctx context.Context, env pipeline.Env, r tileRange, day time.Time) (*image.Paletted, error) {
	cols, rows := r.x1-r.x0+1, r.y1-r.y0+1
	parts := make([]image.Image, cols*rows)
	n := 1 << r.z
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(6)
	for j := 0; j < rows; j++ {
		for i := 0; i < cols; i++ {
			url := fmt.Sprintf("%s/%s/GoogleMapsCompatible_Level7/%d/%d/%d.png",
				p.URL, day.Format(time.DateOnly), r.z, r.y0+j, ((r.x0+i)%n+n)%n)
			k := j*cols + i
			g.Go(func() error {
				body, err := env.Fetch.Get(gctx, url, url)
				if err != nil {
					return err
				}
				img, err := png.Decode(bytes.NewReader(body))
				if err != nil {
					return fmt.Errorf("圖磚 %s：%w", url, err)
				}
				parts[k] = img
				return nil
			})
		}
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	pal := color.Palette{color.NRGBA{}}
	index := map[color.NRGBA]uint8{{}: 0}
	out := image.NewPaletted(image.Rect(0, 0, cols*sstTile, rows*sstTile), nil)
	for k, img := range parts {
		ox, oy := k%cols*sstTile, k/cols*sstTile
		b := img.Bounds()
		if b.Dx() != sstTile || b.Dy() != sstTile {
			return nil, fmt.Errorf("圖磚大小是 %dx%d", b.Dx(), b.Dy())
		}
		for y := 0; y < sstTile; y++ {
			for x := 0; x < sstTile; x++ {
				c := color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
				if c.A == 0 {
					continue
				}
				i, ok := index[c]
				if !ok {
					if len(pal) == 256 {
						return nil, errors.New("圖磚顏色超過 256 種")
					}
					i = uint8(len(pal))
					index[c] = i
					pal = append(pal, c)
				}
				out.SetColorIndex(ox+x, oy+y, i)
			}
		}
	}
	out.Palette = pal
	return out, nil
}

func coverage(img *image.Paletted) float64 {
	n := 0
	for _, v := range img.Pix {
		if v != 0 {
			n++
		}
	}
	return float64(n) / float64(len(img.Pix))
}

// feather 讓影像四邊漸漸透明，跟底圖自然接在一起
func feather(src *image.Paletted) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewNRGBA(b)
	edge := func(i, n int, frac float64) float64 {
		d := math.Min(float64(i), float64(n-1-i)) / (float64(n) * frac)
		if d >= 1 {
			return 1
		}
		return d * d * (3 - 2*d)
	}
	for y := 0; y < h; y++ {
		fy := edge(y, h, 0.14)
		for x := 0; x < w; x++ {
			c := src.Palette[src.Pix[y*src.Stride+x]].(color.NRGBA)
			if c.A == 0 {
				continue
			}
			c.A = uint8(math.Round(float64(c.A) * fy * edge(x, w, 0.08)))
			out.SetNRGBA(x, y, c)
		}
	}
	return out
}

func pruneProduct(ctx context.Context, env pipeline.Env, dir, product, cond string, arg any) error {
	rows, err := env.DB.QueryContext(ctx, `DELETE FROM data.weather_image WHERE product = $1 AND `+cond+`
		RETURNING file`, product, arg)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			return err
		}
		if err := os.Remove(filepath.Join(dir, filepath.FromSlash(f))); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return rows.Err()
}
