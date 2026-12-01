// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package flood

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const (
	DefaultLatestURL = "https://opendata.wra.gov.tw/api/v2/1b991bbb-ad85-4e7a-b931-06ce8749d3ed?sort=_importdate%20asc&format=JSON"
	DefaultBasicURL  = "https://opendata.wra.gov.tw/api/v2/21c50be1-7c4a-4fdf-a386-790625e984e7?sort=_importdate%20asc&format=JSON"
)

const FloodedCM = 10

const (
	basicMaxAge   = 24 * time.Hour
	basicMinRetry = time.Hour
)

type Reading struct {
	Code, Name, Authority string
	Lon, Lat              *float64
	Depth                 *float64
	Observed              time.Time
}

type Station struct {
	Code, Name, Authority string
	Lon, Lat              *float64
}

type Latest struct {
	SensorID string
	Depth    float64
	Observed time.Time
}

func ParseBasic(body []byte) (map[string]Station, error) {
	var rows []struct {
		Category  string `json:"category"`
		Org       string `json:"orgname"`
		SensorID  string `json:"sensorid"`
		Code      string `json:"observatoryidentifier"`
		Name      string `json:"observatoryname"`
		Longitude string `json:"longitude"`
		Latitude  string `json:"latitude"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(body), &rows); err != nil {
		return nil, fmt.Errorf("decode flood sensor list: %w", err)
	}
	out := map[string]Station{}
	for _, r := range rows {
		s := Station{Code: strings.TrimSpace(r.Code), Name: strings.TrimSpace(r.Name), Authority: strings.TrimSpace(r.Org)}
		id := strings.TrimSpace(r.SensorID)
		if strings.TrimSpace(r.Category) != "淹水深度" || id == "" || s.Code == "" || s.Name == "" || len(s.Code) > 40 {
			continue
		}
		lon, err1 := strconv.ParseFloat(strings.TrimSpace(r.Longitude), 64)
		lat, err2 := strconv.ParseFloat(strings.TrimSpace(r.Latitude), 64)
		if err1 == nil && err2 == nil && lat > 21 && lat < 27 && lon > 118 && lon < 123 {
			s.Lon, s.Lat = &lon, &lat
		}
		out[id] = s
	}
	return out, nil
}

func ParseLatest(body []byte) ([]Latest, error) {
	var rows []struct {
		SensorID string `json:"sensorid"`
		Value    string `json:"latestvalue"`
		Time     string `json:"timestamp"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(body), &rows); err != nil {
		return nil, fmt.Errorf("decode flood depths: %w", err)
	}
	var out []Latest
	for _, r := range rows {
		d, err := strconv.ParseFloat(strings.TrimSpace(r.Value), 64)
		if err != nil {
			continue
		}
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(r.Time))
		if err != nil {
			continue
		}
		out = append(out, Latest{SensorID: strings.TrimSpace(r.SensorID), Depth: d, Observed: t.In(pipeline.Taipei)})
	}
	return out, nil
}

type Pipeline struct {
	LatestURL, BasicURL string

	mu        sync.Mutex
	stations  map[string]Station
	fetchedAt time.Time
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "flood_sensor",
		Name:         "淹水感測器即時淹水深度",
		SourceAgency: "經濟部水利署",
		SourceURL:    "https://data.gov.tw/dataset/142980",
		UpdateFreq:   30 * time.Minute,
		StaleAfter:   2 * time.Hour,
	}
}

