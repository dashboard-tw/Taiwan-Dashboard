// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package culture

import (
	"context"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func testCounties() *pipeline.Counties {
	return pipeline.NewCounties(map[string][]string{
		"63000": {"臺北市"}, "64000": {"高雄市"}, "66000": {"臺中市"}, "68000": {"桃園市"},
		"09020": {"金門縣"}, "10008": {"南投縣"}, "10015": {"花蓮縣"}, "65000": {"新北市"}, "10014": {"臺東縣"},
	})
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

const (
	wantShows    = 31
	wantNoCounty = 10
)

var testNow = time.Date(2026, 12, 2, 20, 0, 0, 0, pipeline.Taipei)

func TestParseEvents(t *testing.T) {
	list, err := ParseEvents(read(t, "testdata/events.json"), testCounties(), testNow, testNow.Add(window))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != wantShows {
		t.Fatalf("shows = %d", len(list))
	}
	byUID := map[string][]Event{}
	for _, e := range list {
		byUID[e.UID] = append(byUID[e.UID], e)
		if e.EndsAt.Before(testNow) || !e.StartsAt.Before(testNow.Add(window)) {
			t.Errorf("out of window %+v", e)
		}
		if e.Title == "" || e.Category == "" {
			t.Errorf("empty fields %+v", e)
		}
	}
	if _, ok := byUID["6ad87fa8647ad3bb538f977d"]; ok {
		t.Error("a show that ended must be dropped")
	}
	c := byUID["6a9200cc26b32434f4358086"]
	if len(c) != 1 {
		t.Fatalf("concert %+v", c)
	}
	e := c[0]
	if e.Title != "2026蕾蒂合唱團年度音樂會" || e.Category != "音樂" || e.County != "64000" || e.Venue != "衛武營國家藝術文化中心表演廳" ||
		e.Lat == nil || *e.Lat != 22.624172 || e.Free || e.URL == "" ||
		!e.StartsAt.Equal(time.Date(2026, 12, 2, 19, 30, 0, 0, pipeline.Taipei)) ||
		!e.EndsAt.Equal(time.Date(2026, 12, 2, 21, 10, 0, 0, pipeline.Taipei)) {
		t.Errorf("concert %+v", e)
	}
	free := 0
	for _, e := range list {
		if e.Free {
			free++
		}
	}
	if free < 3 {
		t.Errorf("free shows = %d", free)
	}
	for _, uid := range []string{"6ab0ee97eb4399d01039b1eb", "619e1cadd083a3a56c535538"} {
		for _, e := range byUID[uid] {
			if e.Free {
				t.Errorf("a priced event must not be free %+v", e)
			}
		}
	}
	if !isFree("免費參與 ( 座位有限請儘早報名 )", "") || isFree("全票100元，半票70元。", "") || isFree("認供護持5萬元以上免費住宿", "") {
		t.Error("isFree")
	}
	if _, err := ParseEvents([]byte(`{"a":1}`), testCounties(), testNow, testNow.Add(window)); err == nil {
		t.Error("an object must fail")
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/all": "testdata/events.json"})
	if _, err := db.Exec(`INSERT INTO ref.forecast_town (geocode, county_code, name, geom) VALUES
		('6300100', '63000', '松山區', ST_SetSRID(ST_MakePoint(121.56, 25.05), 4326)),
		('6300500', '63000', '中正區', ST_SetSRID(ST_MakePoint(121.51, 25.03), 4326)),
		('1001701', '10017', '中正區', ST_SetSRID(ST_MakePoint(121.77, 25.14), 4326)),
		('6400200', '64000', '鹽埕區', ST_SetSRID(ST_MakePoint(120.28, 22.62), 4326))`); err != nil {
		t.Fatal(err)
	}
	env := srv.Env(db, testNow)
	p := &Pipeline{URL: srv.URL + "/all"}
	for i := 0; i < 2; i++ {
		res, err := p.Run(context.Background(), env)
		if err != nil || res.RowsInserted != wantShows || len(res.Warnings) != 1 {
			t.Fatalf("run %d: %+v, %v", i, res, err)
		}
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.culture_event`); n != wantShows {
		t.Errorf("rows = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.culture_event WHERE county_code = '63000' AND address LIKE '松山區%'`); n != 3 {
		t.Errorf("shows matched by town = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.culture_event WHERE address LIKE '中正區%' AND county_code IS NOT NULL`); n != 0 {
		t.Errorf("an ambiguous town must not set a county, got %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.culture_event WHERE county_code IS NULL`); n != wantNoCounty {
		t.Errorf("shows without a county = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.culture_event WHERE geom IS NOT NULL`); n == 0 {
		t.Error("no shows with a location")
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.culture_event WHERE is_free`); n < 3 {
		t.Errorf("free shows = %d", n)
	}
}
