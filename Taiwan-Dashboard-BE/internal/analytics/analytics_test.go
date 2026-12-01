// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package analytics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dashboard.tw/backend/internal/testdb"
)

func fakeGA(t *testing.T, rows string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		f, _ := json.Marshal(req["dimensionFilter"])
		if !strings.Contains(string(f), "(admin|test)") {
			t.Errorf("filter = %s", f)
		}
		_, _ = w.Write([]byte(`{"rows":` + rows + `}`))
	}))
	t.Cleanup(srv.Close)
	return &Client{Property: "1", http: srv.Client(), endpoint: srv.URL}
}

func TestDailyViews(t *testing.T) {
	c := fakeGA(t, `[{"dimensionValues":[{"value":"20261128"}],"metricValues":[{"value":"5719"}]},{"dimensionValues":[{"value":"bad"}],"metricValues":[{"value":"1"}]}]`)
	v, err := c.DailyViews(context.Background(), Start, Start.AddDate(0, 0, 8))
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 1 || v["2026-11-28"] != 5719 {
		t.Errorf("views = %v", v)
	}
}

func TestNewWithoutSettings(t *testing.T) {
	if c, err := New(context.Background(), "", ""); c != nil || err != nil {
		t.Errorf("New = %v, %v", c, err)
	}
}

func TestSync(t *testing.T) {
	database := testdb.New(t)
	if _, err := database.Exec(`
		INSERT INTO app.site_visit_daily (day, visits) VALUES ('2026-11-21', 50), ('2026-11-28', 2398), ('2026-11-30', 7)`); err != nil {
		t.Fatal(err)
	}
	c := fakeGA(t, `[{"dimensionValues":[{"value":"20261128"}],"metricValues":[{"value":"5719"}]},{"dimensionValues":[{"value":"20261129"}],"metricValues":[{"value":"1212"}]},{"dimensionValues":[{"value":"20261130"}],"metricValues":[{"value":"1093"}]}]`)
	now := time.Date(2026, 11, 30, 3, 0, 0, 0, taipei)
	n, err := Sync(context.Background(), database, c, now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("wrote %d days, want 2", n)
	}
	got := map[string]int64{}
	rows, err := database.Query(`SELECT day::text, visits FROM app.site_visit_daily WHERE day >= '2026-11-21'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var d string
		var v int64
		if err := rows.Scan(&d, &v); err != nil {
			t.Fatal(err)
		}
		got[d] = v
	}
	want := map[string]int64{"2026-11-21": 50, "2026-11-28": 5719, "2026-11-29": 1212, "2026-11-30": 7}
	for d, v := range want {
		if got[d] != v {
			t.Errorf("%s = %d, want %d (all %v)", d, got[d], v, got)
		}
	}
}
