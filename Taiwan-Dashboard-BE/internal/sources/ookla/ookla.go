// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package ookla 讀 Ookla 公開的每季網速圖磚，只取臺灣範圍，依鄉鎮市區加總。
// 授權是 CC BY-NC-SA 4.0，只在網站顯示，不放進開放資料 API。
package ookla

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/parquet-go/parquet-go"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultBase = "https://ookla-open-data.s3.amazonaws.com"

const DatasetID = "network_speed"

var Kinds = []string{"fixed", "mobile"}

// 臺灣本島與離島的經緯度範圍。中國沿海的圖磚對不到鄉鎮，會被丟掉
const (
	minLon, maxLon = 118.0, 122.5
	minLat, maxLat = 21.5, 26.5
	zoom           = 16
)

const keepQuarters = 8

type Pipeline struct {
	Base string
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           DatasetID,
		Name:         "固定網路與行動網路速度",
		SourceAgency: "Ookla",
		SourceURL:    "https://github.com/teamookla/ookla-open-data",
		License:      "CC BY-NC-SA 4.0（Speedtest® by Ookla® Global Fixed and Mobile Network Performance Maps）",
		UpdateFreq:   90 * 24 * time.Hour,
		StaleAfter:   200 * 24 * time.Hour,
	}
}

type object struct {
	key  string
	size int64
}

var keyRe = regexp.MustCompile(`^parquet/performance/type=(fixed|mobile)/year=(\d{4})/quarter=([1-4])/[^/]+\.parquet$`)

// latest 找兩種網路都有檔案的最新一季
func latest(ctx context.Context, env pipeline.Env, base string) (time.Time, map[string]object, error) {
	u := base + "/?list-type=2&prefix=parquet/performance/"
	body, err := env.Fetch.Get(ctx, u, u)
	if err != nil {
		return time.Time{}, nil, err
	}
	var doc struct {
		Truncated bool `xml:"IsTruncated"`
		Contents  []struct {
			Key  string `xml:"Key"`
			Size int64  `xml:"Size"`
		} `xml:"Contents"`
	}
	if err := xml.Unmarshal(body, &doc); err != nil {
		return time.Time{}, nil, fmt.Errorf("decode ookla listing: %w", err)
	}
	files := map[time.Time]map[string]object{}
	for _, c := range doc.Contents {
		m := keyRe.FindStringSubmatch(c.Key)
		if m == nil || c.Size <= 0 {
			continue
		}
		y, _ := strconv.Atoi(m[2])
		q, _ := strconv.Atoi(m[3])
		t := time.Date(y, time.Month(q*3-2), 1, 0, 0, 0, 0, pipeline.Taipei)
		if files[t] == nil {
			files[t] = map[string]object{}
		}
		files[t][m[1]] = object{c.Key, c.Size}
	}
	var quarters []time.Time
	for t, f := range files {
		if len(f) == len(Kinds) {
			quarters = append(quarters, t)
		}
	}
	if len(quarters) == 0 {
		return time.Time{}, nil, errors.New("Ookla 沒有固定和行動網路都齊全的季別")
	}
	sort.Slice(quarters, func(i, j int) bool { return quarters[i].After(quarters[j]) })
	return quarters[0], files[quarters[0]], nil
}

// rangeReader 只下載需要的區段。先載入的區段會被重複使用
type rangeReader struct {
	ctx   context.Context
	fetch *pipeline.Fetcher
	url   string
	segs  []segment
}

type segment struct {
	off int64
	b   []byte
}

func (r *rangeReader) load(off, n int64) error {
	b, err := r.fetch.GetRange(r.ctx, r.url, off, n)
	if err != nil {
		return err
	}
	if int64(len(b)) != n {
		return fmt.Errorf("GET %s: 預期 %d bytes，收到 %d", r.url, n, len(b))
	}
	r.segs = append(r.segs, segment{off, b})
	return nil
}

func (r *rangeReader) ReadAt(p []byte, off int64) (int, error) {
	for _, s := range r.segs {
		if off >= s.off && off < s.off+int64(len(s.b)) {
			n := copy(p, s.b[off-s.off:])
			if n == len(p) {
				return n, nil
			}
			m, err := r.ReadAt(p[n:], off+int64(n))
			return n + m, err
		}
	}
	if err := r.load(off, int64(len(p))); err != nil {
		return 0, err
	}
	return r.ReadAt(p, off)
}

