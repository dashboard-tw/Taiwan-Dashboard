// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
)

type PlaceCategory struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Group   string `json:"group"`
	Source  string `json:"source"`
	Dataset string `json:"dataset"`

	base   string   // id, name, lon, lat
	detail string   // name, address, lon, lat, extras... WHERE id = $1
	labels []string // extras
}

const osmSource = "OpenStreetMap 貢獻者"

func osmCategory(id, name string) PlaceCategory {
	return PlaceCategory{ID: id, Name: name, Group: "生活", Source: osmSource, Dataset: "osm_place",
		base: `SELECT osm_id, name, lng, lat, coalesce(brand, '') FROM data.osm_place WHERE category = '` + id + `'`,
		detail: `SELECT name, NULL, lng, lat, brand, opening_hours FROM data.osm_place
			WHERE category = '` + id + `' AND osm_id = $1`,
		labels: []string{"品牌", "營業時間"}}
}

func refCategory(id, name, group, source, dataset, table, idCol, extraCols string, labels []string) PlaceCategory {
	address := "address"
	if table == "ref.ev_station" {
		address = "NULL"
	}
	cols := ""
	if extraCols != "" {
		cols = ", " + extraCols
	}
	return PlaceCategory{ID: id, Name: name, Group: group, Source: source, Dataset: dataset,
		base: `SELECT ` + idCol + `, name, ST_X(geom), ST_Y(geom) FROM ` + table +
			` WHERE geom IS NOT NULL AND last_seen_at > now() - interval '120 days'`,
		detail: `SELECT name, ` + address + `, ST_X(geom), ST_Y(geom)` + cols + ` FROM ` + table +
			` WHERE ` + idCol + ` = $1 AND geom IS NOT NULL`,
		labels: labels}
}

const hashID = `left(md5(name || lat::text || lng::text), 16)`

