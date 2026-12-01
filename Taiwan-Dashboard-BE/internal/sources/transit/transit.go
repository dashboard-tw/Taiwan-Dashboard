// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package transit 抓 TDX 的路外停車場與公車站牌。兩者幾乎不變動，每月抓一次。
package transit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/sources/tdx"
)

type City struct {
	Name, County string
}

var Cities = []City{
	{"Taipei", "63000"}, {"NewTaipei", "65000"}, {"Taoyuan", "68000"}, {"Taichung", "66000"}, {"Tainan", "67000"},
	{"Kaohsiung", "64000"}, {"Keelung", "10017"}, {"Hsinchu", "10018"}, {"HsinchuCounty", "10004"},
	{"MiaoliCounty", "10005"}, {"ChanghuaCounty", "10007"}, {"NantouCounty", "10008"}, {"YunlinCounty", "10009"},
	{"Chiayi", "10020"}, {"ChiayiCounty", "10010"}, {"PingtungCounty", "10013"}, {"YilanCounty", "10002"},
	{"HualienCounty", "10015"}, {"TaitungCounty", "10014"}, {"PenghuCounty", "10016"}, {"KinmenCounty", "09020"},
	{"LienchiangCounty", "09007"},
}

type name struct {
	Zh string `json:"Zh_tw"`
}

type position struct {
	Lat float64 `json:"PositionLat"`
	Lon float64 `json:"PositionLon"`
}

func coord(p position) (any, any) {
	if p.Lat < 20 || p.Lat > 27 || p.Lon < 116 || p.Lon > 123 {
		return nil, nil
	}
	return p.Lat, p.Lon
}

func replaceAll(ctx context.Context, env pipeline.Env, table, head string, data [][]any) (int, error) {
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM `+table); err != nil {
		return 0, err
	}
	n, err := pipeline.InsertRows(ctx, tx, head, data, "")
	if err != nil {
		return 0, fmt.Errorf("insert %s: %w", table, err)
	}
	return n, tx.Commit()
}

// ---------- 路外停車場 ----------

type ParkingPipeline struct {
	TDX    *tdx.Client
	Cities []City // 空的用 Cities
}

func (p *ParkingPipeline) Dataset() pipeline.Dataset {
	// 停車場名冊幾乎不變，標成不定期更新（UpdateFreq 為 0）
	return pipeline.Dataset{ID: "car_park", Name: "路外停車場與車位數", SourceAgency: "交通部（TDX 運輸資料流通服務）",
		SourceURL: "https://tdx.transportdata.tw/", StaleAfter: 70 * 24 * time.Hour}
}

func ParseCarParks(b []byte) (map[string][]any, error) {
	var doc struct {
		CarParks []struct {
			ID       string   `json:"CarParkID"`
			Name     name     `json:"CarParkName"`
			Address  string   `json:"Address"`
			Position position `json:"CarParkPosition"`
		} `json:"CarParks"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &doc); err != nil {
		return nil, fmt.Errorf("decode car parks: %w", err)
	}
	out := map[string][]any{}
	for _, c := range doc.CarParks {
		if c.ID == "" {
			continue
		}
		lat, lng := coord(c.Position)
		out[c.ID] = []any{c.ID, c.Name.Zh, c.Address, lat, lng}
	}
	return out, nil
}

