// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen

import (
	"context"
	"time"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/pipeline"
)

// AirStation 是一個空品測站的最新觀測，欄位和單位跟公開資料集 aqi_obs 一樣
type AirStation struct {
	SiteID     int       `json:"site_id"`
	Name       string    `json:"name"`
	ObservedAt time.Time `json:"observed_at"`
	AQI        *int      `json:"aqi"`
	Status     *string   `json:"status"`
	Pollutant  *string   `json:"pollutant"`
	PM25       *float64  `json:"pm25"`
	PM25Avg    *float64  `json:"pm25_avg"`
	PM10       *float64  `json:"pm10"`
	PM10Avg    *float64  `json:"pm10_avg"`
	O3         *float64  `json:"o3"`
	O38hr      *float64  `json:"o3_8hr"`
	NO2        *float64  `json:"no2"`
	SO2        *float64  `json:"so2"`
	CO         *float64  `json:"co"`
	CO8hr      *float64  `json:"co_8hr"`
}

type AirStations struct {
	County    string       `json:"county"`
	Stations  []AirStation `json:"stations"`
	UpdatedAt *string      `json:"-"`
	Stale     bool         `json:"-"`
}

const airDataset = "aqi_obs"

func (s *Service) AirStations(ctx context.Context, county string) (*AirStations, error) {
	cat, catStale, err := s.Catalog(ctx)
	if err != nil {
		return nil, err
	}
	if county == "" {
		return nil, badRequest("invalid_county", "請提供縣市代碼")
	}
	if !cat.IsCounty(county) {
		return nil, badRequest("invalid_county", "縣市代碼不存在："+county)
	}
	list, info, err := s.air.Get(ctx, county, []string{airDataset}, minDataTTL,
		func(ctx context.Context) ([]AirStation, error) { return s.loadAirStations(ctx, county) })
	if err != nil {
		return nil, err
	}
	sources, srcStale, err := s.Sources(ctx, &component.Component{DatasetIDs: []string{airDataset}})
	if err != nil {
		return nil, err
	}
	out := &AirStations{County: county, Stations: list, Stale: info.Stale || catStale || srcStale}
	for _, src := range sources {
		out.UpdatedAt = src.LastIngestedAt
		out.Stale = out.Stale || sourceLate(src, s.Now())
	}
	return out, nil
}

func (s *Service) loadAirStations(ctx context.Context, county string) ([]AirStation, error) {
	rows, err := s.App.QueryContext(ctx, `
		SELECT o.site_id, s.name, o.observed_at, o.aqi, o.status, o.pollutant,
		       o.pm25_ug_m3::float8, o.pm25_avg_ug_m3::float8, o.pm10_ug_m3::float8, o.pm10_avg_ug_m3::float8,
		       o.o3_ppb::float8, o.o3_8hr_ppb::float8, o.no2_ppb::float8, o.so2_ppb::float8,
		       o.co_ppm::float8, o.co_8hr_ppm::float8
		FROM data.aqi_obs_current o
		JOIN ref.aqi_site s USING (site_id)
		WHERE s.county_code = $1
		ORDER BY o.aqi DESC NULLS LAST, s.name`, county)
	if err != nil {
		return nil, err
	}
	out := []AirStation{}
	for rows.Next() {
		var a AirStation
		if err := rows.Scan(&a.SiteID, &a.Name, &a.ObservedAt, &a.AQI, &a.Status, &a.Pollutant,
			&a.PM25, &a.PM25Avg, &a.PM10, &a.PM10Avg, &a.O3, &a.O38hr, &a.NO2, &a.SO2, &a.CO, &a.CO8hr); err != nil {
			rows.Close()
			return nil, err
		}
		a.ObservedAt = a.ObservedAt.In(pipeline.Taipei)
		out = append(out, a)
	}
	return out, closeRows(rows)
}
