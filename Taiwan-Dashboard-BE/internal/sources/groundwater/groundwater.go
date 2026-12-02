// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package groundwater

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const (
	DefaultWellURL  = "https://opendata.wra.gov.tw/api/v2/3e86faea-e94a-4a91-a870-852d73e83c3d?sort=_importdate%20asc&format=JSON"
	DefaultLevelURL = "https://opendata.wra.gov.tw/api/v2/58a7aa39-287a-4b96-985d-47ffbc7abbd4?sort=_importdate%20asc&format=JSON"
)

const minLevelM, maxLevelM = -500.0, 4000.0

const keepDays = 731

type Well struct {
	ID       string
	Name     string
	County   string
	Address  string
	Zone     string
	Layer    string
	DepthM   *float64
	IsActive bool
}

type Reading struct {
	WellID     string
	Name       string
	ObservedAt time.Time
	LevelM     float64
}

type Daily struct {
	WellID string
	Name   string
	Date   time.Time
	LevelM float64
	Count  int
	Latest time.Time
}

func trimPostcode(s string) string {
	return strings.TrimLeft(strings.TrimSpace(s), "0123456789 ")
}

func ParseWells(body []byte) ([]Well, []string, error) {
	recs, err := pipeline.DecodeWRAList(body)
	if err != nil {
		return nil, nil, err
	}
	var out []Well
	var warnings []string
	seen := map[string]bool{}
	for i, r := range recs {
		id := strings.ToUpper(strings.TrimSpace(r["wellidentifier"]))
		if id == "" || len(id) > 20 {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆的井號「%s」無法使用", i+1, id))
			continue
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		w := Well{
			ID:      id,
			Name:    strings.TrimSpace(r["wellname"]),
			County:  strings.TrimSpace(r["countyname"]),
			Address: trimPostcode(r["locationaddress"]),
			Zone:    strings.TrimSpace(r["groundwaterzone"]),
			Layer:   strings.TrimSpace(r["groundwaterlayercode"]),
		}
		if w.Name == "" {
			w.Name = "觀測井 " + id
		}
		if w.Layer == "-" {
			w.Layer = ""
		}
		d, err := pipeline.ParseNumber(r["welldepth"])
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("觀測井 %s 的井深：%v", id, err))
		} else if d != nil && *d > 0 {
			w.DepthM = d
		}
		disuse := strings.TrimSpace(r["disusedate"])
		w.IsActive = disuse == "" || disuse == "99999999"
		out = append(out, w)
	}
	return out, warnings, nil
}

func ParseLevels(body []byte) ([]Reading, []string, error) {
	recs, err := pipeline.DecodeWRAList(body)
	if err != nil {
		return nil, nil, err
	}
	var out []Reading
	var warnings []string
	missing := 0
	for i, r := range recs {
		id := strings.ToUpper(strings.TrimSpace(r["wellidentifier"]))
		if id == "" || len(id) > 20 {
			continue
		}
		at, err := pipeline.ParseTaipeiTime(strings.ToUpper(r["recordtime"]), "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04:05")
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆（觀測井 %s）時間：%v", i+1, id, err))
			continue
		}
		v, err := pipeline.ParseNumber(r["waterlevel"])
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆（觀測井 %s）水位：%v", i+1, id, err))
			continue
		}
		if v == nil || *v < minLevelM || *v > maxLevelM {
			missing++
			continue
		}
		out = append(out, Reading{WellID: id, Name: strings.TrimSpace(r["name"]), ObservedAt: at, LevelM: *v})
	}
	if missing > 0 {
		warnings = append(warnings, fmt.Sprintf("%d 筆水位缺測或超出合理範圍，略過", missing))
	}
	return out, warnings, nil
}

func DailyMedians(readings []Reading) []Daily {
	type key struct {
		id   string
		date time.Time
	}
	groups := map[key][]Reading{}
	for _, r := range readings {
		k := key{r.WellID, pipeline.TaipeiDate(r.ObservedAt)}
		groups[k] = append(groups[k], r)
	}
	out := make([]Daily, 0, len(groups))
	for k, rs := range groups {
		vals := make([]float64, len(rs))
		d := Daily{WellID: k.id, Date: k.date, Count: len(rs)}
		for i, r := range rs {
			vals[i] = r.LevelM
			if r.Name != "" {
				d.Name = r.Name
			}
			if r.ObservedAt.After(d.Latest) {
				d.Latest = r.ObservedAt
			}
		}
		d.LevelM = median(vals)
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].WellID != out[j].WellID {
			return out[i].WellID < out[j].WellID
		}
		return out[i].Date.Before(out[j].Date)
	})
	return out
}

func median(v []float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

type WellPipeline struct {
	URL string
}

func (p *WellPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "groundwater_well",
		Name:         "地下水觀測井井況",
		SourceAgency: "經濟部水利署",
		SourceURL:    "https://data.gov.tw/dataset/32718",
		UpdateFreq:   365 * 24 * time.Hour,
		StaleAfter:   400 * 24 * time.Hour,
	}
}

