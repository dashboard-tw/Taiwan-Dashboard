// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package geocloud 從經濟部地質調查及礦業管理中心的地質雲下載地質災害與觀測站圖資。
package geocloud

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultBase = "https://www.geologycloud.tw/api/v1/zh-tw/"

const (
	agency = "經濟部地質調查及礦業管理中心"
	year   = 365 * 24 * time.Hour
)

type source struct {
	Path   string
	Insert string
}

type Pipeline struct {
	Base    string
	Info    pipeline.Dataset
	Table   string
	Sources []source
}

const prefix = `regexp_replace(coalesce(f->'properties'->>'%s', ''), '^[A-Z][0-9]?', '')`

func poly(tol string) string {
	return `ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_SimplifyPreserveTopology(ST_MakeValid(ST_Force2D(ST_SetSRID(ST_GeomFromGeoJSON(f->>'geometry'), 4326))), ` + tol + `)), 3))`
}

func point() string {
	return `ST_Force2D(ST_SetSRID(ST_GeomFromGeoJSON(f->>'geometry'), 4326))`
}

const features = `FROM jsonb_array_elements($1::jsonb->'features') f WHERE f->'geometry' IS NOT NULL AND f->>'geometry' <> 'null'`

func All(base string) []*Pipeline {
	if base == "" {
		base = DefaultBase
	}
	dataset := func(id, name string) pipeline.Dataset {
		return pipeline.Dataset{ID: id, Name: name, SourceAgency: agency, SourceURL: "https://www.geologycloud.tw/",
			UpdateFreq: 5 * year, StaleAfter: 20 * year}
	}
	return []*Pipeline{
		{Base: base, Table: "ref.dip_slope", Info: dataset("dip_slope", "全臺順向坡分布"),
			Sources: []source{{"DipSlope", `
				INSERT INTO ref.dip_slope (direction, geom)
				SELECT CASE WHEN d ~ '^[A-H]' THEN substr(d, 2)
				            WHEN d ~ '^[0-9]+$' THEN (ARRAY['北', '東北', '東', '東南', '南', '西南', '西', '西北'])[round(d::numeric / 45)::int % 8 + 1]
				       END, g
				FROM (SELECT f->'properties'->>'SLOPE_DIR' AS d, ` + poly("0.0002") + ` AS g ` + features + `) s
				WHERE NOT ST_IsEmpty(g)`}}},
		{Base: base, Table: "ref.rock_fall", Info: dataset("rock_fall", "全臺落石分布"),
			Sources: []source{{"RockFall", `
				INSERT INTO ref.rock_fall (activity, geom)
				SELECT nullif(a, ''), g
				FROM (SELECT ` + fmt.Sprintf(prefix, "ACTIVITY") + ` AS a, ` + poly("0.0002") + ` AS g ` + features + `) s
				WHERE NOT ST_IsEmpty(g)`}}},
		{Base: base, Table: "ref.debris_terrain", Info: dataset("debris_terrain", "全臺土石流流動區、扇狀地與堆積區"),
			Sources: []source{
				{"DebrisFlowTrack", terrain("流動區", "0.0002", true)},
				{"DebrisFlowFan", terrain("扇狀地", "0.0001", false)},
				{"DebrisFlowDeposition", terrain("堆積區", "0.0001", true)},
			}},
		{Base: base, Table: "ref.hot_spring", Info: dataset("hot_spring", "臺灣溫泉露頭"),
			Sources: []source{{"HotSpring", `
				INSERT INTO ref.hot_spring (name, ph, temperature, type, geom)
				SELECT f->'properties'->>'SpaName', nullif((f->'properties'->>'SpaPH')::numeric, 0),
				       nullif((f->'properties'->>'Temperature')::numeric, 0), nullif(f->'properties'->>'Type', ''), ` + point() + `
				` + features + ` AND coalesce(f->'properties'->>'SpaName', '') <> ''`}}},
		{Base: base, Table: "ref.cgps_station", Info: dataset("cgps_station", "GPS 連續觀測站"),
			Sources: []source{{"CGPS", `
				INSERT INTO ref.cgps_station (code, name, kind, geom)
				SELECT f->'properties'->>'CGPS_ID', f->'properties'->>'NAME', f->'properties'->>'CGPS_TYPE', ` + point() + `
				` + features + ` AND coalesce(f->'properties'->>'CGPS_ID', '') <> ''
				ON CONFLICT (code) DO NOTHING`}}},
	}
}

func terrain(kind, tol string, target bool) string {
	t := "NULL"
	if target {
		t = fmt.Sprintf(prefix, "PROT_TARG")
	}
	return `
		INSERT INTO ref.debris_terrain (kind, target, geom)
		SELECT '` + kind + `', nullif(t, ''), g
		FROM (SELECT ` + t + ` AS t, ` + poly(tol) + ` AS g ` + features + `) s
		WHERE NOT ST_IsEmpty(g)`
}

func (p *Pipeline) Dataset() pipeline.Dataset { return p.Info }

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	fetch := *env.Fetch
	fetch.MaxBytes = 150 << 20
	bodies := make([][]byte, len(p.Sources))
	for i, s := range p.Sources {
		url := p.Base + s.Path + "?t=.json&all=true"
		body, err := fetch.Get(ctx, url, url)
		if err != nil {
			return res, err
		}
		var fc struct {
			Features []json.RawMessage `json:"features"`
		}
		if err := json.Unmarshal(body, &fc); err != nil {
			return res, fmt.Errorf("%s 不是 GeoJSON：%w", s.Path, err)
		}
		if len(fc.Features) == 0 {
			return res, fmt.Errorf("%s 沒有任何資料", s.Path)
		}
		res.RowsFetched += len(fc.Features)
		bodies[i] = body
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM `+p.Table); err != nil {
		return res, err
	}
	for i, s := range p.Sources {
		r, err := tx.ExecContext(ctx, s.Insert, string(bodies[i]))
		if err != nil {
			return res, fmt.Errorf("匯入 %s：%w", s.Path, err)
		}
		n, _ := r.RowsAffected()
		res.RowsInserted += int(n)
	}
	if err := assignCounty(ctx, tx, p.Table); err != nil {
		return res, err
	}
	if res.RowsInserted < res.RowsFetched*9/10 {
		res.Warnf("只匯入 %d / %d 筆", res.RowsInserted, res.RowsFetched)
	}
	res.ObserveTime(env.Now())
	return res, tx.Commit()
}

func assignCounty(ctx context.Context, tx *sql.Tx, table string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE `+table+` t SET county_code = c.code
		FROM ref.county c
		WHERE c.boundary IS NOT NULL AND ST_Intersects(c.boundary, ST_PointOnSurface(t.geom))`)
	return err
}
