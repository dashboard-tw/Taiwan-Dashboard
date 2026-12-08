// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package accidenta2 抓警政署即時交通事故資料（A2 類），按縣市與月份加總件數與受傷人數。
package accidenta2

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DataGovBase = "https://data.gov.tw/api/v2/rest/dataset/"

const datasetNID = 13139

const (
	day       = 24 * time.Hour
	maxMonths = 25
)

type Totals struct {
	Accidents, Injuries, Deaths int
}

// Cell 是約 200 公尺見方的格子。X、Y 是經緯度乘以 CellScale 後四捨五入。
type Cell struct {
	County string
	X, Y   int
}

const CellScale = 500

type Month struct {
	Month    time.Time
	National Totals
	County   map[string]*Totals
	Cells    map[Cell]*Totals
	LastDay  time.Time
	Unknown  []string
	Other    int
}

var casualtyRE = regexp.MustCompile(`死亡(\d+);受傷(\d+)`)

// Parse 讀一個月份的 CSV。每件事故只算第 1 順位當事者那一列。
func Parse(r io.Reader, month time.Time, counties *pipeline.Counties) (*Month, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	cr.ReuseRecord = true
	head, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read A2 header: %w", err)
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF"))] = i
	}
	need := []string{"發生日期", "事故類別名稱", "處理單位名稱警局層", "發生地點", "死亡受傷人數", "當事者順位"}
	for _, n := range need {
		if _, ok := col[n]; !ok {
			return nil, fmt.Errorf("A2 少了欄位 %s", n)
		}
	}
	out := &Month{Month: month, County: map[string]*Totals{}, Cells: map[Cell]*Totals{}}
	seenUnknown := map[string]bool{}
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read A2: %w", err)
		}
		get := func(name string) string {
			if i := col[name]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		if get("當事者順位") != "1" || get("事故類別名稱") != "A2" {
			continue
		}
		d, err := time.ParseInLocation("20060102", get("發生日期"), pipeline.Taipei)
		if err != nil {
			continue
		}
		if d.Year() != month.Year() || d.Month() != month.Month() {
			out.Other++
			continue
		}
		m := casualtyRE.FindStringSubmatch(get("死亡受傷人數"))
		if m == nil {
			return nil, fmt.Errorf("A2 死亡受傷人數格式不對：%s", get("死亡受傷人數"))
		}
		deaths, _ := strconv.Atoi(m[1])
		injuries, _ := strconv.Atoi(m[2])
		out.National.Accidents++
		out.National.Injuries += injuries
		out.National.Deaths += deaths
		if d.After(out.LastDay) {
			out.LastDay = d
		}
		code, ok := counties.CodeFromAddress(get("發生地點"))
		if !ok {
			code, ok = counties.CodeFromAddress(get("處理單位名稱警局層"))
		}
		if !ok {
			if n := get("處理單位名稱警局層"); !seenUnknown[n] {
				seenUnknown[n] = true
				out.Unknown = append(out.Unknown, n)
			}
			continue
		}
		t := out.County[code]
		if t == nil {
			t = &Totals{}
			out.County[code] = t
		}
		t.Accidents++
		t.Injuries += injuries
		t.Deaths += deaths
		if x, y, ok := cellOf(get("經度"), get("緯度")); ok {
			k := Cell{code, x, y}
			c := out.Cells[k]
			if c == nil {
				c = &Totals{}
				out.Cells[k] = c
			}
			c.Accidents++
			c.Injuries += injuries
			c.Deaths += deaths
		}
	}
	if out.National.Accidents == 0 {
		return nil, errors.New("A2 沒有這個月份的事故")
	}
	return out, nil
}

func cellOf(lon, lat string) (int, int, bool) {
	x, err1 := strconv.ParseFloat(lon, 64)
	y, err2 := strconv.ParseFloat(lat, 64)
	if err1 != nil || err2 != nil || x < 118 || x > 122.5 || y < 21.5 || y > 26.5 {
		return 0, 0, false
	}
	return int(math.Round(x * CellScale)), int(math.Round(y * CellScale)), true
}

// OpenZip 回傳壓縮檔裡的事故 CSV。
func OpenZip(body []byte) (io.ReadCloser, error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, fmt.Errorf("open A2 zip: %w", err)
	}
	for _, f := range zr.File {
		name := strings.ToUpper(f.Name)
		if strings.HasPrefix(name, "NPA_TMA2") && strings.HasSuffix(name, ".CSV") {
			return f.Open()
		}
	}
	return nil, errors.New("A2 壓縮檔裡沒有事故 CSV")
}

type Pipeline struct {
	Base    string
	Refresh int
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "accident_a2",
		Name:         "各縣市每月 A2 類道路交通事故",
		SourceAgency: "內政部警政署",
		SourceURL:    "https://data.gov.tw/dataset/13139",
		UpdateFreq:   15 * day,
		StaleAfter:   75 * day,
	}
}

type file struct {
	month time.Time
	url   string
}

var nameRe = regexp.MustCompile(`^(\d{2,3})_NPA_TMA2_(\d{1,2})\.zip$`)

