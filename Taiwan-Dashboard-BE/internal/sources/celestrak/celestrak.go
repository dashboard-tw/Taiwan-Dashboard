// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package celestrak 讀 CelesTrak 的運作中衛星軌道根數與衛星目錄。
// CelesTrak 每 2 小時更新一次，同一組資料在更新前重抓會被擋。收到錯誤時不重試。
package celestrak

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const (
	DefaultGPURL  = "https://celestrak.org/NORAD/elements/gp.php?GROUP=active&FORMAT=json"
	DefaultCatURL = "https://celestrak.org/pub/satcat.csv"

	GPDatasetID  = "satellite_gp"
	CatDatasetID = "satellite_cat"
)

const license = "CelesTrak 免費提供，經本站整理"

// once 只抓一次。收到任何錯誤都直接回報，等下一次排程
func once(env pipeline.Env) *pipeline.Fetcher {
	f := *env.Fetch
	f.Retries = 0
	f.MaxBytes = 80 << 20
	return &f
}

type GPPipeline struct {
	URL string
}

func (p *GPPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           GPDatasetID,
		Name:         "運作中衛星軌道根數",
		SourceAgency: "CelesTrak",
		SourceURL:    "https://celestrak.org/NORAD/elements/",
		License:      license,
		UpdateFreq:   6 * time.Hour,
		StaleAfter:   48 * time.Hour,
	}
}

type GP struct {
	Name         string  `json:"OBJECT_NAME"`
	ObjectID     string  `json:"OBJECT_ID"`
	Epoch        string  `json:"EPOCH"`
	MeanMotion   float64 `json:"MEAN_MOTION"`
	Eccentricity float64 `json:"ECCENTRICITY"`
	Inclination  float64 `json:"INCLINATION"`
	RAAN         float64 `json:"RA_OF_ASC_NODE"`
	ArgPerigee   float64 `json:"ARG_OF_PERICENTER"`
	MeanAnomaly  float64 `json:"MEAN_ANOMALY"`
	NoradID      int     `json:"NORAD_CAT_ID"`
	BStar        float64 `json:"BSTAR"`
	MeanMotionD  float64 `json:"MEAN_MOTION_DOT"`
	MeanMotionDD float64 `json:"MEAN_MOTION_DDOT"`

	epoch time.Time
}

// ParseGP 讀 OMM JSON。缺欄位或數值不合理的筆數太多時視為格式改變
func ParseGP(body []byte) ([]GP, error) {
	var raw []GP
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("解析軌道根數：%w", err)
	}
	out := make([]GP, 0, len(raw))
	seen := map[int]bool{}
	for _, g := range raw {
		t, err := time.Parse("2006-01-02T15:04:05.999999", g.Epoch)
		if err != nil || g.NoradID <= 0 || seen[g.NoradID] || g.MeanMotion <= 0 || g.MeanMotion > 20 ||
			g.Eccentricity < 0 || g.Eccentricity >= 1 || strings.TrimSpace(g.Name) == "" {
			continue
		}
		seen[g.NoradID] = true
		g.epoch = t.UTC()
		g.Name = strings.TrimSpace(g.Name)
		out = append(out, g)
	}
	if len(out) < 1000 || len(out) < len(raw)*9/10 {
		return nil, fmt.Errorf("可用的軌道根數只有 %d 筆，原始 %d 筆", len(out), len(raw))
	}
	return out, nil
}

func (p *GPPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	url := p.URL
	if url == "" {
		url = DefaultGPURL
	}
	body, err := once(env).Get(ctx, url, url)
	if err != nil {
		return res, err
	}
	list, err := ParseGP(body)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	data := make([][]any, 0, len(list))
	ids := make([]int64, 0, len(list))
	var latest time.Time
	for _, g := range list {
		if g.epoch.After(latest) {
			latest = g.epoch
		}
		ids = append(ids, int64(g.NoradID))
		data = append(data, []any{g.NoradID, g.Name, nullable(g.ObjectID), g.epoch, g.MeanMotion, g.Eccentricity,
			g.Inclination, g.RAAN, g.ArgPerigee, g.MeanAnomaly, g.BStar, g.MeanMotionD, g.MeanMotionDD})
	}
	res.ObserveTime(latest)
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.satellite_gp (norad_id, name, object_id, epoch, mean_motion,
		eccentricity, inclination, raan, arg_perigee, mean_anomaly, bstar, mean_motion_dot, mean_motion_ddot) VALUES`, data,
		`ON CONFLICT (norad_id) DO UPDATE SET name = EXCLUDED.name, object_id = EXCLUDED.object_id, epoch = EXCLUDED.epoch,
		mean_motion = EXCLUDED.mean_motion, eccentricity = EXCLUDED.eccentricity, inclination = EXCLUDED.inclination,
		raan = EXCLUDED.raan, arg_perigee = EXCLUDED.arg_perigee, mean_anomaly = EXCLUDED.mean_anomaly, bstar = EXCLUDED.bstar,
		mean_motion_dot = EXCLUDED.mean_motion_dot, mean_motion_ddot = EXCLUDED.mean_motion_ddot, ingested_at = now()
		WHERE (data.satellite_gp.epoch, data.satellite_gp.name) IS DISTINCT FROM (EXCLUDED.epoch, EXCLUDED.name)`)
	if err != nil {
		return res, fmt.Errorf("insert satellite_gp: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.satellite_gp WHERE NOT (norad_id = ANY($1::bigint[]))`, int64Array(ids)); err != nil {
		return res, fmt.Errorf("prune satellite_gp: %w", err)
	}
	res.RowsInserted = n
	return res, tx.Commit()
}

