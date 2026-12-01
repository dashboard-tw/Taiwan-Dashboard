// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/sources/cwa"
)

const (
	DefaultMarineURL = cwa.Datastore + "O-B0075-001"
	// 開放資料沒有測站座標，用氣象署網站海象頁的測站清單
	DefaultMarineStationsURL = "https://www.cwa.gov.tw/Data/js/marine/MMC_stations.js"
)

type MarineStation struct {
	ID, Name, Area, County string
	Lat, Lon               *float64
}

var (
	stationLineRe = regexp.MustCompile(`'([A-Za-z0-9]+)':\{'stationName':\{'C':'([^']*)'`)
	areaRe        = regexp.MustCompile(`'areaName':\{'C':'([^']*)'`)
	lonRe         = regexp.MustCompile(`'stationLongitude':'([0-9.]+)'`)
	latRe         = regexp.MustCompile(`'stationLatitude':'([0-9.]+)'`)
	countyNameRe  = regexp.MustCompile(`'countyName':\{'C':'([^']*)'`)
)

// ParseMarineStations reads MMC_stations.js, one station per line.
func ParseMarineStations(body []byte) []MarineStation {
	var out []MarineStation
	for _, line := range strings.Split(string(body), "\n") {
		m := stationLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		s := MarineStation{ID: m[1], Name: strings.TrimSpace(m[2])}
		if a := areaRe.FindStringSubmatch(line); a != nil {
			s.Area = a[1]
		}
		if c := countyNameRe.FindStringSubmatch(line); c != nil {
			s.County = c[1]
		}
		lon, lat := lonRe.FindStringSubmatch(line), latRe.FindStringSubmatch(line)
		if lon != nil && lat != nil {
			x, err1 := strconv.ParseFloat(lon[1], 64)
			y, err2 := strconv.ParseFloat(lat[1], 64)
			if err1 == nil && err2 == nil && y > 20 && y < 27 && x > 116 && x < 124 {
				s.Lon, s.Lat = &x, &y
			}
		}
		out = append(out, s)
	}
	return out
}

type MarineObs struct {
	StationID  string
	At         time.Time
	TideHeight *float64
	TideLevel  string
	WaveHeight *float64
	WaveDir    string
	WavePeriod *float64
	SeaTemp    *float64
	AirTemp    *float64
	Pressure   *float64
	Wind       *float64
	WindDir    string
}

