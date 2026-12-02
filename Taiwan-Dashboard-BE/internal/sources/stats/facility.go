// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"dashboard.tw/backend/internal/pipeline"
)

func coord(lat, lng string) (any, any) {
	a, b := num(lat), num(lng)
	if a == nil || b == nil || *a < 20 || *a > 27 || *b < 116 || *b > 123 {
		return nil, nil
	}
	return *a, *b
}

func countyAny(c *pipeline.Counties, name, addr string) any {
	if code, ok := countyCode(c, name); ok {
		return code
	}
	if code, ok := c.CodeFromAddress(addr); ok {
		return code
	}
	return nil
}

// ---------- AED（衛福部，每日） ----------

const DefaultAEDURL = "https://tw-aed.mohw.gov.tw/openData?t=csv"

type AEDPipeline struct{ URL string }

func (p *AEDPipeline) Dataset() pipeline.Dataset {
	return ds("aed", "AED 設置地點", "衛生福利部", "https://data.gov.tw/dataset/12063", 7*day, 16*day)
}

func ParseAED(b []byte, c *pipeline.Counties) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	if _, ok := hdr["AEDID"]; !ok {
		return nil, fmt.Errorf("AED 欄位改變了")
	}
	seen := map[string]bool{}
	var out [][]any
	for _, rec := range rows {
		id := col(rec, hdr, "AEDID")
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		lat, lng := coord(col(rec, hdr, "地點LAT"), col(rec, hdr, "地點LNG"))
		out = append(out, []any{id, col(rec, hdr, "場所名稱"), countyAny(c, col(rec, hdr, "場所縣市"), col(rec, hdr, "場所地址")),
			col(rec, hdr, "場所區域"), col(rec, hdr, "場所地址"), col(rec, hdr, "場所分類"), col(rec, hdr, "AED放置地點"), lat, lng})
	}
	return out, nil
}

