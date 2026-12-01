// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package consumer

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
		"63000": {"臺北市"}, "65000": {"新北市"}, "64000": {"高雄市"}, "66000": {"臺中市"}, "67000": {"臺南市"},
		"10009": {"雲林縣"}, "10014": {"臺東縣"}, "10015": {"花蓮縣"}, "10005": {"苗栗縣"}, "10004": {"新竹縣"},
		"10017": {"基隆市"}, "10002": {"宜蘭縣"}, "10010": {"嘉義縣"}, "10007": {"彰化縣"}, "68000": {"桃園市"}, "10008": {"南投縣"},
	})
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRecallGrade(t *testing.T) {
	for in, want := range map[string]string{"2": "第二級", "第二級 ": "第二級", "第2級": "第二級", "二": "第二級",
		"1": "第一級", "疑似第一級": "疑似第一級", "3": "第三級", "": "", "-": ""} {
		if got := RecallGrade(in); got != want {
			t.Errorf("RecallGrade(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseDrugRecall(t *testing.T) {
	list, err := ParseDrugRecall(read(t, "drug_recall.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 10 {
		t.Fatalf("recalls %d", len(list))
	}
	last := list[len(list)-1]
	if last.Product == "" || last.Holder == "" || last.Reason == "" || last.Grade != "第二級" || last.ID == "" {
		t.Errorf("last %+v", last)
	}
	for _, x := range list {
		if x.Date.Year() < 2000 {
			t.Errorf("date %+v", x)
		}
		for _, s := range []string{x.Reason, x.Product, x.Batch} {
			for _, r := range s {
				if r == '\n' {
					t.Errorf("newline in %q", s)
				}
			}
		}
	}
}

func TestFoodAdDate(t *testing.T) {
	if d, ok := FoodAdDate("11  9 2026 12:00AM"); !ok || d.Format(time.DateOnly) != "2026-11-09" {
		t.Errorf("got %v %v", d, ok)
	}
	for _, s := range []string{"01  1 1911 12:00AM", "", "02 30 2026 12:00AM"} {
		if _, ok := FoodAdDate(s); ok {
			t.Errorf("%q should fail", s)
		}
	}
}

func TestParseFoodAd(t *testing.T) {
	list, err := ParseFoodAd(read(t, "food_ad.zip"), testCounties())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 16 {
		t.Fatalf("ads %d", len(list))
	}
	for _, x := range list {
		if x.Status == "未違規結案" || x.Date.Year() < 2000 {
			t.Errorf("should skip %+v", x)
		}
		if x.County == "" {
			t.Errorf("no county %+v", x)
		}
	}
}

func TestParseInspection(t *testing.T) {
	list, err := ParseInspection(read(t, "inspection.xml"), testCounties())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 16 {
		t.Fatalf("inspections %d", len(list))
	}
	var yes, unknown, county int
	for _, x := range list {
		switch {
		case x.Violation == nil:
			unknown++
		case *x.Violation:
			yes++
		}
		if x.County != "" {
			county++
		}
	}
	if yes != 6 || unknown != 2 || county < 10 {
		t.Errorf("yes %d unknown %d county %d", yes, unknown, county)
	}
	if list[1].County != "10009" {
		t.Errorf("臺灣省雲林縣 -> %q", list[1].County)
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/drug.csv": "testdata/drug_recall.csv",
		"/ad.zip":   "testdata/food_ad.zip",
		"/insp.xml": "testdata/inspection.xml",
	})
	env := srv.Env(db, time.Date(2026, 12, 2, 13, 0, 0, 0, pipeline.Taipei))
	ctx := context.Background()

	drug := &DrugRecallPipeline{URL: srv.URL + "/drug.csv"}
	res, err := drug.Run(ctx, env)
	if err != nil || res.RowsInserted != res.RowsFetched || res.RowsFetched < 10 {
		t.Fatalf("drug %+v, %v", res, err)
	}
	if _, err := drug.Run(ctx, env); err != nil {
		t.Fatal(err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.drug_recall`); n != res.RowsFetched {
		t.Errorf("drug rows %d", n)
	}

	ad := &FoodAdPipeline{URL: srv.URL + "/ad.zip"}
	for range 2 {
		if res, err := ad.Run(ctx, env); err != nil || res.RowsInserted != 16 {
			t.Fatalf("ad %+v, %v", res, err)
		}
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.food_ad_violation WHERE county_code IS NULL`); n != 0 {
		t.Errorf("ads without county %d", n)
	}

	insp := &InspectionPipeline{URL: srv.URL + "/insp.xml"}
	for range 2 {
		if res, err := insp.Run(ctx, env); err != nil || res.RowsInserted != 16 {
			t.Fatalf("inspection %+v, %v", res, err)
		}
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.product_inspection WHERE violation`); n != 6 {
		t.Errorf("violations %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.product_inspection`); n != 16 {
		t.Errorf("inspections %d", n)
	}
}
