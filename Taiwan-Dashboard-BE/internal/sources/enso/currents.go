// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package enso

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/sources/weather"
)

const DefaultCurrentURL = "https://marine-api.open-meteo.com/v1/marine"

const (
	CurrentProduct = "current_layer"
	CurrentMax     = 2.0 // m/s
	currentBatch   = 300
	currentKeep    = 3 * 24 * time.Hour
)

var currentArea = struct{ West, South, East, North, Step float64 }{0, -75, 360, 75, 3}

// CurrentPipeline 每天取 Open-Meteo 的海流，編成太平洋的海流影像
type CurrentPipeline struct {
	URL   string
	Dir   string        // IMAGE_DIR
	Pause time.Duration // Open-Meteo 免費額度每分鐘 600 個點
}

func (p *CurrentPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           CurrentProduct,
		Name:         "太平洋海流",
		SourceAgency: "Open-Meteo",
		SourceURL:    "https://open-meteo.com/en/docs/marine-weather-api",
		License:      "CC BY 4.0",
		UpdateFreq:   24 * time.Hour,
		StaleAfter:   3 * 24 * time.Hour,
	}
}

type marinePoint struct {
	Current struct {
		Time      string   `json:"time"`
		Velocity  *float64 `json:"ocean_current_velocity"`
		Direction *float64 `json:"ocean_current_direction"`
	} `json:"current"`
}

func (p *CurrentPipeline) RunTimeout() time.Duration { return 2 * time.Hour }

func (p *CurrentPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	if p.Dir == "" {
		return res, errors.New("IMAGE_DIR 沒有設定")
	}
	a := currentArea
	cols := int(math.Round((a.East-a.West)/a.Step)) + 1
	wrap := a.East-a.West >= 360
	if wrap {
		cols--
	}
	w := cols
	if wrap {
		w++
	}
	h := int(math.Round((a.North-a.South)/a.Step)) + 1
	type pt struct{ x, y int }
	pts := make([]pt, 0, cols*h)
	for y := 0; y < h; y++ {
		for x := 0; x < cols; x++ {
			pts = append(pts, pt{x, y})
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	enc := func(v float64) uint8 {
		v = math.Max(-CurrentMax, math.Min(CurrentMax, v))
		return uint8(math.Round((v + CurrentMax) / (2 * CurrentMax) * 254))
	}
	var at time.Time
	valid := 0
	for i := 0; i < len(pts); i += currentBatch {
		if i > 0 && p.Pause > 0 {
			select {
			case <-ctx.Done():
				return res, ctx.Err()
			case <-time.After(p.Pause):
			}
		}
		batch := pts[i:min(i+currentBatch, len(pts))]
		lats := make([]string, len(batch))
		lons := make([]string, len(batch))
		for k, q := range batch {
			lon := a.West + float64(q.x)*a.Step
			if lon > 180 {
				lon -= 360
			}
			lats[k] = strconv.FormatFloat(a.North-float64(q.y)*a.Step, 'f', -1, 64)
			lons[k] = strconv.FormatFloat(lon, 'f', -1, 64)
		}
		url := p.URL + "?latitude=" + strings.Join(lats, ",") + "&longitude=" + strings.Join(lons, ",") +
			"&current=ocean_current_velocity,ocean_current_direction"
		body, err := env.Fetch.Get(ctx, url, p.URL)
		if err != nil {
			return res, err
		}
		res.RowsFetched++
		var got []marinePoint
		if err := json.Unmarshal(body, &got); err != nil {
			return res, fmt.Errorf("海流資料格式不對：%w", err)
		}
		if len(got) != len(batch) {
			return res, fmt.Errorf("要了 %d 個點，只回傳 %d 個", len(batch), len(got))
		}
		for k, g := range got {
			c := g.Current
			if at.IsZero() {
				if t, err := time.Parse("2006-01-02T15:04", c.Time); err == nil {
					at = t.Truncate(time.Hour)
				}
			}
			if c.Velocity == nil || c.Direction == nil {
				continue
			}
			speed := *c.Velocity / 3.6
			rad := *c.Direction * math.Pi / 180
			img.SetNRGBA(batch[k].x, batch[k].y, color.NRGBA{enc(speed * math.Sin(rad)), enc(speed * math.Cos(rad)), 0, 255})
			valid++
		}
	}
	if at.IsZero() {
		return res, errors.New("海流資料沒有時間")
	}
	if wrap {
		for y := 0; y < h; y++ {
			img.SetNRGBA(w-1, y, img.NRGBAAt(0, y))
		}
	}
	if valid < cols*h/3 {
		return res, fmt.Errorf("只有 %d/%d 個格點有海流資料", valid, cols*h)
	}
	exists, err := weather.FrameExists(ctx, env, CurrentProduct, at)
	if err != nil {
		return res, err
	}
	if !exists {
		var buf bytes.Buffer
		if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, img); err != nil {
			return res, err
		}
		b := [4]float64{a.West, a.South, a.East, a.North}
		if err := weather.SaveFrame(ctx, env, p.Dir, weather.Frame{Product: CurrentProduct, ObservedAt: at,
			Ext: ".png", Data: buf.Bytes(), Width: w, Height: h, Bounds: &b}); err != nil {
			return res, err
		}
		res.RowsInserted++
	}
	res.ObserveTime(at)
	if err := pruneProduct(ctx, env, p.Dir, CurrentProduct, `observed_at < $2`, env.Now().Add(-currentKeep)); err != nil {
		res.Warnf("清除舊影像失敗：%v", err)
	}
	return res, nil
}
