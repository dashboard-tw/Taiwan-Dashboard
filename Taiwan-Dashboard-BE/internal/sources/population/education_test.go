// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package population

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParseEducationPage(t *testing.T) {
	b, err := os.ReadFile("testdata/education_114.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParseEducationPage(b)
	if err != nil {
		t.Fatal(err)
	}
	if p.TotalPages != 1 || len(p.Rows) != 3 || p.Rows[0].Town != "65000010" || p.Rows[0].Total != 1382 {
		t.Fatalf("page %+v", p)
	}
	if got := p.Rows[0].Levels["研究所"]; got != 123 {
		t.Errorf("研究所 %d", got)
	}
	bad := strings.Replace(string(b), `"edu_age_15up_total": "1382"`, `"edu_age_15up_total": "1383"`, 1)
	if _, err := ParseEducationPage([]byte(bad)); err == nil {
		t.Error("a sum that does not match the total must fail")
	}
}

func TestEducationRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/ris/114": "testdata/education_114.json"})
	env := srv.Env(db, time.Date(2026, 12, 9, 9, 0, 0, 0, pipeline.Taipei))
	p := &EducationPipeline{URL: srv.URL + "/ris/%d?page=%d"}
	res, err := p.Run(context.Background(), env)
	if err != nil || res.RowsFetched != 3 || res.RowsInserted != 2*6 || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if !res.LastObservedAt.Equal(time.Date(2025, 12, 31, 0, 0, 0, 0, pipeline.Taipei)) {
		t.Errorf("observed %v", res.LastObservedAt)
	}
	if n := pipelinetest.Count(t, db, `SELECT sum(people) FROM data.education_town WHERE year = 2025 AND town_code = '65000010'`); n != 1382+1232 {
		t.Errorf("板橋區 15 歲以上 %d", n)
	}
}
