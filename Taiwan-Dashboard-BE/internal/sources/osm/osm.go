// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package osm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultURL = "https://overpass-api.de/api/interpreter"

// Kind 是一種地點。每種各自抓取，Filter 是 Overpass 的條件
type Kind struct {
	ID, Name, Filter string
	NeedName         bool
}

var Kinds = []Kind{
	{ID: "convenience", Name: "便利商店", Filter: `["shop"="convenience"]`},
	{ID: "supermarket", Name: "超市", Filter: `["shop"="supermarket"]`},
	{ID: "cafe", Name: "咖啡廳", Filter: `["amenity"="cafe"]`},
	{ID: "park", Name: "公園", Filter: `["leisure"="park"]["name"]`, NeedName: true},
	{ID: "pharmacy", Name: "藥局", Filter: `["amenity"="pharmacy"]`},
	{ID: "medical", Name: "醫院診所", Filter: `["amenity"~"^(hospital|clinic|doctors)$"]`},
	{ID: "post", Name: "郵局", Filter: `["amenity"="post_office"]`},
	{ID: "atm", Name: "ATM", Filter: `["amenity"="atm"]`},
	{ID: "water", Name: "飲水機", Filter: `["amenity"="drinking_water"]`},
	{ID: "restaurant", Name: "餐廳", Filter: `["amenity"="restaurant"]`},
	{ID: "fastfood", Name: "速食小吃", Filter: `["amenity"="fast_food"]`},
	{ID: "drinks", Name: "飲料店", Filter: `["shop"="beverages"]`},
	{ID: "bakery", Name: "麵包店", Filter: `["shop"="bakery"]`},
	{ID: "bar", Name: "酒吧", Filter: `["amenity"~"^(bar|pub)$"]`},
	{ID: "market", Name: "市場", Filter: `["amenity"="marketplace"]`},
	{ID: "mall", Name: "百貨商場", Filter: `["shop"~"^(mall|department_store)$"]`},
	{ID: "chemist", Name: "藥妝店", Filter: `["shop"="chemist"]`},
	{ID: "books", Name: "書店", Filter: `["shop"="books"]`},
	{ID: "bank", Name: "銀行", Filter: `["amenity"="bank"]`},
	{ID: "laundry", Name: "洗衣店", Filter: `["shop"~"^(laundry|dry_cleaning)$"]`},
	{ID: "hair", Name: "美髮", Filter: `["shop"="hairdresser"]`},
	{ID: "optician", Name: "眼鏡行", Filter: `["shop"="optician"]`},
	{ID: "dentist", Name: "牙醫", Filter: `["amenity"="dentist"]`},
	{ID: "vet", Name: "動物醫院", Filter: `["amenity"="veterinary"]`},
	{ID: "police", Name: "警察局", Filter: `["amenity"="police"]`},
	{ID: "fire", Name: "消防隊", Filter: `["amenity"="fire_station"]`},
	{ID: "townhall", Name: "公所", Filter: `["amenity"="townhall"]`},
	{ID: "school", Name: "學校", Filter: `["amenity"~"^(school|university|college)$"]`},
	{ID: "kindergarten", Name: "幼兒園", Filter: `["amenity"="kindergarten"]`},
	{ID: "playground", Name: "遊戲場", Filter: `["leisure"="playground"]`},
	{ID: "fitness", Name: "健身房", Filter: `["leisure"="fitness_centre"]`},
	{ID: "cinema", Name: "電影院", Filter: `["amenity"="cinema"]`},
	{ID: "museum", Name: "博物館", Filter: `["tourism"="museum"]`},
	{ID: "community", Name: "活動中心", Filter: `["amenity"="community_centre"]`},
	{ID: "worship", Name: "宮廟與教會", Filter: `["amenity"="place_of_worship"]`},
	{ID: "viewpoint", Name: "觀景點", Filter: `["tourism"="viewpoint"]`},
	{ID: "camp", Name: "露營區", Filter: `["tourism"="camp_site"]`},
}

func KindByID(id string) (Kind, bool) {
	for _, k := range Kinds {
		if k.ID == id {
			return k, true
		}
	}
	return Kind{}, false
}

func (k Kind) Query() string {
	return `[out:json][timeout:170];
area["ISO3166-1"="TW"][admin_level=2]->.tw;
nwr` + k.Filter + `(area.tw);
out center tags;`
}

type Place struct {
	ID, Category, Name, Brand, Hours string
	Lat, Lng                         float64
}

func first(tags map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(tags[k]); v != "" {
			return v
		}
	}
	return ""
}

