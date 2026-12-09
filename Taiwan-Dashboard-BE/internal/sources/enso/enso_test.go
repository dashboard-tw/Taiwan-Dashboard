// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package enso

import (
	"context"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestParse(t *testing.T) {
	rows, err := Parse([]byte(" YR MON  NINO1+2   ANOM   NINO3    ANOM   NINO4    ANOM NINO3.4    ANOM\n" +
		"1982   1   24.28   -0.24   25.84    0.17   28.01   -0.21   26.65    0.08\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].SST != 26.65 || rows[0].Anomaly != 0.08 || rows[0].Month.Format(time.DateOnly) != "1982-01-01" {
		t.Errorf("rows %+v", rows)
	}
	for _, bad := range []string{"", "1982 1 2 3\n", "1982  13   1 1 1 1 1 1 26.6 0.1\n", "1982 1 1 1 1 1 1 1 99 0.1\n"} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("%q must fail", bad)
		}
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{"/sstoi.indices": "testdata/sstoi.indices"})
	env := srv.Env(db, time.Date(2026, 12, 9, 3, 0, 0, 0, pipeline.Taipei))
	p := &Pipeline{URL: srv.URL + "/sstoi.indices"}
	ctx := context.Background()

	res, err := p.Run(ctx, env)
	if err != nil {
		t.Fatal(err)
	}
	if res.RowsFetched != 3 || res.RowsInserted != 3 {
		t.Errorf("fetched %d inserted %d", res.RowsFetched, res.RowsInserted)
	}
	if got := res.LastObservedAt.Format(time.DateOnly); got != "2026-11-30" {
		t.Errorf("observed %s", got)
	}
	var sst, anom float64
	if err := db.QueryRow(`SELECT sst_c, anomaly_c FROM data.enso_month WHERE month = '2026-10-01'`).Scan(&sst, &anom); err != nil {
		t.Fatal(err)
	}
	if sst != 30.01 || anom != 3.25 {
		t.Errorf("2026-10 %v %v", sst, anom)
	}
	if res, err = p.Run(ctx, env); err != nil || res.RowsInserted != 0 {
		t.Errorf("same data must not update rows %+v, %v", res, err)
	}
}