// PlaceCategories 依顯示順序排列。
var PlaceCategories = []PlaceCategory{
	{ID: "toilet", Name: "公廁", Group: "生活", Source: "環境部", Dataset: "public_toilet",
		base: `SELECT min(number),
			coalesce(nullif(min(regexp_replace(name, '` + toiletSuffixRe + `', '')), ''), min(name)),
			avg(lng)::float8, avg(lat)::float8
			FROM data.public_toilet WHERE lat IS NOT NULL AND lng IS NOT NULL
			GROUP BY round(lat, 4), round(lng, 4)`},
	osmCategory("convenience", "便利商店"),
	osmCategory("supermarket", "超市"),
	osmCategory("cafe", "咖啡廳"),
	osmCategory("park", "公園"),
	{ID: "library", Name: "圖書館", Group: "生活", Source: "國立公共資訊圖書館", Dataset: "library",
		base:   `SELECT ` + hashID + `, name, lng, lat FROM data.library WHERE lat IS NOT NULL AND lng IS NOT NULL`,
		detail: `SELECT name, address, lng, lat FROM data.library WHERE ` + hashID + ` = $1 AND lat IS NOT NULL`},
	{ID: "sports", Name: "運動場館", Group: "生活", Source: "運動部", Dataset: "sports_venue",
		base: `SELECT ` + hashID + `, name, lng, lat FROM data.sports_venue
			WHERE lat IS NOT NULL AND lng IS NOT NULL AND open_status IS DISTINCT FROM '不對外開放使用'`,
		detail: `SELECT name, NULL, lng, lat, category, open_status FROM data.sports_venue
			WHERE ` + hashID + ` = $1 AND lat IS NOT NULL`,
		labels: []string{"類型", "開放情形"}},
	{ID: "aed", Name: "AED", Group: "安全", Source: "衛生福利部", Dataset: "aed",
		base: `SELECT DISTINCT ON (aed_id) aed_id, place, lng, lat FROM data.aed
			WHERE lat IS NOT NULL AND lng IS NOT NULL ORDER BY aed_id`,
		detail: `SELECT place, address, lng, lat, spot, category FROM data.aed WHERE aed_id = $1 AND lat IS NOT NULL`,
		labels: []string{"放置位置", "場所類型"}},
	refCategory("shelter", "避難處所", "安全", "內政部消防署", "shelter", "ref.shelter", "shelter_id",
		"disaster_types, CASE WHEN for_weaker THEN '適合' END", []string{"適用災害", "避難弱者"}),
	refCategory("fuel", "加油站", "交通", "台灣中油", "fuel_station", "ref.fuel_station", "station_id",
		"open_hours, CASE WHEN self_service THEN '有' WHEN NOT self_service THEN '沒有' END", []string{"營業時間", "自助加油"}),
	refCategory("ev", "充電站", "交通", "交通部", "ev_station", "ref.ev_station", "station_id",
		"service_time, concat_ws('，', nullif('交流 ' || ac_connectors, '交流 0'), nullif('直流 ' || dc_connectors, '直流 0')), array_to_string(connector_types, '、')",
		[]string{"開放時間", "充電槍", "接頭"}),
	refCategory("bike", "YouBike", "交通", "交通部", "bike_station", "ref.bike_station", "station_uid",
		"capacity::text", []string{"車位"}),
	{ID: "parking", Name: "停車場", Group: "交通", Source: "交通部", Dataset: "car_park",
		base: `SELECT car_park_id, name, lng, lat FROM data.car_park WHERE lat IS NOT NULL AND lng IS NOT NULL`,
		detail: `SELECT name, address, lng, lat, total_spaces::text FROM data.car_park
			WHERE car_park_id = $1 AND lat IS NOT NULL LIMIT 1`,
		labels: []string{"車位"}},
	refCategory("ltc", "長照據點", "照顧", "衛生福利部", "ltc_facility", "ref.ltc_facility", "facility_id",
		"abc || ' 級', services", []string{"類型", "服務"}),
	refCategory("childcare", "托嬰中心", "照顧", "衛生福利部", "childcare_center", "ref.childcare_center", "facility_id",
		"", nil),
	refCategory("attraction", "景點", "旅遊", "交通部觀光署", "tourism_attraction", "ref.tourism_attraction", "attraction_id",
		"CASE WHEN free THEN '免費' END", []string{"門票"}),
	refCategory("hotel", "旅宿", "旅遊", "交通部觀光署", "tourism_hotel", "ref.tourism_hotel", "hotel_id",
		"rooms::text, CASE WHEN lowest_price > 0 THEN lowest_price || ' 元起' END", []string{"房間數", "價格"}),
}

func placeCategory(id string) (PlaceCategory, bool) {
	for _, c := range PlaceCategories {
		if c.ID == id {
			return c, true
		}
	}
	return PlaceCategory{}, false
}

type Place struct {
	ID       string
	Name     string
	Lon, Lat float64
	search   string
}

var errPlaceCategory = notFound("not_found", "找不到這個分類")

const placesTTL = time.Hour

func (s *Service) places(ctx context.Context, c PlaceCategory) ([]Place, error) {
	list, _, err := s.placeList.Get(ctx, c.ID, []string{c.Dataset}, placesTTL, func(ctx context.Context) ([]Place, error) {
		rows, err := s.App.QueryContext(ctx, c.base)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		cols, err := rows.Columns()
		if err != nil {
			return nil, err
		}
		out := []Place{}
		for rows.Next() {
			var p Place
			var brand string
			dest := []any{&p.ID, &p.Name, &p.Lon, &p.Lat}
			if len(cols) > 4 {
				dest = append(dest, &brand)
			}
			if err := rows.Scan(dest...); err != nil {
				return nil, err
			}
			p.search = strings.ToLower(p.Name + " " + brand)
			if p.Lat < 21.5 || p.Lat > 26.5 || p.Lon < 118 || p.Lon > 122.5 {
				continue
			}
			p.Lon, p.Lat = round5(p.Lon), round5(p.Lat)
			out = append(out, p)
		}
		return out, rows.Err()
	})
	return list, err
}

