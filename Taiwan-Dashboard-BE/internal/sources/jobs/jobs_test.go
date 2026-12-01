// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package jobs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseMonth(t *testing.T) {
	rows, err := ParseMonth(read(t, "month-2026.csv"))
	if err != nil || len(rows) != 10 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	r := rows[9]
	if r.Month.Format("2006-01-02") != "2026-10-01" || r.Seekers != 63731 || r.Openings != 88755 || r.Ratio == nil || *r.Ratio != 1.39 {
		t.Errorf("last row %+v", r)
	}
	if _, err := ParseMonth([]byte("年度,月份\n2026,01\n")); err == nil {
		t.Error("missing columns must fail")
	}
}

func TestParseYear(t *testing.T) {
	s, err := ParseSeekers(read(t, "seekers-occupation.csv"), "occupation")
	if err != nil || len(s) != 18 {
		t.Fatalf("seekers rows=%d err=%v", len(s), err)
	}
	last := s[len(s)-1]
	if last.Year != 2025 || last.Item != "基層技術工及勞力工及其他" || last.Seekers == nil || *last.Seekers != 137286 || last.Placed == nil || *last.Placed != 29526 {
		t.Errorf("last seekers row %+v", last)
	}
	o, err := ParseOpenings(read(t, "openings-office.csv"), "office")
	if err != nil || len(o) != 30 {
		t.Fatalf("openings rows=%d err=%v", len(o), err)
	}
	for _, r := range o {
		if r.Year == 2025 && r.Item == "臺北市" && (r.Openings == nil || *r.Openings != 146589 || *r.Hired != 49153) {
			t.Errorf("taipei %+v", r)
		}
	}
	if _, err := ParseOpenings(read(t, "openings-office.csv"), "occupation"); err == nil {
		t.Error("wrong item column must fail")
	}
}

func TestRunMonth(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/download/month-2024.csv": "testdata/month-2024.csv",
		"/download/month-2025.csv": "testdata/month-2025.csv",
		"/download/month-2026.csv": "testdata/month-2026.csv",
	})
	meta := strings.ReplaceAll(string(read(t, "dataset.json")), "https://apiservice.mol.gov.tw/OdService", srv.URL)
	metaFile := filepath.Join(t.TempDir(), "dataset.json")
	if err := os.WriteFile(metaFile, []byte(meta), 0o600); err != nil {
		t.Fatal(err)
	}
	srv.Set("/dataset/61116", metaFile)
	env := srv.Env(db, time.Date(2026, 12, 2, 13, 0, 0, 0, pipeline.Taipei))
	p := &MonthPipeline{Base: srv.URL + "/dataset/"}
	ctx := context.Background()

	res, err := p.Run(ctx, env)
	if err != nil {
		t.Fatalf("run %+v, %v", res, err)
	}
	if res.RowsInserted != 12+12+10 {
		t.Errorf("inserted %d", res.RowsInserted)
	}
	if got := res.LastObservedAt.Format("2006-01-02"); got != "2026-10-31" {
		t.Errorf("observed %s", got)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.job_service_month WHERE month = '2025-12-01' AND openings = 74922 AND ratio = 1.26`); n != 1 {
		t.Errorf("december 2025 rows = %d", n)
	}

	srv.Fail("/download/month-2024.csv", 500)
	srv.Fail("/download/month-2025.csv", 500)
	res, err = p.Run(ctx, env)
	if err != nil || res.RowsFetched != 10 {
		t.Fatalf("finished years must not be fetched again %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.job_service_month`); n != 34 {
		t.Errorf("rows after second run = %d", n)
	}
}

func TestRunYear(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/seekers-occupation.csv":  "testdata/seekers-occupation.csv",
		"/seekers-office.csv":      "testdata/seekers-office.csv",
		"/openings-occupation.csv": "testdata/openings-occupation.csv",
		"/openings-office.csv":     "testdata/openings-office.csv",
	})
	env := srv.Env(db, time.Date(2026, 12, 2, 13, 0, 0, 0, pipeline.Taipei))
	p := &YearPipeline{Sources: YearSources{
		OccupationSeekers:  srv.URL + "/seekers-occupation.csv",
		OfficeSeekers:      srv.URL + "/seekers-office.csv",
		OccupationOpenings: srv.URL + "/openings-occupation.csv",
		OfficeOpenings:     srv.URL + "/openings-office.csv",
	}}
	ctx := context.Background()
	res, err := p.Run(ctx, env)
	if err != nil {
		t.Fatalf("run %+v, %v", res, err)
	}
	if res.RowsInserted != 2*9+2*15 {
		t.Errorf("inserted %d", res.RowsInserted)
	}
	if got := res.LastObservedAt.Format("2006-01-02"); got != "2025-12-31" {
		t.Errorf("observed %s", got)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.job_service_year WHERE seekers IS NULL OR openings IS NULL`); n != 0 {
		t.Errorf("rows missing one side = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.job_service_year
		WHERE year = 2025 AND kind = 'office' AND item = '臺北市' AND openings = 146589`); n != 1 {
		t.Errorf("taipei office rows = %d", n)
	}

	srv.Fail("/openings-office.csv", 500)
	if _, err := p.Run(ctx, env); err == nil {
		t.Error("a failing file must fail the run")
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.job_service_year`); n != 48 {
		t.Errorf("a failed run must keep old rows, got %d", n)
	}
}