type CatPipeline struct {
	URL string
}

func (p *CatPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           CatDatasetID,
		Name:         "在軌物體目錄",
		SourceAgency: "CelesTrak",
		SourceURL:    "https://celestrak.org/satcat/",
		License:      license,
		UpdateFreq:   24 * time.Hour,
		StaleAfter:   7 * 24 * time.Hour,
	}
}

type Cat struct {
	NoradID    int
	Name       string
	ObjectID   string
	ObjectType string
	OpsStatus  string
	Owner      string
	LaunchDate string
	LaunchSite string
	Period     *float64
	Incl       *float64
	Apogee     *int
	Perigee    *int
}

// ParseCat 讀 satcat.csv，只留下還在地球軌道上的物體
func ParseCat(body []byte) ([]Cat, error) {
	r := csv.NewReader(bytes.NewReader(body))
	head, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("讀衛星目錄表頭：%w", err)
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimSpace(h)] = i
	}
	for _, k := range []string{"OBJECT_NAME", "OBJECT_ID", "NORAD_CAT_ID", "OBJECT_TYPE", "OPS_STATUS_CODE", "OWNER",
		"LAUNCH_DATE", "LAUNCH_SITE", "DECAY_DATE", "PERIOD", "INCLINATION", "APOGEE", "PERIGEE", "ORBIT_CENTER"} {
		if _, ok := col[k]; !ok {
			return nil, fmt.Errorf("衛星目錄少了 %s 欄", k)
		}
	}
	get := func(rec []string, k string) string { return strings.TrimSpace(rec[col[k]]) }
	var out []Cat
	for {
		rec, err := r.Read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("讀衛星目錄：%w", err)
		}
		if len(rec) != len(head) || get(rec, "DECAY_DATE") != "" || get(rec, "ORBIT_CENTER") != "EA" {
			continue
		}
		id, err := strconv.Atoi(get(rec, "NORAD_CAT_ID"))
		if err != nil || id <= 0 || get(rec, "OWNER") == "" || get(rec, "OBJECT_TYPE") == "" {
			continue
		}
		c := Cat{NoradID: id, Name: get(rec, "OBJECT_NAME"), ObjectID: get(rec, "OBJECT_ID"), ObjectType: get(rec, "OBJECT_TYPE"),
			OpsStatus: get(rec, "OPS_STATUS_CODE"), Owner: get(rec, "OWNER"), LaunchSite: get(rec, "LAUNCH_SITE"),
			Period: float(get(rec, "PERIOD")), Incl: float(get(rec, "INCLINATION")), Apogee: integer(get(rec, "APOGEE")),
			Perigee: integer(get(rec, "PERIGEE"))}
		if d := get(rec, "LAUNCH_DATE"); d != "" {
			if _, err := time.Parse(time.DateOnly, d); err == nil {
				c.LaunchDate = d
			}
		}
		out = append(out, c)
	}
	if len(out) < 5000 {
		return nil, fmt.Errorf("在軌物體只有 %d 筆", len(out))
	}
	return out, nil
}

func (p *CatPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	url := p.URL
	if url == "" {
		url = DefaultCatURL
	}
	body, err := once(env).Get(ctx, url, url)
	if err != nil {
		return res, err
	}
	list, err := ParseCat(body)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	res.ObserveTime(env.Now())
	data := make([][]any, 0, len(list))
	ids := make([]int64, 0, len(list))
	for _, c := range list {
		ids = append(ids, int64(c.NoradID))
		data = append(data, []any{c.NoradID, c.Name, nullable(c.ObjectID), c.ObjectType, nullable(c.OpsStatus), c.Owner,
			nullable(c.LaunchDate), nullable(c.LaunchSite), c.Period, c.Incl, c.Apogee, c.Perigee})
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.satellite_cat (norad_id, name, object_id, object_type, ops_status,
		owner, launch_date, launch_site, period_min, inclination, apogee_km, perigee_km) VALUES`, data,
		`ON CONFLICT (norad_id) DO UPDATE SET name = EXCLUDED.name, object_id = EXCLUDED.object_id, object_type = EXCLUDED.object_type,
		ops_status = EXCLUDED.ops_status, owner = EXCLUDED.owner, launch_date = EXCLUDED.launch_date, launch_site = EXCLUDED.launch_site,
		period_min = EXCLUDED.period_min, inclination = EXCLUDED.inclination, apogee_km = EXCLUDED.apogee_km,
		perigee_km = EXCLUDED.perigee_km, ingested_at = now()
		WHERE (data.satellite_cat.name, data.satellite_cat.ops_status, data.satellite_cat.owner, data.satellite_cat.apogee_km,
		       data.satellite_cat.perigee_km, data.satellite_cat.object_type)
		      IS DISTINCT FROM (EXCLUDED.name, EXCLUDED.ops_status, EXCLUDED.owner, EXCLUDED.apogee_km, EXCLUDED.perigee_km, EXCLUDED.object_type)`)
	if err != nil {
		return res, fmt.Errorf("insert satellite_cat: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.satellite_cat WHERE NOT (norad_id = ANY($1::bigint[]))`, int64Array(ids)); err != nil {
		return res, fmt.Errorf("prune satellite_cat: %w", err)
	}
	res.RowsInserted = n
	return res, tx.Commit()
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func float(s string) *float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func integer(s string) *int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &v
}

// int64Array 轉成 PostgreSQL 陣列文字，不依賴特定驅動的陣列型別
func int64Array(ids []int64) string {
	var b strings.Builder
	b.WriteByte('{')
	for i, id := range ids {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatInt(id, 10))
	}
	b.WriteByte('}')
	return b.String()
}