// Parse 讀 Overpass 的 JSON。沒有座標或不在臺灣範圍的略過。
func Parse(body []byte, k Kind) ([]Place, error) {
	var doc struct {
		Elements []struct {
			Type   string                      `json:"type"`
			ID     int64                       `json:"id"`
			Lat    *float64                    `json:"lat"`
			Lon    *float64                    `json:"lon"`
			Center *struct{ Lat, Lon float64 } `json:"center"`
			Tags   map[string]string           `json:"tags"`
		} `json:"elements"`
		Remark string `json:"remark"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(body), &doc); err != nil {
		return nil, fmt.Errorf("decode overpass: %w", err)
	}
	if doc.Remark != "" && len(doc.Elements) == 0 {
		return nil, fmt.Errorf("overpass: %s", pipeline.Truncate(doc.Remark, 200))
	}
	var out []Place
	seen := map[string]bool{}
	for _, e := range doc.Elements {
		if e.Type == "" || len(e.Tags) == 0 {
			continue
		}
		var lat, lng float64
		switch {
		case e.Lat != nil && e.Lon != nil:
			lat, lng = *e.Lat, *e.Lon
		case e.Center != nil:
			lat, lng = e.Center.Lat, e.Center.Lon
		default:
			continue
		}
		if lat < 21.5 || lat > 26.5 || lng < 118 || lng > 122.5 {
			continue
		}
		brand := first(e.Tags, "brand:zh", "brand")
		if brand == "" && k.ID == "atm" {
			brand = first(e.Tags, "operator:zh", "operator")
		}
		name := first(e.Tags, "name:zh-Hant", "name:zh", "name")
		if name == "" {
			if k.NeedName {
				continue
			}
			name = brand
		}
		if name == "" {
			name = k.Name
		}
		if b := first(e.Tags, "branch:zh", "branch"); b != "" && !strings.Contains(name, b) {
			name += " " + b
		}
		id := e.Type[:1] + fmt.Sprint(e.ID)
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, Place{ID: id, Category: k.ID, Name: pipeline.Truncate(name, 200),
			Brand: pipeline.Truncate(brand, 100), Hours: pipeline.Truncate(first(e.Tags, "opening_hours"), 200),
			Lat: lat, Lng: lng})
	}
	return out, nil
}

// Gap 是兩次 Overpass 請求之間至少要隔的時間。所有種類共用
var Gap = 2 * time.Minute

var (
	turn = make(chan struct{}, 1)
	last time.Time
)

func waitTurn(ctx context.Context) (func(), error) {
	select {
	case turn <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if d := time.Until(last.Add(Gap)); d > 0 {
		select {
		case <-time.After(d):
		case <-ctx.Done():
			<-turn
			return nil, ctx.Err()
		}
	}
	return func() {
		last = time.Now()
		<-turn
	}, nil
}

type Pipeline struct {
	URL    string
	Kind   Kind
	Client *http.Client // nil uses a client with a long timeout
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "osm_" + p.Kind.ID,
		Name:         p.Kind.Name + "（OpenStreetMap）",
		SourceAgency: "OpenStreetMap 貢獻者",
		SourceURL:    "https://www.openstreetmap.org/copyright",
		UpdateFreq:   60 * 24 * time.Hour,
		StaleAfter:   150 * 24 * time.Hour,
		License:      "ODbL 1.0",
	}
}

// StartLater 讓啟動時的第一次抓取在背景排隊，不擋其他資料
func (p *Pipeline) StartLater() bool { return true }

// Gate 讓各種類輪流抓。排隊時不佔資料庫連線
func (p *Pipeline) Gate(ctx context.Context) (func(), error) { return waitTurn(ctx) }

func (p *Pipeline) RunTimeout() time.Duration { return 30 * time.Minute }

const maxBody = 80 << 20

func (p *Pipeline) fetch(ctx context.Context, ua string) ([]byte, error) {
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 200 * time.Second}
	}
	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Minute):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.URL,
			strings.NewReader(url.Values{"data": {p.Kind.Query()}}.Encode()))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("User-Agent", ua)
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("POST %s: HTTP %d", p.URL, resp.StatusCode)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("POST %s: HTTP %d", p.URL, resp.StatusCode)
		}
		if len(body) > maxBody {
			return nil, errors.New("overpass response too large")
		}
		return body, nil
	}
	return nil, lastErr
}

// MinRows 以下視為抓取失敗，保留舊資料
const MinRows = 20

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	ua := "dashboard.tw (+https://dashboard.tw)"
	if env.Fetch != nil && env.Fetch.UserAgent != "" {
		ua = env.Fetch.UserAgent
	}
	body, err := p.fetch(ctx, ua)
	if err != nil {
		return res, err
	}
	list, err := Parse(body, p.Kind)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	if len(list) < MinRows {
		return res, fmt.Errorf("%s 只有 %d 筆", p.Kind.Name, len(list))
	}
	rows := make([][]any, 0, len(list))
	for _, x := range list {
		rows = append(rows, []any{x.ID, x.Category, x.Name, pipeline.NullIfEmpty(x.Brand),
			pipeline.NullIfEmpty(x.Hours), x.Lat, x.Lng})
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.osm_place WHERE category = $1`, p.Kind.ID); err != nil {
		return res, err
	}
	if res.RowsInserted, err = pipeline.InsertRows(ctx, tx, `INSERT INTO data.osm_place
		(osm_id, category, name, brand, opening_hours, lat, lng) VALUES`, rows, ""); err != nil {
		return res, fmt.Errorf("insert osm places: %w", err)
	}
	res.ObserveTime(env.Now())
	return res, tx.Commit()
}