func round5(v float64) float64 { return math.Round(v*1e5) / 1e5 }

type PlaceCount struct {
	PlaceCategory
	Count int `json:"count"`
}

func (s *Service) PlaceCategoryList(ctx context.Context) ([]PlaceCount, error) {
	out := make([]PlaceCount, 0, len(PlaceCategories))
	for _, c := range PlaceCategories {
		list, err := s.places(ctx, c)
		if err != nil {
			return nil, err
		}
		out = append(out, PlaceCount{PlaceCategory: c, Count: len(list)})
	}
	return out, nil
}

type PlacePoints struct {
	IDs    []string  `json:"ids"`
	Coords []float64 `json:"coords"` // lon, lat, lon, lat...
}

func (s *Service) PlacePoints(ctx context.Context, category string) (*PlacePoints, error) {
	c, ok := placeCategory(category)
	if !ok {
		return nil, errPlaceCategory
	}
	list, err := s.places(ctx, c)
	if err != nil {
		return nil, err
	}
	out := &PlacePoints{IDs: make([]string, len(list)), Coords: make([]float64, 0, 2*len(list))}
	for i, p := range list {
		out.IDs[i] = p.ID
		out.Coords = append(out.Coords, p.Lon, p.Lat)
	}
	return out, nil
}

type NearPlace struct {
	Category string  `json:"category"`
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Lon      float64 `json:"lon"`
	Lat      float64 `json:"lat"`
	Distance int     `json:"distance"` // 公尺
}

const maxNear = 30

// distance 用等距圓柱近似，臺灣範圍內誤差很小。
func distance(lon1, lat1, lon2, lat2 float64) float64 {
	x := (lon2 - lon1) * math.Cos((lat1+lat2)/2*math.Pi/180)
	y := lat2 - lat1
	return math.Sqrt(x*x+y*y) * 111320
}

