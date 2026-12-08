// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package ookla

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/parquet-go/parquet-go"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

type fileRow struct {
	Quadkey string `parquet:"quadkey,optional"`
	Tile    string `parquet:"tile,optional"`
	Down    int64  `parquet:"avg_d_kbps,optional"`
	Up      int64  `parquet:"avg_u_kbps,optional"`
	Latency int64  `parquet:"avg_lat_ms,optional"`
	Tests   int64  `parquet:"tests,optional"`
	Devices int64  `parquet:"devices,optional"`
}

type point struct {
	lon, lat          float64
	down, tests, devs int64
}

func writeParquet(t *testing.T, path string, pts []point) int64 {
	t.Helper()
	rows := make([]fileRow, 0, len(pts))
	for _, p := range pts {
		rows = append(rows, fileRow{Quadkey: QuadkeyOf(p.lon, p.lat), Tile: "POLYGON(...)", Down: p.down, Up: p.down / 10, Latency: 10, Tests: p.tests, Devices: p.devs})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Quadkey < rows[j].Quadkey })
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := parquet.NewGenericWriter[fileRow](f, parquet.MaxRowsPerRowGroup(2))
	if _, err := w.Write(rows); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	st, _ := f.Stat()
	f.Close()
	return st.Size()
}

func TestQuadkey(t *testing.T) {
	q := QuadkeyOf(121.5654, 25.0330)
	if len(q) != 16 {
		t.Fatalf("quadkey %s", q)
	}
	lon, lat, ok := Center(q)
	if !ok || lon < 121.56 || lon > 121.571 || lat < 25.028 || lat > 25.038 {
		t.Errorf("center %v %v", lon, lat)
	}
	if _, _, ok := Center("12x"); ok {
		t.Error("bad quadkey must fail")
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	dir := t.TempDir()
	fixed := filepath.Join(dir, "fixed.parquet")
	mobile := filepath.Join(dir, "mobile.parquet")
	fixedSize := writeParquet(t, fixed, []point{
		{121.5578, 25.0548, 100000, 1, 1},
		{121.5650, 25.0560, 200000, 3, 2},
		{121.4590, 25.0110, 50000, 2, 2},
		{119.3000, 26.0800, 90000, 5, 5},
		{139.7000, 35.7000, 300000, 9, 9},
		{-73.9800, 40.7500, 300000, 9, 9},
	})
	mobileSize := writeParquet(t, mobile, []point{{121.4590, 25.0110, 40000, 4, 3}})
	key := func(kind string, q int) string {
		return fmt.Sprintf("parquet/performance/type=%s/year=2026/quarter=%d/2026_performance_%s_tiles.parquet", kind, q, kind)
	}
	listing := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult><IsTruncated>false</IsTruncated>
<Contents><Key>parquet/performance/type=fixed/year=2026/quarter=3/</Key><Size>0</Size></Contents>
<Contents><Key>%s</Key><Size>%d</Size></Contents>
<Contents><Key>%s</Key><Size>%d</Size></Contents>
<Contents><Key>%s</Key><Size>%d</Size></Contents>
</ListBucketResult>`, key("fixed", 3), fixedSize, key("mobile", 3), mobileSize, key("fixed", 4), fixedSize)
	list := filepath.Join(dir, "list.xml")
	if err := os.WriteFile(list, []byte(listing), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := pipelinetest.NewServer(t, map[string]string{
		"/":                    list,
		"/" + key("fixed", 3):  fixed,
		"/" + key("mobile", 3): mobile,
	})
	env := srv.Env(db, time.Date(2026, 12, 9, 3, 0, 0, 0, pipeline.Taipei))
	p := &Pipeline{Base: srv.URL}
	ctx := context.Background()

	res, err := p.Run(ctx, env)
	if err != nil {
		t.Fatalf("run %+v, %v", res, err)
	}
	if res.RowsFetched != 5 || res.RowsInserted != 3 {
		t.Errorf("fetched %d inserted %d", res.RowsFetched, res.RowsInserted)
	}
	if got := res.LastObservedAt.Format(time.DateOnly); got != "2026-09-30" {
		t.Errorf("observed %s", got)
	}
	var down float64
	var tiles, tests int
	if err := db.QueryRow(`SELECT down_mbps, tiles, tests FROM data.network_speed_town
		WHERE quarter = '2026-07-01' AND kind = 'fixed' AND town_code = '63000010'`).Scan(&down, &tiles, &tests); err != nil {
		t.Fatal(err)
	}
	if down != 175 || tiles != 2 || tests != 4 {
		t.Errorf("松山區 down %v tiles %d tests %d", down, tiles, tests)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.network_speed_town WHERE kind = 'mobile'`); n != 1 {
		t.Errorf("mobile towns %d", n)
	}

	srv.Fail("/"+key("fixed", 3), 500)
	if res, err = p.Run(ctx, env); err != nil || res.RowsFetched != 0 {
		t.Fatalf("stored quarter must not be fetched again %+v, %v", res, err)
	}
}
