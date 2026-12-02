// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/screen"
	"dashboard.tw/backend/internal/testdb"
)

func placesRouter(t *testing.T) http.Handler {
	t.Helper()
	db := testdb.New(t)
	testdb.RegisterDatasets(t, db)
	if _, err := db.Exec(`
		INSERT INTO data.public_toilet (number, name, county_code, type, place_type, grade, diaper, lat, lng, address) VALUES
			('A1', '信義公園A男', '63000', '男廁所', '公園', '特優級', false, 25.03301, 121.56501, '臺北市信義區'),
			('A2', '信義公園A女', '63000', '女廁所', '公園', '特優級', true, 25.03302, 121.56502, '臺北市信義區'),
			('A3', '信義公園B無障礙', '63000', '無障礙廁所', '公園', '特優級', false, 25.03303, 121.56503, '臺北市信義區'),
			('B1', '高雄車站男', '64000', '男廁所', '交通', '優等級', false, 22.6394, 120.3024, NULL),
			('C1', '中央公園(東側)(女)', '64000', '女廁所', '公園', '優等級', false, 22.62, 120.30, NULL);
		INSERT INTO data.osm_place (osm_id, category, name, brand, opening_hours, lat, lng) VALUES
			('n1', 'cafe', '路易莎咖啡 信義店', '路易莎咖啡', 'Mo-Su 07:00-21:00', 25.034, 121.566),
			('n2', 'cafe', '星巴克 高雄店', '星巴克', NULL, 22.64, 120.30),
			('n3', 'convenience', '7-ELEVEN', '7-Eleven', '24/7', 25.0331, 121.5651);
		INSERT INTO data.aed (aed_id, place, county_code, town, address, category, spot, lat, lng) VALUES
			('X1', '市政府', '63000', '信義區', '市府路1號', '公眾場所', '一樓大廳', 25.0375, 121.5637)`); err != nil {
		t.Fatal(err)
	}
	svc := screen.New(db, &component.Executor{DB: testdb.Reader(t, db)})
	return NewRouter(Deps{DB: fakePinger{}, Screen: svc, RatePerMinute: 6000, RateBurst: 1000})
}

func post(r http.Handler, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestPlaces(t *testing.T) {
	r := placesRouter(t)

	w := do(r, "/api/v1/places")
	if w.Code != http.StatusOK {
		t.Fatalf("categories: %d %s", w.Code, w.Body)
	}
	var cats struct {
		Data []struct {
			ID    string `json:"id"`
			Count int    `json:"count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &cats); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, c := range cats.Data {
		counts[c.ID] = c.Count
	}
	if len(cats.Data) != len(screen.PlaceCategories) || counts["toilet"] != 3 || counts["cafe"] != 2 || counts["aed"] != 1 {
		t.Fatalf("counts = %v", counts)
	}
	if cc := w.Header().Get("Cache-Control"); cc != cachePublic {
		t.Errorf("Cache-Control = %q", cc)
	}
	if cc := do(r, "/api/v1/places/toilet?v=3").Header().Get("Cache-Control"); cc != cachePlaces {
		t.Errorf("points Cache-Control = %q", cc)
	}
	if cc := do(r, "/api/v1/places/hotel").Header().Get("Cache-Control"); cc != cachePublic {
		t.Errorf("empty points Cache-Control = %q", cc)
	}

	// 每個分類的清單與詳細資料查詢都要能執行
	for _, c := range screen.PlaceCategories {
		if w := do(r, "/api/v1/places/"+c.ID); w.Code != http.StatusOK {
			t.Errorf("%s points: %d %s", c.ID, w.Code, w.Body)
		}
		if w := do(r, "/api/v1/places/"+c.ID+"/none"); w.Code != http.StatusNotFound {
			t.Errorf("%s detail: %d %s", c.ID, w.Code, w.Body)
		}
	}

	w = do(r, "/api/v1/places/toilet/A2")
	if w.Code != http.StatusOK {
		t.Fatalf("toilet detail: %d %s", w.Code, w.Body)
	}
	for _, want := range []string{`"name":"信義公園"`, `男廁所 1 間、女廁所 1 間、無障礙廁所 1 間`, `"尿布台","有"`, `"address":"臺北市信義區"`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("toilet detail missing %s: %s", want, w.Body)
		}
	}
	if w := do(r, "/api/v1/places/toilet/C1"); !strings.Contains(w.Body.String(), `"name":"中央公園(東側)"`) {
		t.Errorf("toilet name with parentheses: %s", w.Body)
	}
	w = do(r, "/api/v1/places/cafe/n1")
	if !strings.Contains(w.Body.String(), `"營業時間","Mo-Su 07:00-21:00"`) || !strings.Contains(w.Body.String(), `"source":"OpenStreetMap 貢獻者"`) {
		t.Errorf("cafe detail: %s", w.Body)
	}

	w = post(r, "/api/v1/places/nearby", `{"lat":25.033,"lon":121.565,"categories":["toilet","cafe","convenience"]}`)
	if w.Code != http.StatusOK {
		t.Fatalf("nearby: %d %s", w.Code, w.Body)
	}
	var near struct {
		Data []struct {
			Category string `json:"category"`
			Name     string `json:"name"`
			Distance int    `json:"distance"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &near); err != nil {
		t.Fatal(err)
	}
	if len(near.Data) != 6 || near.Data[0].Category != "toilet" || near.Data[0].Name != "信義公園" {
		t.Fatalf("nearby = %+v", near.Data)
	}
	for i := 1; i < len(near.Data); i++ {
		if near.Data[i].Distance < near.Data[i-1].Distance {
			t.Fatalf("nearby not sorted: %+v", near.Data)
		}
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("nearby Cache-Control = %q", w.Header().Get("Cache-Control"))
	}

	w = post(r, "/api/v1/places/nearby", `{"lat":25.033,"lon":121.565,"categories":["cafe"],"q":"星巴克"}`)
	if !strings.Contains(w.Body.String(), "星巴克 高雄店") || strings.Contains(w.Body.String(), "路易莎") {
		t.Errorf("search: %s", w.Body)
	}
	w = post(r, "/api/v1/places/nearby", `{"lat":25.033,"lon":121.565,"categories":["convenience"],"q":"7-eleven"}`)
	if !strings.Contains(w.Body.String(), "7-ELEVEN") {
		t.Errorf("search by brand: %s", w.Body)
	}

	for path, body := range map[string]string{
		"/api/v1/places/nearby": `{"lat":35,"lon":139,"categories":["cafe"]}`,
	} {
		if w := post(r, path, body); w.Code != http.StatusBadRequest {
			t.Errorf("%s %s: %d", path, body, w.Code)
		}
	}
	if w := post(r, "/api/v1/places/nearby", `{"lat":25,"lon":121.5,"categories":["nope"]}`); w.Code != http.StatusNotFound {
		t.Errorf("unknown category: %d", w.Code)
	}
	if w := post(r, "/api/v1/places/nearby", `{"lat":25,"lon":121.5,"categories":[]}`); w.Code != http.StatusBadRequest {
		t.Errorf("no category: %d", w.Code)
	}
	if w := do(r, "/api/v1/places/nope"); w.Code != http.StatusNotFound {
		t.Errorf("unknown points: %d", w.Code)
	}
}