func monthFiles(ctx context.Context, env pipeline.Env, base string) ([]file, error) {
	u := fmt.Sprintf("%s%d", base, datasetNID)
	b, err := env.Fetch.Get(ctx, u, u)
	if err != nil {
		return nil, err
	}
	var d struct {
		Result struct {
			Distribution []struct {
				URL  string `json:"resourceDownloadUrl"`
				Desc string `json:"resourceDescription"`
			} `json:"distribution"`
		} `json:"result"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &d); err != nil {
		return nil, fmt.Errorf("decode dataset %d: %w", datasetNID, err)
	}
	seen := map[time.Time]bool{}
	var out []file
	for _, x := range d.Result.Distribution {
		m := nameRe.FindStringSubmatch(strings.TrimSpace(x.Desc))
		if m == nil {
			continue
		}
		y, _ := strconv.Atoi(m[1])
		mon, _ := strconv.Atoi(m[2])
		if mon < 1 || mon > 12 {
			continue
		}
		t := time.Date(y+1911, time.Month(mon), 1, 0, 0, 0, 0, pipeline.Taipei)
		if seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, file{t, x.URL})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("資料集 %d 找不到月份檔", datasetNID)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].month.After(out[j].month) })
	if len(out) > maxMonths {
		out = out[:maxMonths]
	}
	return out, nil
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	refresh := p.Refresh
	if refresh <= 0 {
		refresh = 2
	}
	files, err := monthFiles(ctx, env, p.Base)
	if err != nil {
		return res, err
	}
	have := map[string]bool{}
	rows, err := env.DB.QueryContext(ctx, `SELECT month FROM data.accident_a2_national WHERE has_cells`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var m time.Time
		if err := rows.Scan(&m); err != nil {
			rows.Close()
			return res, err
		}
		have[m.Format(time.DateOnly)] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var months []*Month
	for i, f := range files {
		label := f.month.Format("2006-01")
		if i >= refresh && have[f.month.Format(time.DateOnly)] {
			continue
		}
		body, err := env.Fetch.Get(ctx, f.url, f.url)
		if err != nil {
			return res, fmt.Errorf("%s: %w", label, err)
		}
		rc, err := OpenZip(body)
		if err != nil {
			return res, fmt.Errorf("%s: %w", label, err)
		}
		m, err := Parse(rc, f.month, counties)
		rc.Close()
		if err != nil {
			return res, fmt.Errorf("%s: %w", label, err)
		}
		if len(m.Unknown) > 0 {
			res.Warnf("%s 有對不到縣市的事故：%s", label, strings.Join(m.Unknown, "、"))
		}
		if m.Other > 0 {
			res.Warnf("%s 的檔案有 %d 件其他月份的事故", label, m.Other)
		}
		res.RowsFetched += m.National.Accidents
		months = append(months, m)
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for _, m := range months {
		month := m.Month.Format(time.DateOnly)
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.accident_a2_month WHERE month = $1`, month); err != nil {
			return res, err
		}
		var data [][]any
		for code, t := range m.County {
			data = append(data, []any{month, code, t.Accidents, t.Injuries, t.Deaths})
		}
		n, err := pipeline.InsertRows(ctx, tx,
			`INSERT INTO data.accident_a2_month (month, county_code, accidents, injuries, deaths) VALUES`, data, ``)
		if err != nil {
			return res, fmt.Errorf("insert data.accident_a2_month: %w", err)
		}
		res.RowsInserted += n
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.accident_a2_cell WHERE month = $1`, month); err != nil {
			return res, err
		}
		data = data[:0]
		for k, t := range m.Cells {
			data = append(data, []any{month, k.County, k.X, k.Y, t.Accidents, t.Injuries, t.Deaths})
		}
		n, err = pipeline.InsertRows(ctx, tx,
			`INSERT INTO data.accident_a2_cell (month, county_code, x, y, accidents, injuries, deaths) VALUES`, data, ``)
		if err != nil {
			return res, fmt.Errorf("insert data.accident_a2_cell: %w", err)
		}
		res.RowsInserted += n
		r, err := tx.ExecContext(ctx, `
			DELETE FROM data.accident_a2_cell a USING ref.county c
			WHERE a.month = $1 AND c.code = a.county_code
			  AND NOT ST_DWithin(c.boundary, ST_SetSRID(ST_MakePoint(a.x::float8 / $2, a.y::float8 / $2), 4326), 0.01)`,
			month, CellScale)
		if err != nil {
			return res, fmt.Errorf("drop misplaced cells: %w", err)
		}
		if k, _ := r.RowsAffected(); k > 0 {
			res.Warnf("%s 有 %d 格座標不在事故縣市內，已略過", m.Month.Format("2006-01"), k)
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE data.accident_a2_cell a SET town_code = (
			    SELECT t.code FROM ref.town t WHERE t.county_code = a.county_code
			    ORDER BY t.boundary <-> ST_SetSRID(ST_MakePoint(a.x::float8 / $2, a.y::float8 / $2), 4326) LIMIT 1)
			WHERE a.month = $1`, month, CellScale); err != nil {
			return res, fmt.Errorf("set cell towns: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO data.accident_a2_national (month, accidents, injuries, deaths, last_day, has_cells)
			VALUES ($1, $2, $3, $4, $5, true)
			ON CONFLICT (month) DO UPDATE SET accidents = EXCLUDED.accidents, injuries = EXCLUDED.injuries,
			    deaths = EXCLUDED.deaths, last_day = EXCLUDED.last_day, has_cells = true`,
			month, m.National.Accidents, m.National.Injuries, m.National.Deaths, m.LastDay.Format(time.DateOnly)); err != nil {
			return res, fmt.Errorf("upsert data.accident_a2_national: %w", err)
		}
		res.RowsInserted++
	}
	if len(files) > 0 {
		oldest := files[len(files)-1].month.Format(time.DateOnly)
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.accident_a2_cell WHERE month < $1`, oldest); err != nil {
			return res, err
		}
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var last sql.NullTime
	if err := env.DB.QueryRowContext(ctx, `SELECT max(last_day) FROM data.accident_a2_national`).Scan(&last); err != nil {
		return res, err
	}
	if last.Valid {
		res.ObserveTime(time.Date(last.Time.Year(), last.Time.Month(), last.Time.Day(), 0, 0, 0, 0, pipeline.Taipei))
	}
	return res, nil
}
