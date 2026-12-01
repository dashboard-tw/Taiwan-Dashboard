// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package report_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"dashboard.tw/backend/internal/report"
	"dashboard.tw/backend/internal/testdb"
)

func TestBuild(t *testing.T) {
	database := testdb.New(t)
	testdb.RegisterDatasets(t, database)
	tw := time.FixedZone("Asia/Taipei", 8*3600)
	if _, err := database.Exec(`
		INSERT INTO app.site_visit_daily (day, visits) VALUES ('2026-10-31', 999), ('2026-11-02', 10), ('2026-11-28', 2398);
		INSERT INTO app.users (id, display_name, created_at) VALUES (901, 'a', '2026-10-01'), (902, 'b', '2026-11-05');
		INSERT INTO app.api_key (id, user_id, name, prefix, key_hash)
		VALUES (901, 901, 'k', 'rpt-1', decode(repeat('ab', 32), 'hex'));
		INSERT INTO app.api_usage_daily (api_key_id, day, requests, bytes, rejected)
		VALUES (901, '2026-11-03', 40, 2097152, 1), (901, '2026-12-01', 5, 0, 0);
		INSERT INTO app.api_usage_dataset_daily (day, dataset, requests)
		VALUES ('2026-11-03', 'aqi_obs', 30), ('2026-11-03', '_list', 10)`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`
		UPDATE app.dataset SET source_url = 'https://tdx.transportdata.tw/api' WHERE id = 'aqi_obs';
		INSERT INTO app.pipeline_run (dataset_id, started_at, status)
		VALUES ('aqi_obs', '2026-11-10 08:00+08', 'success'), ('aqi_obs', '2026-11-10 09:00+08', 'failed');
		INSERT INTO app.dashboard (id, slug, name, sort_order) VALUES (9901, 'rpt-rail', '鐵路測試', 1), (9902, 'rpt-none', '無 TDX', 2);
		INSERT INTO app.component (id, slug, name, topic, dataset_ids, chart_types)
		VALUES (9901, 'rpt-tdx', 'TDX 圖', 'aqi', '{aqi_obs}', '{BarChart}'), (9902, 'rpt-other', '其他圖', 'aqi', '{_list}', '{BarChart}');
		INSERT INTO app.dashboard_component (dashboard_id, component_id, position)
		VALUES (9901, 9901, 1), (9901, 9902, 2), (9902, 9902, 1)`); err != nil {
		t.Fatal(err)
	}
	r, err := report.Build(context.Background(), database,
		time.Date(2026, 11, 1, 0, 0, 0, 0, tw), time.Date(2026, 11, 30, 0, 0, 0, 0, tw))
	if err != nil {
		t.Fatal(err)
	}
	if r.Visits != 2408 || r.PeakDay != "2026-11-28" || r.PeakVisits != 2398 {
		t.Errorf("visits = %d, peak %s %d", r.Visits, r.PeakDay, r.PeakVisits)
	}
	if r.Users < 2 || r.NewUsers < 1 {
		t.Errorf("users = %d, new = %d", r.Users, r.NewUsers)
	}
	if r.APIRequests != 40 || r.APIBytes != 2097152 || r.APIRejected != 1 || r.ActiveKeys != 1 {
		t.Errorf("api = %+v", r)
	}
	var rail *report.TDXPage
	for i := range r.TDXPages {
		if r.TDXPages[i].Slug == "rpt-none" {
			t.Error("a dashboard without TDX data is listed")
		}
		if r.TDXPages[i].Slug == "rpt-rail" {
			rail = &r.TDXPages[i]
		}
	}
	if rail == nil || rail.Name != "鐵路測試" || len(rail.Datasets) != 1 {
		t.Errorf("tdx pages = %+v", r.TDXPages)
	}
	if len(r.Pipelines) != 1 || r.Pipelines[0].Runs != 2 || r.Pipelines[0].Success != 1 || r.RunsSince != "2026-11-10" {
		t.Errorf("pipelines = %+v, since %s", r.Pipelines, r.RunsSince)
	}
	var md strings.Builder
	if err := r.Markdown(&md); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"| 瀏覽人次 | 2,408 |", "| 傳輸量 | 2.0 MB |", "資料集清單與說明"} {
		if !strings.Contains(md.String(), want) {
			t.Errorf("markdown lacks %q:\n%s", want, md.String())
		}
	}
}