type Tile struct {
	Quadkey string `parquet:"quadkey,optional"`
	Down    int64  `parquet:"avg_d_kbps,optional"`
	Up      int64  `parquet:"avg_u_kbps,optional"`
	Latency int64  `parquet:"avg_lat_ms,optional"`
	Tests   int64  `parquet:"tests,optional"`
	Devices int64  `parquet:"devices,optional"`
}

var columns = map[string]bool{"quadkey": true, "avg_d_kbps": true, "avg_u_kbps": true, "avg_lat_ms": true, "tests": true, "devices": true}

func tileXY(lon, lat float64, z int) (int, int) {
	n := float64(int(1) << z)
	x := int((lon + 180) / 360 * n)
	r := lat * math.Pi / 180
	y := int((1 - math.Log(math.Tan(r)+1/math.Cos(r))/math.Pi) / 2 * n)
	return x, y
}

func quadkey(x, y, z int) string {
	var b strings.Builder
	for i := z; i > 0; i-- {
		d := byte('0')
		m := 1 << (i - 1)
		if x&m != 0 {
			d++
		}
		if y&m != 0 {
			d += 2
		}
		b.WriteByte(d)
	}
	return b.String()
}

// QuadkeyOf 回傳經緯度所在的 zoom 16 圖磚
func QuadkeyOf(lon, lat float64) string {
	x, y := tileXY(lon, lat, zoom)
	return quadkey(x, y, zoom)
}

// Center 回傳圖磚中心的經緯度
func Center(q string) (lon, lat float64, ok bool) {
	x, y := 0, 0
	for _, c := range q {
		if c < '0' || c > '3' {
			return 0, 0, false
		}
		d := int(c - '0')
		x = x<<1 | d&1
		y = y<<1 | d>>1
	}
	n := float64(int(1) << len(q))
	lon = (float64(x)+0.5)/n*360 - 180
	lat = math.Atan(math.Sinh(math.Pi*(1-2*(float64(y)+0.5)/n))) * 180 / math.Pi
	return lon, lat, true
}

// prefixes 是涵蓋臺灣範圍的 zoom 7 圖磚
func prefixes() []string {
	const z = 7
	x0, y1 := tileXY(minLon, minLat, z)
	x1, y0 := tileXY(maxLon, maxLat, z)
	var out []string
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			out = append(out, quadkey(x, y, z))
		}
	}
	return out
}

func inTaiwan(q string, pre []string) (lon, lat float64, ok bool) {
	hit := false
	for _, p := range pre {
		if strings.HasPrefix(q, p) {
			hit = true
			break
		}
	}
	if !hit {
		return 0, 0, false
	}
	lon, lat, ok = Center(q)
	if !ok || lon < minLon || lon > maxLon || lat < minLat || lat > maxLat {
		return 0, 0, false
	}
	return lon, lat, true
}