func (p *AEDPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	c, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	data, err := ParseAED(b, c)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 1000 {
		return res, fmt.Errorf("AED 只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.aed",
		`INSERT INTO data.aed (aed_id, place, county_code, town, address, category, spot, lat, lng) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 全國公廁（環境部，每月） ----------

const DefaultToiletURL = "https://data.moenv.gov.tw/api/v2/fac_p_07"

type ToiletPipeline struct {
	URL    string
	APIKey string // MOENV_API_KEY
}

func (p *ToiletPipeline) Dataset() pipeline.Dataset {
	return ds("public_toilet", "全國公廁", "環境部環境管理署", "https://data.gov.tw/dataset/30794", 30*day, 83*day)
}

func ParseToilets(b []byte) ([][]any, error) {
	var rows []map[string]string
	if err := json.Unmarshal(pipeline.StripBOM(b), &rows); err != nil {
		return nil, fmt.Errorf("decode toilets: %w", err)
	}
	var out [][]any
	for _, r := range rows {
		if r["number"] == "" {
			continue
		}
		var county any
		if len(r["county"]) == 5 {
			county = r["county"]
		}
		lat, lng := coord(r["latitude"], r["longitude"])
		out = append(out, []any{r["number"], r["name"], county, r["type"], r["type2"], r["grade"], r["diaper"] == "1", lat, lng,
			pipeline.NullIfEmpty(strings.TrimSpace(r["address"]))})
	}
	return out, nil
}

func (p *ToiletPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	if p.APIKey == "" {
		return res, fmt.Errorf("MOENV_API_KEY is not set")
	}
	known := map[string]bool{}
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
		known[c] = true
	}
	rows.Close()
	seen := map[string]bool{}
	var data [][]any
	for page := 0; page < 200; page++ {
		off := strconv.Itoa(page * 1000)
		q := url.Values{"format": {"JSON"}, "limit": {"1000"}, "offset": {off}, "api_key": {p.APIKey}}
		b, err := env.Fetch.Get(ctx, p.URL+"?"+q.Encode(), p.URL+"?format=JSON&limit=1000&offset="+off+"&api_key=***")
		if err != nil {
			return res, err
		}
		list, err := ParseToilets(b)
		if err != nil {
			return res, err
		}
		for _, r := range list {
			if seen[r[0].(string)] {
				continue
			}
			seen[r[0].(string)] = true
			if c, ok := r[2].(string); ok && !known[c] {
				r[2] = nil
			}
			data = append(data, r)
		}
		if len(list) < 1000 {
			break
		}
	}
	res.RowsFetched = len(data)
	if len(data) < 5000 {
		return res, fmt.Errorf("公廁只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.public_toilet",
		`INSERT INTO data.public_toilet (number, name, county_code, type, place_type, grade, diaper, lat, lng, address) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 公共圖書館（國立公共資訊圖書館） ----------

const DefaultLibraryURL = "https://plisnet.nlpi.edu.tw/api/API/LibraryInfoData"

type LibraryPipeline struct{ URL string }

func (p *LibraryPipeline) Dataset() pipeline.Dataset {
	return ds("library", "公共圖書館", "國立公共資訊圖書館", "https://data.gov.tw/dataset/99567", 0, 113*day)
}

func ParseLibraries(b []byte, c *pipeline.Counties) ([][]any, error) {
	var groups []struct {
		County string `json:"縣市"`
		Libs   []struct {
			Name, Area, Address string
			Longitude, Latitude float64
		} `json:"圖書館資訊"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &groups); err != nil {
		return nil, fmt.Errorf("decode libraries: %w", err)
	}
	var out [][]any
	seen := map[string]bool{}
	for _, g := range groups {
		for _, l := range g.Libs {
			if l.Name == "" || seen[l.Name] {
				continue
			}
			seen[l.Name] = true
			lat, lng := coord(strconv.FormatFloat(l.Latitude, 'f', -1, 64), strconv.FormatFloat(l.Longitude, 'f', -1, 64))
			out = append(out, []any{l.Name, countyAny(c, g.County, l.Address), l.Area, l.Address, lat, lng})
		}
	}
	return out, nil
}

func (p *LibraryPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	c, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	data, err := ParseLibraries(b, c)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 200 {
		return res, fmt.Errorf("圖書館只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.library", `INSERT INTO data.library (name, county_code, town, address, lat, lng) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 運動場館（運動部） ----------

const DefaultSportsURL = "https://ws.sports.gov.tw/FS01/FilePath/1/relfile/164/10269/5a511d68-e6b8-42ee-a449-acc395135268.csv"

type SportsPipeline struct{ URL string }

func (p *SportsPipeline) Dataset() pipeline.Dataset {
	return ds("sports_venue", "全國運動場館", "運動部", "https://data.gov.tw/dataset/22849", 0, 523*day)
}

func ParseSports(b []byte, known map[string]bool) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	if _, ok := hdr["場館名稱"]; !ok {
		return nil, fmt.Errorf("運動場館欄位改變了")
	}
	var out [][]any
	for _, rec := range rows {
		name := col(rec, hdr, "場館名稱")
		if name == "" {
			continue
		}
		var county any
		if c := col(rec, hdr, "縣市"); known[c] {
			county = c
		}
		lat, lng := coord(col(rec, hdr, "緯度"), col(rec, hdr, "經度"))
		out = append(out, []any{name, county, col(rec, hdr, "行政區"), col(rec, hdr, "場館分類"), col(rec, hdr, "開放情形"), lat, lng})
	}
	return out, nil
}

func (p *SportsPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	known := map[string]bool{}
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
		known[c] = true
	}
	rows.Close()
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	data, err := ParseSports(b, known)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 1000 {
		return res, fmt.Errorf("運動場館只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.sports_venue",
		`INSERT INTO data.sports_venue (name, county_code, town, category, open_status, lat, lng) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 社會福利機構（衛福部） ----------

const DefaultWelfareFacURL = "https://www.opendata.mohw.gov.tw/dataset/opendata/cc/165355/%E7%A4%BE%E6%9C%83%E7%A6%8F%E5%88%A9%E6%A9%9F%E6%A7%8B%E4%BB%A3%E7%A2%BC.csv"

type WelfareFacPipeline struct{ URL string }

func (p *WelfareFacPipeline) Dataset() pipeline.Dataset {
	return ds("welfare_facility", "社會福利機構", "衛生福利部", "https://data.gov.tw/dataset/165355", 0, 113*day)
}

func ParseWelfareFac(b []byte, c *pipeline.Counties) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	if _, ok := hdr["社福機構代碼"]; !ok {
		return nil, fmt.Errorf("社福機構欄位改變了")
	}
	seen := map[string]bool{}
	var out [][]any
	for _, rec := range rows {
		id := col(rec, hdr, "社福機構代碼")
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		addr := col(rec, hdr, "地址")
		var county any
		if code, ok := c.CodeFromAddress(strings.ReplaceAll(addr, " ", "")); ok {
			county = code
		}
		lat, lng := coord(col(rec, hdr, "緯度"), col(rec, hdr, "經度"))
		out = append(out, []any{id, col(rec, hdr, "機構名稱"), county, col(rec, hdr, "主類別"), col(rec, hdr, "次類別"), addr, lat, lng})
	}
	return out, nil
}

func (p *WelfareFacPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	c, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	data, err := ParseWelfareFac(b, c)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 1000 {
		return res, fmt.Errorf("社福機構只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.welfare_facility",
		`INSERT INTO data.welfare_facility (code, name, county_code, category, subcategory, address, lat, lng) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}
