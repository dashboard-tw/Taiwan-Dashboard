// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package culture

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultURL = "https://cloud.culture.tw/frontsite/trans/SearchShowAction.do?method=doFindTypeJ&category=all"

// 只存未來 60 天內開始或仍在進行的場次
const window = 60 * 24 * time.Hour

var categoryNames = map[string]string{
	"1": "音樂", "2": "戲劇", "3": "舞蹈", "4": "親子", "5": "獨立音樂", "6": "展覽", "7": "講座",
	"8": "電影", "11": "綜藝", "13": "競賽", "14": "徵選", "15": "其他", "17": "演唱會", "19": "研習課程", "200": "閱讀",
}

var freeWords = []string{"免費", "免票", "自由入場", "免入場", "自由參觀"}

type Event struct {
	UID      string
	Seq      int
	Title    string
	Category string
	StartsAt time.Time
	EndsAt   time.Time
	Venue    string
	Address  string
	County   string
	Lon, Lat *float64
	Free     bool
	URL      string
}

type flex string

func (f *flex) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "null" {
		s = ""
	}
	*f = flex(strings.TrimSpace(s))
	return nil
}

type rawShow struct {
	Time         string `json:"time"`
	EndTime      string `json:"endTime"`
	Location     string `json:"location"`
	LocationName string `json:"locationName"`
	Price        string `json:"price"`
	Latitude     flex   `json:"latitude"`
	Longitude    flex   `json:"longitude"`
}

type rawEvent struct {
	UID              string    `json:"UID"`
	Title            string    `json:"title"`
	Category         flex      `json:"category"`
	ShowInfo         []rawShow `json:"showInfo"`
	SourceWebPromote string    `json:"sourceWebPromote"`
	WebSales         string    `json:"webSales"`
}

const timeLayout = "2006/01/02 15:04:05"

func coord(lon, lat flex) (*float64, *float64) {
	x, err1 := strconv.ParseFloat(string(lon), 64)
	y, err2 := strconv.ParseFloat(string(lat), 64)
	if err1 != nil || err2 != nil || y < 21.5 || y > 26.5 || x < 118 || x > 122.5 {
		return nil, nil
	}
	return &x, &y
}

func link(list ...string) string {
	for _, s := range list {
		s = strings.TrimSpace(s)
		if strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://") {
			return s
		}
	}
	return ""
}

var paidRe = regexp.MustCompile(`\d\s*[萬千]?元|NT\$?\s*\d|\$\s*\d|付費`)

func isFree(price, title string) bool {
	if strings.TrimSpace(price) == "0" {
		return true
	}
	if paidRe.MatchString(price) || paidRe.MatchString(title) {
		return false
	}
	for _, t := range []string{price, title} {
		for _, w := range freeWords {
			if strings.Contains(t, w) {
				return true
			}
		}
	}
	return false
}

func clean(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// ParseEvents 回傳 from 之後還沒結束、to 之前開始的場次。對不到縣市的場次 County 留空。
func ParseEvents(b []byte, counties *pipeline.Counties, from, to time.Time) ([]Event, error) {
	var list []rawEvent
	if err := json.Unmarshal(pipeline.StripBOM(b), &list); err != nil {
		return nil, fmt.Errorf("藝文活動 JSON：%w", err)
	}
	var out []Event
	seen := map[string]bool{}
	for _, e := range list {
		uid := strings.TrimSpace(e.UID)
		title := clean(e.Title)
		if uid == "" || title == "" || seen[uid] {
			continue
		}
		seen[uid] = true
		cat, ok := categoryNames[string(e.Category)]
		if !ok {
			cat = "其他"
		}
		url := link(e.SourceWebPromote, e.WebSales)
		for i, s := range e.ShowInfo {
			start, err := pipeline.ParseTaipeiTime(s.Time, timeLayout)
			if err != nil {
				continue
			}
			end, err := pipeline.ParseTaipeiTime(s.EndTime, timeLayout)
			if err != nil || end.Before(start) {
				end = start
			}
			if end.Before(from) || !start.Before(to) {
				continue
			}
			addr := strings.TrimLeft(clean(s.Location), "0123456789 ")
			venue := clean(s.LocationName)
			county, ok := counties.CodeFromAddress(addr)
			if !ok {
				county, _ = counties.CodeFromAddress(venue)
			}
			lon, lat := coord(s.Longitude, s.Latitude)
			out = append(out, Event{UID: uid, Seq: i + 1, Title: title, Category: cat, StartsAt: start, EndsAt: end,
				Venue: venue, Address: addr, County: county, Lon: lon, Lat: lat,
				Free: isFree(s.Price, title), URL: url})
		}
	}
	return out, nil
}

type Pipeline struct{ URL string }

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "culture_event",
		Name:         "藝文活動（未來 60 天）",
		SourceAgency: "文化部",
		SourceURL:    "https://data.gov.tw/dataset/6478",
		UpdateFreq:   24 * time.Hour,
		StaleAfter:   3 * 24 * time.Hour,
	}
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	now := env.Now()
	list, err := ParseEvents(body, counties, now, now.Add(window))
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	if len(list) == 0 {
		return res, fmt.Errorf("藝文活動沒有未來 60 天的場次")
	}
	rows := make([][]any, len(list))
	for i, e := range list {
		rows[i] = []any{e.UID, e.Seq, e.Title, e.Category, e.StartsAt, e.EndsAt,
			pipeline.NullIfEmpty(e.Venue), pipeline.NullIfEmpty(e.Address), pipeline.NullIfEmpty(e.County),
			e.Lon, e.Lat, e.Free, pipeline.NullIfEmpty(e.URL)}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.culture_event`); err != nil {
		return res, err
	}
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.culture_event (uid, seq, title, category, starts_at, ends_at, venue, address, county_code, lon, lat, is_free, url) VALUES`,
		rows, "")
	if err != nil {
		return res, fmt.Errorf("insert data.culture_event: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE data.culture_event e SET county_code = c.code
		FROM ref.county c
		WHERE e.county_code IS NULL AND e.geom IS NOT NULL AND ST_Contains(c.boundary, e.geom)`); err != nil {
		return res, fmt.Errorf("locate culture events: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE data.culture_event e SET county_code = t.county_code
		FROM (SELECT name, min(county_code) AS county_code FROM ref.forecast_town
		       GROUP BY name HAVING count(DISTINCT county_code) = 1) t
		WHERE e.county_code IS NULL AND starts_with(e.address, t.name)`); err != nil {
		return res, fmt.Errorf("match culture event towns: %w", err)
	}
	var unknown int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM data.culture_event WHERE county_code IS NULL`).Scan(&unknown); err != nil {
		return res, err
	}
	if unknown > 0 {
		res.Warnf("%d 個場次對不到縣市", unknown)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	res.ObserveTime(now)
	return res, nil
}
