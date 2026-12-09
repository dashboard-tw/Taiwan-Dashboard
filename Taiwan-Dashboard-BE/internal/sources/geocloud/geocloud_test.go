// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package geocloud

import (
	"context"
	"net/http"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestRun(t *testing.T) {
	db := testdb.New(t)
	routes := map[string]string{}
	for _, p := range []string{"DipSlope", "RockFall", "DebrisFlowTrack", "DebrisFlowFan", "DebrisFlowDeposition", "HotSpring", "CGPS"} {
		routes["/"+p] = "testdata/" + p + ".json"
	}
	srv := pipelinetest.NewServer(t, routes)
	env := srv.Env(db, time.Date(2026, 12, 10, 7, 0, 0, 0, pipeline.Taipei))
	ctx := context.Background()

	want := map[string]int{"dip_slope": 3, "rock_fall": 3, "debris_terrain": 9, "hot_spring": 2, "cgps_station": 3}
	for _, p := range All(srv.URL + "/") {
		for i := 0; i < 2; i++ {
			res, err := p.Run(ctx, env)
			if err != nil {
				t.Fatalf("%s: %v", p.Info.ID, err)
			}
			if res.RowsInserted != want[p.Info.ID] {
				t.Errorf("%s inserted %d, want %d", p.Info.ID, res.RowsInserted, want[p.Info.ID])
			}
		}
		if n := pipelinetest.Count(t, db, `SELECT count(*) FROM `+p.Table); n != want[p.Info.ID] {
			t.Errorf("%s has %d rows after two runs", p.Table, n)
		}
	}

	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM ref.dip_slope WHERE direction = '東南' AND county_code = '10014'`); n != 2 {
		t.Errorf("東南 dip slopes in 臺東縣 = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM ref.dip_slope WHERE direction = '西南'`); n != 1 {
		t.Error("azimuth 243 should become 西南")
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM ref.rock_fall WHERE county_code = '64000' AND activity NOT LIKE 'A%'`); n != 3 {
		t.Errorf("rock falls in 高雄市 = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM ref.debris_terrain WHERE kind = '扇狀地' AND target IS NULL`); n != 3 {
		t.Errorf("fans = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM ref.hot_spring WHERE name = '磺港' AND county_code = '65000' AND temperature = 45`); n != 1 {
		t.Error("磺港 should be in 新北市")
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM ref.cgps_station WHERE code = 'GS01' AND county_code IS NOT NULL`); n != 1 {
		t.Error("GS01 should have a county")
	}

	srv.Fail("/RockFall", http.StatusInternalServerError)
	rock := All(srv.URL + "/")[1]
	if _, err := rock.Run(ctx, env); err == nil {
		t.Error("failed fetch should fail the run")
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM ref.rock_fall`); n != 3 {
		t.Error("failed run should keep the old rows")
	}
}
