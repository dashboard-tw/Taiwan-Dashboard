// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/screen"
	"dashboard.tw/backend/internal/testdb"
	"dashboard.tw/backend/seed"
)

func TestAirStations(t *testing.T) {
	db := testdb.New(t)
	testdb.RegisterDatasets(t, db)
	bundle, err := component.ParseBundle(seed.MVP)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := component.Import(context.Background(), db, nil, bundle, "test", false); err != nil {
		t.Fatal(err)
	}
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	exec(`
		INSERT INTO ref.aqi_site (site_id, name, county_code) VALUES
			(28, '豐原', '66000'), (30, '大里', '66000'), (31, '忠明', '66000'), (32, '西屯', '66000'), (88, '停機', '66000'), (1, '基隆', '10017');
		INSERT INTO data.aqi_obs_current (site_id, observed_at, aqi, status, pollutant, pm25_ug_m3, pm25_avg_ug_m3, pm10_ug_m3,
			pm10_avg_ug_m3, o3_ppb, o3_8hr_ppb, no2_ppb, so2_ppb, co_ppm, co_8hr_ppm) VALUES
			(28, date_trunc('hour', now()), 48, '良好', NULL, 9, 12, 29, 27, 0, 47, 8, 1.2, 0.28, 0.2),
			(30, date_trunc('hour', now()), 60, '普通', '細懸浮微粒', 13, 15.7, NULL, NULL, NULL, NULL, 13, 0.6, 0.39, 0.3),
			(31, date_trunc('hour', now()), 48, '良好', NULL, 11, 11.4, 21, 23, 45, 49, 10, 0.9, 0.34, 0.3),
			(32, date_trunc('hour', now()), 48, '良好', NULL, 10, 11.5, 18, 24, 45, 47, 7, 1.4, 0.21, 0.2),
			(88, date_trunc('hour', now()), NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL),
			(1, date_trunc('hour', now()), 99, '普通', '臭氧八小時', 1, 1, 1, 1, 1, 1, 1, 1, 1, 1);
		UPDATE app.dataset SET status = 'ok', last_observed_at = date_trunc('hour', now()), last_ingested_at = now() WHERE id = 'aqi_obs'`)
	svc := screen.New(db, &component.Executor{DB: testdb.Reader(t, db)})
	access := &AppAccess{Secret: bytes.Repeat([]byte{7}, 32)}
	r := NewRouter(Deps{DB: fakePinger{}, Screen: svc, AppAccess: access, RatePerMinute: 6000, RateBurst: 1000})

	type body struct {
		Data struct {
			County   string
			Stations []map[string]any
		}
		Meta map[string]any
	}
	const path = "/api/v1/air/stations"
	get := func(county, cache string) body {
		t.Helper()
		w := do(r, path+"?county="+county)
		var b body
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &b) != nil {
			t.Fatalf("%s: %d %s", county, w.Code, w.Body)
		}
		if cc := w.Header().Get("Cache-Control"); cc != cache {
			t.Errorf("%s: Cache-Control = %q, want %q", county, cc, cache)
		}
		return b
	}

	b := get("66000", cachePublic)
	if b.Data.County != "66000" || len(b.Data.Stations) != 5 || b.Meta["stale"] != false || b.Meta["updated_at"] == nil {
		t.Fatalf("body = %+v", b)
	}
	keys := []string{"site_id", "name", "observed_at", "aqi", "status", "pollutant", "pm25", "pm25_avg", "pm10", "pm10_avg",
		"o3", "o3_8hr", "no2", "so2", "co", "co_8hr"}
	var names []string
	byName := map[string]map[string]any{}
	for _, s := range b.Data.Stations {
		name := s["name"].(string)
		names, byName[name] = append(names, name), s
		for _, k := range keys {
			if _, ok := s[k]; !ok {
				t.Errorf("%s has no %s", name, k)
			}
		}
		if len(s) != len(keys) || !strings.HasSuffix(s["observed_at"].(string), "+08:00") {
			t.Errorf("%s = %v", name, s)
		}
	}
	if s := byName["大里"]; s["site_id"] != 30.0 || s["aqi"] != 60.0 || s["pollutant"] != "細懸浮微粒" || s["pm25"] != 13.0 ||
		s["pm25_avg"] != 15.7 || s["no2"] != 13.0 || s["so2"] != 0.6 || s["co"] != 0.39 || s["co_8hr"] != 0.3 ||
		s["pm10"] != nil || s["pm10_avg"] != nil || s["o3"] != nil || s["o3_8hr"] != nil {
		t.Errorf("大里 = %v", s)
	}
	if s := byName["豐原"]; s["o3"] != 0.0 || s["o3_8hr"] != 47.0 || s["pm10"] != 29.0 || s["pm10_avg"] != 27.0 || s["pollutant"] != nil {
		t.Errorf("豐原 = %v", s)
	}

	w := do(r, "/api/v1/components/aqi-by-county/data?county=66000")
	var chart struct {
		Data []struct {
			Data []struct{ X string } `json:"data"`
		}
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &chart) != nil || len(chart.Data) != 1 {
		t.Fatalf("aqi-by-county: %d %s", w.Code, w.Body)
	}
	var want []string
	for _, p := range chart.Data[0].Data {
		want = append(want, p.X)
	}
	if !reflect.DeepEqual(names, want) || names[0] != "大里" || names[4] != "停機" {
		t.Errorf("order = %v, aqi-by-county = %v", names, want)
	}

	if w := do(r, path+"?county=63000"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"stations":[]`) {
		t.Errorf("no stations: %d %s", w.Code, w.Body)
	}
	for _, q := range []string{"", "?county=", "?county=99999", "?county=abc"} {
		if w := do(r, path+q); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "invalid_county") {
			t.Errorf("%q: %d %s", q, w.Code, w.Body)
		}
	}

	token, _ := access.newToken(bytes.Repeat([]byte{1}, 8))
	withToken := func(p, tok string) int {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		if tok != "" {
			req.Header.Set(appTokenHeader, tok)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code
	}
	for tok, code := range map[string]int{token: 200, "": 200, "forged": 401} {
		if got := withToken(path+"?county=66000", tok); got != code {
			t.Errorf("token %q = %d, want %d", tok, got, code)
		}
	}
	if withToken("/api/v1/weather/99999", "") != 400 || withToken("/api/v1/weather/99999", "forged") != 401 {
		t.Error("the token rule should match /weather")
	}

	exec(`UPDATE data.aqi_obs_current SET aqi = 70 WHERE site_id = 32`)
	svc.DatasetUpdated("aqi_obs")
	if b := get("66000", cachePublic); b.Data.Stations[0]["name"] != "西屯" {
		t.Errorf("new data is not visible: %v", b.Data.Stations[0])
	}
	for _, status := range []string{"ok", "error"} {
		exec(`UPDATE app.dataset SET status = '` + status + `', last_observed_at = now() - stale_after - interval '1 hour' WHERE id = 'aqi_obs'`)
		svc.DatasetUpdated("aqi_obs")
		if b := get("66000", cacheStale); b.Meta["stale"] != true || len(b.Data.Stations) != 5 {
			t.Errorf("late data (%s): %v", status, b.Meta)
		}
	}
}
