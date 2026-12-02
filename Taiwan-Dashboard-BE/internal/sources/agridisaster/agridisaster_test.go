// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package agridisaster

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

var testCounties = map[string][]string{
	"10010": {"嘉義縣"}, "67000": {"臺南市"}, "64000": {"高雄市"}, "10002": {"宜蘭縣"},
	"10005": {"苗栗縣"}, "10007": {"彰化縣"}, "10015": {"花蓮縣"},
}

func TestKind(t *testing.T) {
	cases := map[string]string{
		"丹娜絲颱風及0708豪雨": "颱風", "1-2月低溫": "寒害", "0129寒流": "寒害", "0728豪雨": "豪雨",
		"2月霪雨": "豪雨", "4月乾旱(遲發性)": "乾旱", "0304冰雹": "冰雹", "1020強風": "強風",
		"0121地震": "地震", "9-10月高溫": "高溫", "0715龍捲風": "強風", "病蟲害": "其他",
	}
	for in, want := range cases {
		if got := Kind(in); got != want {
			t.Errorf("Kind(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/crop_114.ods")
	if err != nil {
		t.Fatal(err)
	}
	rows, total, unknown, err := Parse(b, pipeline.NewCounties(testCounties))
	if err != nil || len(rows) != 14 || len(unknown) != 0 {
		t.Fatalf("rows=%d unknown=%v err=%v", len(rows), unknown, err)
	}
	if total == nil || *total != 87392 {
		t.Errorf("total %v", total)
	}
	var sum float64
	for _, r := range rows {
		sum += r.ValueK
	}
	if sum != 87392 {
		t.Errorf("sum %v", sum)
	}
	found := false
	for _, r := range rows {
		if r.Disaster == "0121地震" && r.CountyCode == "67000" && r.Crop == "棗" {
			found = r.Kind == "地震" && r.ValueK == 67764 && r.AreaHa == 109.56 && r.Month != nil && *r.Month == 1
		}
		if r.Crop == "芒果" && r.CountyCode != "10015" {
			t.Errorf("county should carry over to the next sheet: %+v", r)
		}
	}
	if !found {
		t.Error("no 0121地震 臺南市 棗 row")
	}

	delete(testCounties, "64000")
	defer func() { testCounties["64000"] = []string{"高雄市"} }()
	rows, _, unknown, err = Parse(b, pipeline.NewCounties(testCounties))
	if err != nil || len(rows) != 13 || len(unknown) != 1 || unknown[0] != "高雄市" {
		t.Errorf("unknown county: rows=%d unknown=%v err=%v", len(rows), unknown, err)
	}
	if _, _, _, err := Parse([]byte("not a zip"), pipeline.NewCounties(testCounties)); err == nil {
		t.Error("non-ODS accepted")
	}
}

func TestParseIndex(t *testing.T) {
	b, err := os.ReadFile("testdata/index.json")
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseIndex(b)
	if err != nil || len(list) != 1 || list[0].Year != 2025 || list[0].FileID != "1573_15_114" {
		t.Fatalf("%+v %v", list, err)
	}
	evil := `[{"finalized_file_name":"a.ods","finalized_file_url":"https://example.com/x?id=1","year":"114"}]`
	if list, _ := ParseIndex([]byte(evil)); len(list) != 0 {
		t.Errorf("other host accepted: %+v", list)
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/index": "testdata/index.json", "/file": "testdata/crop_114.ods"})
	ctx := context.Background()
	env := srv.Env(db, time.Date(2026, 12, 2, 23, 29, 0, 0, pipeline.Taipei))
	p := &Pipeline{IndexURL: srv.URL + "/index", FileURL: srv.URL + "/file"}
	res, err := p.Run(ctx, env)
	if err != nil || res.RowsInserted != 14 || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2025, 12, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if res, err := p.Run(ctx, env); err != nil || res.RowsInserted != 0 {
		t.Errorf("second run %+v, %v", res, err)
	}
	if _, err := db.Exec(`INSERT INTO data.agri_disaster_crop (year, disaster, kind, county_code, crop, area_ha, loss_area_ha, tons, value_k)
		VALUES (2025, '舊資料', '其他', '10010', '棗', 1, 1, 1, 1), (2024, '0129寒流', '寒害', '10002', '梨', 41, 14, 1, 2335)`); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Run(ctx, env); err != nil {
		t.Fatal(err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.agri_disaster_crop WHERE year = 2025`); n != 14 {
		t.Errorf("2025 rows after prune = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.agri_disaster_crop WHERE year = 2024`); n != 1 {
		t.Errorf("other years should stay, got %d", n)
	}

	srv.Fail("/file", http.StatusInternalServerError)
	if _, err := p.Run(ctx, env); err == nil {
		t.Error("failed download should fail the run")
	}

	checkQueries(t, ctx, db)
}