// ReadTiles 讀出臺灣範圍的圖磚。只下載 quadkey 範圍和臺灣重疊的 row group
func ReadTiles(ctx context.Context, fetch *pipeline.Fetcher, url string, size int64) ([]Tile, error) {
	r := &rangeReader{ctx: ctx, fetch: fetch, url: url}
	tail := min(size, 512<<10)
	if err := r.load(size-tail, tail); err != nil {
		return nil, err
	}
	f, err := parquet.OpenFile(r, size, parquet.SkipPageIndex(true), parquet.SkipBloomFilters(true))
	if err != nil {
		return nil, fmt.Errorf("open parquet: %w", err)
	}
	pre := prefixes()
	var out []Tile
	for i, rg := range f.Metadata().RowGroups {
		lo, hi, known := "", "", false
		for _, c := range rg.Columns {
			if len(c.MetaData.PathInSchema) == 1 && c.MetaData.PathInSchema[0] == "quadkey" && c.MetaData.Statistics.MinValue != nil {
				lo, hi, known = string(c.MetaData.Statistics.MinValue), string(c.MetaData.Statistics.MaxValue), true
			}
		}
		overlap := !known
		for _, p := range pre {
			if known && lo <= p+"4" && hi >= p {
				overlap = true
			}
		}
		if !overlap {
			continue
		}
		for _, c := range rg.Columns {
			if len(c.MetaData.PathInSchema) != 1 || !columns[c.MetaData.PathInSchema[0]] {
				continue
			}
			off := c.MetaData.DataPageOffset
			if d := c.MetaData.DictionaryPageOffset; d > 0 && d < off {
				off = d
			}
			if err := r.load(off, c.MetaData.TotalCompressedSize); err != nil {
				return nil, err
			}
		}
		rd := parquet.NewGenericRowGroupReader[Tile](f.RowGroups()[i])
		buf := make([]Tile, 4096)
		for {
			n, err := rd.Read(buf)
			for _, t := range buf[:n] {
				if _, _, ok := inTaiwan(t.Quadkey, pre); ok && t.Tests > 0 {
					out = append(out, t)
				}
			}
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				rd.Close()
				return nil, fmt.Errorf("read row group %d: %w", i, err)
			}
		}
		rd.Close()
		// 讀完就放掉這個 row group 的區段
		r.segs = r.segs[:1]
	}
	return out, nil
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	base := p.Base
	if base == "" {
		base = DefaultBase
	}
	quarter, files, err := latest(ctx, env, base)
	if err != nil {
		return res, err
	}
	res.ObserveTime(quarter.AddDate(0, 3, -1))
	q := quarter.Format(time.DateOnly)
	var have bool
	if err := env.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM data.network_speed_town WHERE quarter = $1)`, q).Scan(&have); err != nil {
		return res, err
	}
	if have {
		return res, nil
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		CREATE TEMP TABLE ookla_tile (
			kind text, lon float8, lat float8, down bigint, up bigint, latency bigint, tests bigint, devices bigint
		) ON COMMIT DROP`); err != nil {
		return res, err
	}
	pre := prefixes()
	for _, kind := range Kinds {
		obj := files[kind]
		tiles, err := ReadTiles(ctx, env.Fetch, base+"/"+obj.key, obj.size)
		if err != nil {
			return res, fmt.Errorf("%s %s: %w", q, kind, err)
		}
		if len(tiles) == 0 {
			return res, fmt.Errorf("%s %s 沒有臺灣範圍的圖磚", q, kind)
		}
		res.RowsFetched += len(tiles)
		data := make([][]any, 0, len(tiles))
		for _, t := range tiles {
			lon, lat, _ := inTaiwan(t.Quadkey, pre)
			data = append(data, []any{kind, lon, lat, t.Down, t.Up, t.Latency, t.Tests, t.Devices})
		}
		if _, err := pipeline.InsertRows(ctx, tx,
			`INSERT INTO ookla_tile (kind, lon, lat, down, up, latency, tests, devices) VALUES`, data, ``); err != nil {
			return res, fmt.Errorf("insert ookla tiles: %w", err)
		}
	}
	n, err := tx.ExecContext(ctx, `
		INSERT INTO data.network_speed_town (quarter, kind, town_code, tiles, tests, devices, down_mbps, up_mbps, latency_ms)
		SELECT $1, o.kind, t.code, count(*), sum(o.tests), sum(o.devices),
			round(sum(o.down * o.tests)::numeric / sum(o.tests) / 1000, 1),
			round(sum(o.up * o.tests)::numeric / sum(o.tests) / 1000, 1),
			round(sum(o.latency * o.tests)::numeric / sum(o.tests), 1)
		FROM ookla_tile o
		JOIN ref.town t ON ST_Intersects(t.boundary, ST_SetSRID(ST_MakePoint(o.lon, o.lat), 4326))
		GROUP BY o.kind, t.code`, q)
	if err != nil {
		return res, fmt.Errorf("aggregate ookla towns: %w", err)
	}
	inserted, _ := n.RowsAffected()
	res.RowsInserted = int(inserted)
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM data.network_speed_town WHERE quarter < $1::date - make_interval(months => $2)`, q, 3*(keepQuarters-1)); err != nil {
		return res, err
	}
	return res, tx.Commit()
}