func (p *WellPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	wells, warnings, err := ParseWells(body)
	if err != nil {
		return res, err
	}
	res.Warnings = warnings
	res.RowsFetched = len(wells)
	if len(wells) == 0 {
		return res, errors.New("地下水觀測井井況沒有任何資料")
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

	var noCounty []string
	for _, w := range wells {
		county, ok := counties.CodeFromAddress(w.Address)
		if !ok {
			county, ok = counties.Code(w.County)
		}
		if !ok {
			county = ""
			noCounty = append(noCounty, w.ID)
		}
		r, err := tx.ExecContext(ctx, `
			INSERT INTO data.groundwater_well (well_id, name, county_code, zone, layer, depth_m, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (well_id) DO UPDATE SET
				name = EXCLUDED.name, county_code = EXCLUDED.county_code, zone = EXCLUDED.zone,
				layer = EXCLUDED.layer, depth_m = EXCLUDED.depth_m, is_active = EXCLUDED.is_active,
				updated_at = now()
			WHERE (data.groundwater_well.name, data.groundwater_well.county_code, data.groundwater_well.zone,
			       data.groundwater_well.layer, data.groundwater_well.depth_m, data.groundwater_well.is_active)
			      IS DISTINCT FROM
			      (EXCLUDED.name, EXCLUDED.county_code, EXCLUDED.zone, EXCLUDED.layer, EXCLUDED.depth_m, EXCLUDED.is_active)`,
			w.ID, w.Name, pipeline.NullIfEmpty(county), pipeline.NullIfEmpty(w.Zone),
			pipeline.NullIfEmpty(w.Layer), w.DepthM, w.IsActive)
		if err != nil {
			return res, fmt.Errorf("upsert well %s: %w", w.ID, err)
		}
		n, _ := r.RowsAffected()
		res.RowsInserted += int(n)
	}
	if len(noCounty) > 0 {
		sort.Strings(noCounty)
		res.Warnf("%d 口觀測井對不到縣市：%s", len(noCounty), strings.Join(noCounty, "、"))
	}
	res.ObserveTime(env.Now())
	return res, tx.Commit()
}

type LevelPipeline struct {
	URL string
}

func (p *LevelPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "groundwater_level",
		Name:         "地下水位（每日）",
		SourceAgency: "經濟部水利署",
		SourceURL:    "https://data.gov.tw/dataset/161082",
		UpdateFreq:   24 * time.Hour,
		StaleAfter:   3 * 24 * time.Hour,
	}
}

func (p *LevelPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	readings, warnings, err := ParseLevels(body)
	if err != nil {
		return res, err
	}
	res.Warnings = warnings
	res.RowsFetched = len(readings)
	if len(readings) == 0 {
		return res, errors.New("即時地下水位沒有任何資料")
	}

	now := env.Now()
	var fresh []Reading
	var old, future int
	for _, r := range readings {
		switch {
		case r.ObservedAt.After(now.Add(time.Hour)):
			future++
		case r.ObservedAt.Before(now.Add(-48 * time.Hour)):
			old++
		default:
			fresh = append(fresh, r)
		}
	}
	if future > 0 {
		res.Warnf("%d 筆水位的時間在未來，略過", future)
	}
	if old > 0 {
		res.Warnf("%d 筆水位超過兩天沒有更新，略過", old)
	}
	daily := DailyMedians(fresh)
	if len(daily) == 0 {
		return res, errors.New("即時地下水位沒有最近兩天的資料")
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()

	known := map[string]bool{}
	rows, err := tx.QueryContext(ctx, `SELECT well_id FROM data.groundwater_well`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return res, err
		}
		known[id] = true
	}
	rows.Close()

	var unknown []string
	for _, d := range daily {
		if !known[d.WellID] {
			name := d.Name
			if name == "" {
				name = "觀測井 " + d.WellID
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO data.groundwater_well (well_id, name) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
				d.WellID, name); err != nil {
				return res, fmt.Errorf("insert placeholder well %s: %w", d.WellID, err)
			}
			known[d.WellID] = true
			unknown = append(unknown, d.WellID)
		}
		r, err := tx.ExecContext(ctx, `
			INSERT INTO data.groundwater_level_daily (well_id, date, level_m, readings)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (well_id, date) DO UPDATE SET
				level_m = EXCLUDED.level_m, readings = EXCLUDED.readings, ingested_at = now()
			WHERE (data.groundwater_level_daily.level_m, data.groundwater_level_daily.readings)
			      IS DISTINCT FROM (EXCLUDED.level_m, EXCLUDED.readings)`,
			d.WellID, pipeline.DateColumn(d.Date), d.LevelM, d.Count)
		if err != nil {
			return res, fmt.Errorf("upsert level %s: %w", d.WellID, err)
		}
		n, _ := r.RowsAffected()
		res.RowsInserted += int(n)
		res.ObserveTime(d.Latest)
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		res.Warnf("%d 口觀測井不在井況資料中：%s", len(unknown), strings.Join(unknown, "、"))
	}

	cutoff := pipeline.DateColumn(pipeline.TaipeiDate(now).AddDate(0, 0, -keepDays))
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.groundwater_level_daily WHERE date < $1`, cutoff); err != nil {
		return res, fmt.Errorf("delete old levels: %w", err)
	}
	return res, tx.Commit()
}