// NearbyPlaces 回傳最近的地點。q 不是空的時候只找名稱包含 q 的地點。
func (s *Service) NearbyPlaces(ctx context.Context, lon, lat float64, categories []string, q string) ([]NearPlace, error) {
	if lat < 21.5 || lat > 26.5 || lon < 118 || lon > 122.5 {
		return nil, badRequest("out_of_range", "這個位置不在臺灣")
	}
	q = strings.ToLower(strings.TrimSpace(q))
	if len([]rune(q)) > 40 {
		return nil, badRequest("invalid_query", "搜尋文字太長")
	}
	out := []NearPlace{}
	seen := map[string]bool{}
	for _, id := range categories {
		c, ok := placeCategory(id)
		if !ok {
			return nil, errPlaceCategory
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		list, err := s.places(ctx, c)
		if err != nil {
			return nil, err
		}
		for _, p := range list {
			if q != "" && !strings.Contains(p.search, q) {
				continue
			}
			d := distance(lon, lat, p.Lon, p.Lat)
			if len(out) == maxNear && d >= float64(out[maxNear-1].Distance) {
				continue
			}
			out = append(out, NearPlace{Category: c.ID, ID: p.ID, Name: p.Name, Lon: p.Lon, Lat: p.Lat, Distance: int(math.Round(d))})
			sort.SliceStable(out, func(i, j int) bool { return out[i].Distance < out[j].Distance })
			if len(out) > maxNear {
				out = out[:maxNear]
			}
		}
	}
	return out, nil
}

type PlaceDetail struct {
	Category string      `json:"category"`
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Address  string      `json:"address,omitempty"`
	Lon      float64     `json:"lon"`
	Lat      float64     `json:"lat"`
	Rows     [][2]string `json:"rows"`
	Source   string      `json:"source"`
}

var placeIDRe = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,64}$`)

var errPlaceNotFound = notFound("not_found", "找不到這個地點")

func (s *Service) PlaceDetail(ctx context.Context, category, id string) (*PlaceDetail, error) {
	c, ok := placeCategory(category)
	if !ok {
		return nil, errPlaceCategory
	}
	if !placeIDRe.MatchString(id) {
		return nil, errPlaceNotFound
	}
	var d *PlaceDetail
	var err error
	if c.ID == "toilet" {
		d, err = s.toiletDetail(ctx, id)
	} else {
		d, err = s.simpleDetail(ctx, c, id)
	}
	if err != nil {
		return nil, err
	}
	d.Category, d.ID, d.Source = c.ID, id, c.Source
	d.Lon, d.Lat = round5(d.Lon), round5(d.Lat)
	return d, nil
}

func (s *Service) simpleDetail(ctx context.Context, c PlaceCategory, id string) (*PlaceDetail, error) {
	var name, address sql.NullString
	var lon, lat float64
	extras := make([]sql.NullString, len(c.labels))
	dest := []any{&name, &address, &lon, &lat}
	for i := range extras {
		dest = append(dest, &extras[i])
	}
	err := s.App.QueryRowContext(ctx, c.detail, id).Scan(dest...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errPlaceNotFound
	}
	if err != nil {
		return nil, err
	}
	d := &PlaceDetail{Name: name.String, Address: strings.TrimSpace(address.String), Lon: lon, Lat: lat, Rows: [][2]string{}}
	for i, e := range extras {
		if v := strings.TrimSpace(e.String); v != "" {
			d.Rows = append(d.Rows, [2]string{c.labels[i], v})
		}
	}
	return d, nil
}

// toiletSuffixRe 拿掉名稱後面的廁所類型與樓層，同一個地點才會顯示同一個名稱。
const toiletSuffixRe = `([(（](男|女|無障礙|親子|性別友善|混合|廁所|廁)+[)）]|男|女|無障礙|親子|性別友善|混合|廁所|廁|[A-Za-z0-9]|\s|[-_－])+$`

var toiletSuffix = regexp.MustCompile(toiletSuffixRe)

func (s *Service) toiletDetail(ctx context.Context, id string) (*PlaceDetail, error) {
	rows, err := s.App.QueryContext(ctx, `
		SELECT t.name, coalesce(t.address, ''), t.type, t.place_type, t.grade, t.diaper, t.lng::float8, t.lat::float8
		  FROM data.public_toilet t
		  JOIN (SELECT round(lat, 4) AS la, round(lng, 4) AS ln FROM data.public_toilet WHERE number = $1) k
		    ON round(t.lat, 4) = k.la AND round(t.lng, 4) = k.ln
		 ORDER BY t.number`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var d *PlaceDetail
	types := map[string]int{}
	var order []string
	diaper := false
	grade, place := "", ""
	for rows.Next() {
		var name, address, typ, placeType, g string
		var dp bool
		var lon, lat float64
		if err := rows.Scan(&name, &address, &typ, &placeType, &g, &dp, &lon, &lat); err != nil {
			return nil, err
		}
		if d == nil {
			short := strings.TrimSpace(toiletSuffix.ReplaceAllString(name, ""))
			if short == "" {
				short = name
			}
			d = &PlaceDetail{Name: short, Address: strings.TrimSpace(address), Lon: lon, Lat: lat, Rows: [][2]string{}}
			grade, place = g, placeType
		}
		if types[typ] == 0 {
			order = append(order, typ)
		}
		types[typ]++
		diaper = diaper || dp
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if d == nil {
		return nil, errPlaceNotFound
	}
	var parts []string
	for _, t := range order {
		parts = append(parts, fmt.Sprintf("%s %d 間", t, types[t]))
	}
	d.Rows = append(d.Rows, [2]string{"廁所", strings.Join(parts, "、")})
	if place != "" {
		d.Rows = append(d.Rows, [2]string{"場所", place})
	}
	if grade != "" {
		d.Rows = append(d.Rows, [2]string{"等級", grade})
	}
	if diaper {
		d.Rows = append(d.Rows, [2]string{"尿布台", "有"})
	}
	return d, nil
}