func marineNum(s string) *float64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "None" || s == "-" {
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func marineText(s string) string {
	s = strings.TrimSpace(s)
	if s == "None" {
		return ""
	}
	return s
}

func ParseMarine(body []byte) ([]MarineObs, error) {
	var file struct {
		Success string `json:"Success"`
		Records struct {
			SeaSurfaceObs struct {
				Location []struct {
					Station struct {
						ID string `json:"StationID"`
					} `json:"Station"`
					Times struct {
						List []struct {
							DateTime string `json:"DateTime"`
							E        struct {
								TideHeight    string `json:"TideHeight"`
								TideLevel     string `json:"TideLevel"`
								WaveHeight    string `json:"WaveHeight"`
								WaveDirection string `json:"WaveDirectionDescription"`
								WavePeriod    string `json:"WavePeriod"`
								SeaTemp       string `json:"SeaTemperature"`
								Temp          string `json:"Temperature"`
								Pressure      string `json:"StationPressure"`
								Anemometer    struct {
									Speed string `json:"WindSpeed"`
									Dir   string `json:"WindDirectionDescription"`
								} `json:"PrimaryAnemometer"`
							} `json:"WeatherElements"`
						} `json:"StationObsTime"`
					} `json:"StationObsTimes"`
				} `json:"Location"`
			} `json:"SeaSurfaceObs"`
		} `json:"Records"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(body), &file); err != nil {
		return nil, fmt.Errorf("decode marine obs: %w", err)
	}
	if file.Success != "true" {
		return nil, errors.New("氣象署回應 Success 不是 true（授權碼可能錯誤）")
	}
	var out []MarineObs
	for _, loc := range file.Records.SeaSurfaceObs.Location {
		id := strings.TrimSpace(loc.Station.ID)
		for _, t := range loc.Times.List {
			at, err := time.Parse(time.RFC3339, strings.TrimSpace(t.DateTime))
			if id == "" || err != nil {
				continue
			}
			e := t.E
			o := MarineObs{StationID: id, At: at, TideHeight: marineNum(e.TideHeight), TideLevel: marineText(e.TideLevel),
				WaveHeight: marineNum(e.WaveHeight), WaveDir: marineText(e.WaveDirection), WavePeriod: marineNum(e.WavePeriod),
				SeaTemp: marineNum(e.SeaTemp), AirTemp: marineNum(e.Temp), Pressure: marineNum(e.Pressure),
				Wind: marineNum(e.Anemometer.Speed), WindDir: marineText(e.Anemometer.Dir)}
			out = append(out, o)
		}
	}
	return out, nil
}

type MarinePipeline struct {
	URL         string
	StationsURL string
	APIKey      string
}

func (p *MarinePipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "marine_obs",
		Name:         "浮標站與潮位站海況監測",
		SourceAgency: "交通部中央氣象署",
		SourceURL:    "https://data.gov.tw/dataset/122138",
		UpdateFreq:   2 * time.Hour,
		StaleAfter:   7 * time.Hour,
	}
}

func (p *MarinePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := cwa.Get(ctx, env, p.URL, p.APIKey)
	if err != nil {
		return res, err
	}
	obs, err := ParseMarine(body)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(obs)
	if len(obs) == 0 {
		return res, errors.New("海況監測資料是空的")
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()

	// 測站清單抓不到時沿用舊的，不讓觀測資料跟著失敗
	if sb, err := env.Fetch.Get(ctx, p.StationsURL, p.StationsURL); err != nil {
		res.Warnf("海象測站清單抓取失敗：%v", err)
	} else {
		var rows [][]any
		for _, s := range ParseMarineStations(sb) {
			var code, lon, lat any
			if c, ok := counties.Code(s.County); ok {
				code = c
			}
			if s.Lon != nil {
				lon, lat = fmt.Sprint(*s.Lon), fmt.Sprint(*s.Lat)
			}
			rows = append(rows, []any{s.ID, s.Name, pipeline.NullIfEmpty(s.Area), code, lon, lat})
		}
		if _, err := pipeline.InsertRows(ctx, tx, `
			INSERT INTO ref.marine_station (station_id, name, area, county_code, geom)
			SELECT v.id, v.name, v.area, v.county,
			       CASE WHEN v.lon IS NULL THEN NULL ELSE ST_SetSRID(ST_MakePoint(v.lon::float8, v.lat::float8), 4326) END
			  FROM (VALUES`, rows, `) AS v(id, name, area, county, lon, lat)
			ON CONFLICT (station_id) DO UPDATE SET name = EXCLUDED.name, area = EXCLUDED.area,
				county_code = EXCLUDED.county_code, geom = EXCLUDED.geom, updated_at = now()`); err != nil {
			return res, fmt.Errorf("upsert marine stations: %w", err)
		}
	}

	var rows [][]any
	var latest time.Time
	for _, o := range obs {
		rows = append(rows, []any{o.StationID, o.At, o.TideHeight, pipeline.NullIfEmpty(o.TideLevel), o.WaveHeight,
			pipeline.NullIfEmpty(o.WaveDir), o.WavePeriod, o.SeaTemp, o.AirTemp, o.Pressure, o.Wind, pipeline.NullIfEmpty(o.WindDir)})
		if o.At.After(latest) {
			latest = o.At
		}
	}
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.marine_obs (station_id, observed_at, tide_height_m, tide_level,
		wave_height_m, wave_dir, wave_period_s, sea_temp_c, air_temp_c, pressure_hpa, wind_ms, wind_dir) VALUES`, rows,
		`ON CONFLICT (station_id, observed_at) DO NOTHING`)
	if err != nil {
		return res, fmt.Errorf("insert marine obs: %w", err)
	}
	res.RowsInserted = n
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.marine_obs WHERE observed_at < $1`, env.Now().Add(-48*time.Hour)); err != nil {
		return res, err
	}
	res.ObserveTime(latest)
	return res, tx.Commit()
}
