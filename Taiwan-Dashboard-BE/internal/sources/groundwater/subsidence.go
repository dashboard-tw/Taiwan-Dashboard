// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package groundwater

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultGNSSURL = "https://opendata.wra.gov.tw/api/v2/d98a5c3b-7e65-4aa2-996c-97215c6074bf?sort=_importdate%20asc&format=JSON"

const (
	minYearObs    = 10
	maxRateCM     = 20.0
	firstMonthMax = 3
	lastMonthMin  = 10
)

type GNSSObs struct {
	StationID  string
	Name       string
	CountyCode string
	Date       time.Time
	HeightM    float64
}

type StationYear struct {
	StationID  string
	Name       string
	CountyCode string
	Year       int
	HeightM    float64
	Obs        int
	FirstMonth int
	LastMonth  int
	RateCM     *float64
}

func ParseGNSS(body []byte) ([]GNSSObs, []string, error) {
	recs, err := pipeline.DecodeWRAList(body)
	if err != nil {
		return nil, nil, err
	}
	var out []GNSSObs
	var warnings []string
	for i, r := range recs {
		id := strings.ToUpper(strings.TrimSpace(r["observatoryidentifier"]))
		if id == "" || len(id) > 20 {
			continue
		}
		at, err := pipeline.ParseTaipeiTime(strings.ToUpper(r["observationttime"]), "2006-01-02T15:04:05", "20060102T150405", "2006-01-02")
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆（測站 %s）時間：%v", i+1, id, err))
			continue
		}
		h, err := pipeline.ParseNumber(r["height"])
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("第 %d 筆（測站 %s）高程：%v", i+1, id, err))
			continue
		}
		if h == nil || *h < -100 || *h > 4000 {
			continue
		}
		out = append(out, GNSSObs{
			StationID:  id,
			Name:       strings.TrimSpace(r["observatoryname"]),
			CountyCode: strings.TrimSpace(r["countycode"]),
			Date:       pipeline.TaipeiDate(at),
			HeightM:    *h,
		})
	}
	return out, warnings, nil
}

func YearlyHeights(obs []GNSSObs) ([]StationYear, []string) {
	type key struct {
		id   string
		year int
	}
	type acc struct {
		heights []float64
		days    map[time.Time]bool
		name    string
		county  string
		first   int
		last    int
	}
	groups := map[key]*acc{}
	for _, o := range obs {
		k := key{o.StationID, o.Date.Year()}
		a := groups[k]
		if a == nil {
			a = &acc{days: map[time.Time]bool{}, first: 13}
			groups[k] = a
		}
		if a.days[o.Date] {
			continue
		}
		a.days[o.Date] = true
		a.heights = append(a.heights, o.HeightM)
		if o.Name != "" {
			a.name = o.Name
		}
		if o.CountyCode != "" {
			a.county = o.CountyCode
		}
		m := int(o.Date.Month())
		a.first = min(a.first, m)
		a.last = max(a.last, m)
	}

	out := make([]StationYear, 0, len(groups))
	for k, a := range groups {
		out = append(out, StationYear{
			StationID: k.id, Name: a.name, CountyCode: a.county, Year: k.year,
			HeightM: median(a.heights), Obs: len(a.heights), FirstMonth: a.first, LastMonth: a.last,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StationID != out[j].StationID {
			return out[i].StationID < out[j].StationID
		}
		return out[i].Year < out[j].Year
	})

	full := func(s StationYear) bool {
		return s.Obs >= minYearObs && s.FirstMonth <= firstMonthMax && s.LastMonth >= lastMonthMin
	}
	var warnings []string
	for i := 1; i < len(out); i++ {
		prev, cur := out[i-1], &out[i]
		if prev.StationID != cur.StationID || prev.Year != cur.Year-1 || !full(prev) || !full(*cur) {
			continue
		}
		rate := math.Round((cur.HeightM-prev.HeightM)*1000) / 10
		if math.Abs(rate) > maxRateCM {
			warnings = append(warnings, fmt.Sprintf("測站 %s（%s）%d 年高程變化 %.1f 公分，不合理，不計算", cur.Name, cur.StationID, cur.Year, rate))
			continue
		}
		cur.RateCM = &rate
	}
	return out, warnings
}

type SubsidencePipeline struct {
	URL string
}

func (p *SubsidencePipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "land_subsidence",
		Name:         "地層下陷 GNSS 監測",
		SourceAgency: "經濟部水利署",
		SourceURL:    "https://data.gov.tw/dataset/36694",
		UpdateFreq:   365 * 24 * time.Hour,
		StaleAfter:   500 * 24 * time.Hour,
	}
}

func (p *SubsidencePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	obs, warnings, err := ParseGNSS(body)
	if err != nil {
		return res, err
	}
	res.Warnings = warnings
	res.RowsFetched = len(obs)
	if len(obs) == 0 {
		return res, errors.New("地層下陷 GNSS 監測沒有任何資料")
	}
	for _, o := range obs {
		res.ObserveTime(o.Date)
	}
	years, w := YearlyHeights(obs)
	res.Warnings = append(res.Warnings, w...)

	codes := map[string]bool{}
	rows, err := env.DB.QueryContext(ctx, `SELECT code FROM ref.county`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			rows.Close()
			return res, err
		}
		codes[c] = true
	}
	rows.Close()

	tx, err := pipeline.Begin(ctx, env.DB)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM data.land_subsidence_gnss`); err != nil {
		return res, err
	}
	badCounty := map[string]bool{}
	for _, y := range years {
		county := y.CountyCode
		if !codes[county] {
			badCounty[y.StationID] = true
			county = ""
		}
		name := y.Name
		if name == "" {
			name = y.StationID
		}
		if err := tx.Exec(fmt.Sprintf("insert %s %d", y.StationID, y.Year), nil, `
			INSERT INTO data.land_subsidence_gnss
				(station_id, station_name, county_code, year, height_m, obs_days, rate_cm)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			y.StationID, name, pipeline.NullIfEmpty(county), y.Year, y.HeightM, y.Obs, y.RateCM); err != nil {
			return res, err
		}
		res.RowsInserted++
	}
	if len(badCounty) > 0 {
		ids := make([]string, 0, len(badCounty))
		for id := range badCounty {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		res.Warnf("%d 個測站的縣市代碼無法使用：%s", len(ids), strings.Join(ids, "、"))
	}
	err = tx.Commit()
	return res, err
}