func ParseSpaces(b []byte) (map[string]int, error) {
	var doc struct {
		Spaces []struct {
			ID    string `json:"CarParkID"`
			Total int    `json:"TotalSpaces"`
		} `json:"ParkingSpaces"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &doc); err != nil {
		return nil, fmt.Errorf("decode parking spaces: %w", err)
	}
	out := map[string]int{}
	for _, s := range doc.Spaces {
		out[s.ID] = s.Total
	}
	return out, nil
}

func (p *ParkingPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	list := p.Cities
	if len(list) == 0 {
		list = Cities
	}
	var data [][]any
	for _, c := range list {
		b, err := p.TDX.Get(ctx, env, "v1/Parking/OffStreet/CarPark/City/"+c.Name, nil)
		if err != nil {
			if errors.Is(err, tdx.ErrNoKey) {
				return res, err
			}
			res.Warnf("%s 停車場：%v", c.Name, err)
			continue
		}
		parks, err := ParseCarParks(b)
		if err != nil {
			return res, err
		}
		spaces := map[string]int{}
		if b, err := p.TDX.Get(ctx, env, "v1/Parking/OffStreet/ParkingSpace/City/"+c.Name, nil); err == nil {
			if spaces, err = ParseSpaces(b); err != nil {
				return res, err
			}
		} else {
			res.Warnf("%s 車位數：%v", c.Name, err)
		}
		for id, r := range parks {
			var total any
			if n, ok := spaces[id]; ok && n > 0 {
				total = n
			}
			data = append(data, []any{c.County + ":" + id, r[1], c.County, r[2], total, r[3], r[4]})
		}
	}
	res.RowsFetched = len(data)
	if len(data) < 1000 {
		return res, fmt.Errorf("停車場只有 %d 筆", len(data))
	}
	n, err := replaceAll(ctx, env, "data.car_park",
		`INSERT INTO data.car_park (car_park_id, name, county_code, address, total_spaces, lat, lng) VALUES`, data)
	res.RowsInserted = n
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 公車站牌 ----------

type BusStopPipeline struct {
	TDX    *tdx.Client
	Cities []City
}

func (p *BusStopPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "bus_stop", Name: "市區公車站牌", SourceAgency: "交通部（TDX 運輸資料流通服務）",
		SourceURL: "https://tdx.transportdata.tw/", StaleAfter: 70 * 24 * time.Hour}
}

// ParseStops 回傳站牌：站牌代碼、站位代碼、名稱、緯度、經度。
func ParseStops(b []byte) ([][]any, error) {
	var list []struct {
		UID       string   `json:"StopUID"`
		StationID string   `json:"StationID"`
		Name      name     `json:"StopName"`
		Position  position `json:"StopPosition"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &list); err != nil {
		return nil, fmt.Errorf("decode bus stops: %w", err)
	}
	var out [][]any
	for _, s := range list {
		if s.UID == "" {
			continue
		}
		lat, lng := coord(s.Position)
		out = append(out, []any{s.UID, s.StationID, s.Name.Zh, lat, lng})
	}
	return out, nil
}

func (p *BusStopPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	list := p.Cities
	if len(list) == 0 {
		list = Cities
	}
	seen := map[string]bool{}
	var data [][]any
	for _, c := range list {
		q := url.Values{"$select": {"StopUID,StationID,StopName,StopPosition"}}
		b, err := p.TDX.Get(ctx, env, "v2/Bus/Stop/City/"+c.Name, q)
		if err != nil {
			if errors.Is(err, tdx.ErrNoKey) {
				return res, err
			}
			res.Warnf("%s 公車站牌：%v", c.Name, err)
			continue
		}
		stops, err := ParseStops(b)
		if err != nil {
			return res, err
		}
		for _, s := range stops {
			if seen[s[0].(string)] {
				continue
			}
			seen[s[0].(string)] = true
			data = append(data, []any{s[0], s[1], s[2], c.County, s[3], s[4]})
		}
	}
	res.RowsFetched = len(data)
	if len(data) < 10000 {
		return res, fmt.Errorf("公車站牌只有 %d 筆", len(data))
	}
	n, err := replaceAll(ctx, env, "data.bus_stop",
		`INSERT INTO data.bus_stop (stop_uid, station_id, name, county_code, lat, lng) VALUES`, data)
	res.RowsInserted = n
	res.ObserveTime(env.Now())
	return res, err
}

// TDX 每分鐘有呼叫上限，逐縣市抓要比一般 pipeline 久。
func (p *ParkingPipeline) RunTimeout() time.Duration { return 30 * time.Minute }

func (p *BusStopPipeline) RunTimeout() time.Duration { return 30 * time.Minute }
