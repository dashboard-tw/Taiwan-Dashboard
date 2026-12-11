// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package tourism

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultRestaurantURL = base + "Restaurant-json.zip"

type Restaurant struct {
	ID, Name, County, Town, Address, Phone, Hours string
	Lon, Lat                                      *float64
}

func ParseRestaurants(body []byte) ([]Restaurant, error) {
	js, err := unzip(body)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Restaurants []struct {
			ID     string `json:"RestaurantID"`
			Name   string `json:"RestaurantName"`
			Lat    flex   `json:"PositionLat"`
			Lon    flex   `json:"PositionLon"`
			Postal postal `json:"PostalAddress"`
			Tels   []struct {
				Tel string `json:"Tel"`
			} `json:"Telephones"`
			Hours string `json:"ServiceTimeInfo"`
		} `json:"Restaurants"`
	}
	if err := json.Unmarshal(js, &doc); err != nil {
		return nil, fmt.Errorf("decode restaurants: %w", err)
	}
	var out []Restaurant
	for _, r := range doc.Restaurants {
		x := Restaurant{ID: strings.TrimSpace(r.ID), Name: strings.TrimSpace(r.Name), County: r.Postal.CityCode,
			Town: r.Postal.Town, Address: r.Postal.address(), Hours: pipeline.Truncate(strings.TrimSpace(r.Hours), 300)}
		if x.ID == "" || x.Name == "" || len(x.ID) > 60 {
			continue
		}
		if len(r.Tels) > 0 {
			x.Phone = pipeline.Truncate(strings.TrimSpace(r.Tels[0].Tel), 40)
		}
		x.Lon, x.Lat = point(r.Lat, r.Lon)
		out = append(out, x)
	}
	return out, nil
}

type RestaurantPipeline struct {
	URL string
}

func (p *RestaurantPipeline) Dataset() pipeline.Dataset {
	d := dataset("tourism_restaurant", "在地美食", "https://data.gov.tw/dataset/7779")
	d.UpdateFreq = 60 * 24 * time.Hour
	d.StaleAfter = 150 * 24 * time.Hour
	return d
}

func (p *RestaurantPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	list, err := ParseRestaurants(body)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	if len(list) == 0 {
		return res, errors.New("在地美食是空的")
	}
	known, err := fetchCounties(ctx, env)
	if err != nil {
		return res, err
	}
	tx, err := pipeline.Begin(ctx, env.DB)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for _, r := range list {
		var county any
		if known[r.County] {
			county = r.County
		}
		lon, lat := pointArgs(r.Lon, r.Lat)
		if err := tx.Exec(fmt.Sprintf("upsert restaurant %s", r.ID), &res.RowsInserted, `
			INSERT INTO ref.tourism_restaurant (restaurant_id, name, county_code, town, address, phone, hours, geom)
			VALUES ($1, $2, $3, $4, $5, $6, $7,
			        CASE WHEN $8::float8 IS NULL THEN NULL ELSE ST_SetSRID(ST_MakePoint($8, $9), 4326) END)
			ON CONFLICT (restaurant_id) DO UPDATE SET
				name = EXCLUDED.name, county_code = EXCLUDED.county_code, town = EXCLUDED.town,
				address = EXCLUDED.address, phone = EXCLUDED.phone, hours = EXCLUDED.hours, geom = EXCLUDED.geom,
				last_seen_at = now()`,
			r.ID, r.Name, county, pipeline.NullIfEmpty(r.Town), pipeline.NullIfEmpty(r.Address),
			pipeline.NullIfEmpty(r.Phone), pipeline.NullIfEmpty(r.Hours), lon, lat); err != nil {
			return res, err
		}
	}
	if err := tx.Flush(); err != nil {
		return res, err
	}
	res.ObserveTime(env.Now())
	if err := tx.Commit(); err != nil {
		return res, err
	}
	return res, nil
}