func (p *Pipeline) loadStations(ctx context.Context, env pipeline.Env, latest []Latest) (map[string]Station, error) {
	now := env.Now()
	need := p.stations == nil || now.Sub(p.fetchedAt) >= basicMaxAge
	if !need && now.Sub(p.fetchedAt) >= basicMinRetry {
		for _, l := range latest {
			if _, ok := p.stations[l.SensorID]; !ok {
				need = true
				break
			}
		}
	}
	if !need {
		return p.stations, nil
	}
	body, err := env.Fetch.Get(ctx, p.BasicURL, p.BasicURL)
	if err == nil {
		var st map[string]Station
		if st, err = ParseBasic(body); err == nil && len(st) > 0 {
			p.stations, p.fetchedAt = st, now
			return st, nil
		}
		if err == nil {
			err = errors.New("淹水感測器基本資料是空的")
		}
	}
	if p.stations != nil {
		return p.stations, nil
	}
	return nil, err
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.LatestURL, p.LatestURL)
	if err != nil {
		return res, err
	}
	readings, err := ParseLatest(body)
	if err != nil {
		return res, err
	}
	stations, err := p.loadStations(ctx, env, readings)
	if err != nil {
		return res, err
	}
	var all []Reading
	for _, l := range readings {
		s, ok := stations[l.SensorID]
		if !ok {
			continue
		}
		depth := l.Depth
		all = append(all, Reading{Code: s.Code, Name: s.Name, Authority: s.Authority, Lon: s.Lon, Lat: s.Lat, Depth: &depth, Observed: l.Observed})
	}
	res.RowsFetched = len(all)
	if len(all) == 0 {
		return res, errors.New("淹水感測器是空的")
	}
	now := env.Now()
	seen := map[string]bool{}
	var sensors, current, flooded [][]any
	var latest time.Time
	odd := 0
	for _, r := range all {
		if seen[r.Code] {
			continue
		}
		seen[r.Code] = true
		var point any
		if r.Lon != nil {
			point = fmt.Sprintf("POINT(%f %f)", *r.Lon, *r.Lat)
		}
		sensors = append(sensors, []any{r.Code, r.Name, pipeline.NullIfEmpty(r.Authority), point})
		if r.Depth == nil {
			continue
		}
		if *r.Depth < 0 || *r.Depth > 300 || r.Observed.After(now.Add(10*time.Minute)) || r.Observed.Before(now.Add(-2*time.Hour)) {
			odd++
			continue
		}
		if r.Observed.After(latest) {
			latest = r.Observed
		}
		current = append(current, []any{r.Code, *r.Depth, r.Observed})
		if *r.Depth >= FloodedCM {
			flooded = append(flooded, []any{r.Code, r.Observed, *r.Depth})
		}
	}
	if len(current) == 0 {
		return res, errors.New("沒有兩小時內的淹水深度")
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := pipeline.InsertRows(ctx, tx, `INSERT INTO ref.flood_sensor (station_code, name, authority, geom)
		SELECT v.code, v.name, v.authority, ST_GeomFromText(v.point, 4326) FROM (VALUES`, sensors,
		`) AS v (code, name, authority, point)
		ON CONFLICT (station_code) DO UPDATE SET name = EXCLUDED.name, authority = EXCLUDED.authority,
			geom = EXCLUDED.geom, last_seen_at = now()`); err != nil {
		return res, fmt.Errorf("upsert flood sensors: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE ref.flood_sensor s SET county_code = c.code
		FROM ref.county c
		WHERE s.geom IS NOT NULL AND s.county_code IS DISTINCT FROM c.code AND ST_Contains(c.boundary, s.geom)`); err != nil {
		return res, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE ref.flood_sensor s SET county_code = (
			SELECT c.code FROM ref.county c WHERE ST_DWithin(c.boundary, s.geom, 0.02)
			ORDER BY ST_Distance(c.boundary, s.geom) LIMIT 1)
		WHERE s.geom IS NOT NULL AND s.county_code IS NULL`); err != nil {
		return res, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.flood_current`); err != nil {
		return res, err
	}
	if res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.flood_current (station_code, depth_cm, observed_at) VALUES`, current, ""); err != nil {
		return res, fmt.Errorf("insert flood depths: %w", err)
	}
	if _, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.flood_obs (station_code, observed_at, depth_cm) VALUES`,
		flooded, `ON CONFLICT (station_code, observed_at) DO NOTHING`); err != nil {
		return res, fmt.Errorf("insert flooded readings: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.flood_obs WHERE observed_at < $1`, now.AddDate(-1, 0, 0)); err != nil {
		return res, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO data.flood_county_history (observed_at, county_code, sensors, flooded, max_depth_cm)
		SELECT $1, s.county_code, count(*), count(*) FILTER (WHERE f.depth_cm >= $2), max(f.depth_cm)
		FROM data.flood_current f JOIN ref.flood_sensor s USING (station_code)
		WHERE s.county_code IS NOT NULL
		GROUP BY s.county_code
		ON CONFLICT (observed_at, county_code) DO NOTHING`, now.Truncate(time.Minute), FloodedCM); err != nil {
		return res, err
	}
	if odd > len(seen)/2 {
		res.Warnf("%d 站的淹水深度異常或超過兩小時沒有回報", odd)
	}
	res.ObserveTime(latest)
	return res, tx.Commit()
}
