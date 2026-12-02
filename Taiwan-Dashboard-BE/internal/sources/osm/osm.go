// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package osm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultURL = "https://overpass-api.de/api/interpreter"

// Query 一次取得全臺灣的便利商店、超市、咖啡廳與有名稱的公園。
const Query = `[out:json][timeout:170];
area["ISO3166-1"="TW"][admin_level=2]->.tw;
(
  nwr["shop"~"^(convenience|supermarket)$"](area.tw);
  nwr["amenity"="cafe"](area.tw);
  nwr["leisure"="park"]["name"](area.tw);
);
out center tags;`

type Place struct {
	ID, Category, Name, Brand, Hours string
	Lat, Lng                         float64
}

var categoryNames = map[string]string{
	"convenience": "便利商店",
	"supermarket": "超市",
	"cafe":        "咖啡廳",
	"park":        "公園",
}

func category(tags map[string]string) string {
	switch {
	case tags["shop"] == "convenience":
		return "convenience"
	case tags["shop"] == "supermarket":
		return "supermarket"
	case tags["amenity"] == "cafe":
		return "cafe"
	case tags["leisure"] == "park":
		return "park"
	}
	return ""
}

func first(tags map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(tags[k]); v != "" {
			return v
		}
	}
	return ""
}

// Parse 讀 Overpass 的 JSON。沒有座標或不在臺灣範圍的略過。
func Parse(body []byte) ([]Place, error) {
	var doc struct {
		Elements []struct {
			Type   string                      `json:"type"`
			ID     int64                       `json:"id"`
			Lat    *float64                    `json:"lat"`
			Lon    *float64                    `json:"lon"`
			Center *struct{ Lat, Lon float64 } `json:"center"`
			Tags   map[string]string           `json:"tags"`
		} `json:"elements"`
		Remark string `json:"remark"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(body), &doc); err != nil {
		return nil, fmt.Errorf("decode overpass: %w", err)
	}
	if doc.Remark != "" && len(doc.Elements) == 0 {
		return nil, fmt.Errorf("overpass: %s", pipeline.Truncate(doc.Remark, 200))
	}
	var out []Place
	seen := map[string]bool{}
	for _, e := range doc.Elements {
		cat := category(e.Tags)
		if cat == "" || e.Type == "" {
			continue
		}
		var lat, lng float64
		switch {
		case e.Lat != nil && e.Lon != nil:
			lat, lng = *e.Lat, *e.Lon
		case e.Center != nil:
			lat, lng = e.Center.Lat, e.Center.Lon
		default:
			continue
		}
		if lat < 21.5 || lat > 26.5 || lng < 118 || lng > 122.5 {
			continue
		}
		brand := first(e.Tags, "brand:zh", "brand")
		name := first(e.Tags, "name:zh-Hant", "name:zh", "name")
		if name == "" {
			if cat == "park" {
				continue
			}
			name = brand
		}
		if name == "" {
			name = categoryNames[cat]
		}
		if b := first(e.Tags, "branch:zh", "branch"); b != "" && !strings.Contains(name, b) {
			name += " " + b
		}
		id := e.Type[:1] + fmt.Sprint(e.ID)
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, Place{ID: id, Category: cat, Name: pipeline.Truncate(name, 200),
			Brand: pipeline.Truncate(brand, 100), Hours: pipeline.Truncate(first(e.Tags, "opening_hours"), 200),
			Lat: lat, Lng: lng})
	}
	return out, nil
}

type Pipeline struct {
	URL    string
	Client *http.Client // nil uses a client with a long timeout
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "osm_place",
		Name:         "便利商店、超市、咖啡廳與公園",
		SourceAgency: "OpenStreetMap 貢獻者",
		SourceURL:    "https://www.openstreetmap.org/copyright",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   75 * 24 * time.Hour,
		License:      "ODbL 1.0",
	}
}

const maxBody = 80 << 20

func (p *Pipeline) fetch(ctx context.Context, ua string) ([]byte, error) {
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 200 * time.Second}
	}
	var last error
	for attempt := 0; attempt < 4; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Minute):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.URL,
			strings.NewReader(url.Values{"data": {Query}}.Encode()))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("User-Agent", ua)
		resp, err := client.Do(req)
		if err != nil {
			last = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
		resp.Body.Close()
		if err != nil {
			last = err
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			last = fmt.Errorf("POST %s: HTTP %d", p.URL, resp.StatusCode)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("POST %s: HTTP %d", p.URL, resp.StatusCode)
		}
		if len(body) > maxBody {
			return nil, errors.New("overpass response too large")
		}
		return body, nil
	}
	return nil, last
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	ua := "dashboard.tw (+https://dashboard.tw)"
	if env.Fetch != nil && env.Fetch.UserAgent != "" {
		ua = env.Fetch.UserAgent
	}
	body, err := p.fetch(ctx, ua)
	if err != nil {
		return res, err
	}
	list, err := Parse(body)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	count := map[string]int{}
	for _, x := range list {
		count[x.Category]++
	}
	for cat := range categoryNames {
		if count[cat] < 50 {
			return res, fmt.Errorf("%s 只有 %d 筆", categoryNames[cat], count[cat])
		}
	}
	rows := make([][]any, 0, len(list))
	for _, x := range list {
		rows = append(rows, []any{x.ID, x.Category, x.Name, pipeline.NullIfEmpty(x.Brand),
			pipeline.NullIfEmpty(x.Hours), x.Lat, x.Lng})
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.osm_place`); err != nil {
		return res, err
	}
	if res.RowsInserted, err = pipeline.InsertRows(ctx, tx, `INSERT INTO data.osm_place
		(osm_id, category, name, brand, opening_hours, lat, lng) VALUES`, rows, ""); err != nil {
		return res, fmt.Errorf("insert osm places: %w", err)
	}
	res.ObserveTime(env.Now())
	return res, tx.Commit()
}
