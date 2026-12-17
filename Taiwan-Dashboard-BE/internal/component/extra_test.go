// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package component_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"testing"
	"time"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/testdb"
	"dashboard.tw/backend/seed"
)

type extraPoint struct {
	X     string         `json:"x"`
	Y     *float64       `json:"y"`
	Extra map[string]any `json:"extra"`
}

func seedPoints(t *testing.T, db *sql.DB, cat *component.Catalog, slug string) []extraPoint {
	t.Helper()
	c := cat.Components[slug]
	if c == nil {
		t.Fatalf("%s not in catalog", slug)
	}
	exec := &component.Executor{DB: testdb.Reader(t, db)}
	q := c.Queries["national"]
	rows, err := exec.Query(context.Background(), q.Chart, component.Params{})
	if err != nil {
		t.Fatalf("%s: %v", slug, err)
	}
	ch, err := component.Build(q.Shape, rows)
	if err != nil {
		t.Fatalf("%s: %v", slug, err)
	}
	b, _ := json.Marshal(ch)
	var out struct {
		Data []struct {
			Data []extraPoint `json:"data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &out); err != nil || len(out.Data) != 1 {
		t.Fatalf("%s: %s", slug, b)
	}
	return out.Data[0].Data
}

func TestSeedExtraFields(t *testing.T) {
	db := testdb.New(t)
	ctx := context.Background()
	testdb.RegisterDatasets(t, db)
	bundle, err := component.ParseBundle(seed.MVP)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := component.Import(ctx, db, nil, bundle, "test", false); err != nil {
		t.Fatal(err)
	}
	today := time.Now().In(time.FixedZone("Asia/Taipei", 8*3600)).Format(time.DateOnly)
	for _, q := range []string{
		`INSERT INTO data.econ_month (series, month, value) VALUES
			('signal_score', '2026-01-01', 40), ('signal_score', '2026-02-01', 38), ('signal_score', '2026-03-01', 37),
			('signal_score', '2026-04-01', 32), ('signal_score', '2026-05-01', 31), ('signal_score', '2026-06-01', 23),
			('signal_score', '2026-07-01', 22), ('signal_score', '2026-08-01', 17), ('signal_score', '2026-09-01', 16),
			('cpi_yoy:總指數', '2026-08-01', 1.5), ('cpi_yoy:總指數', '2026-09-01', 1.8),
			('unemployment:總計', '2026-09-01', 3.4)`,
		`INSERT INTO data.fuel_price (product, effective_at, price) VALUES
			('92無鉛汽油', now() - interval '21 days', 30.9), ('92無鉛汽油', now() - interval '14 days', 31.2),
			('92無鉛汽油', now() - interval '7 days', 31.2), ('95無鉛汽油', now() - interval '7 days', 32.7)`,
		`INSERT INTO data.farm_price_daily (trade_date, category, crop, avg_price, volume, markets) VALUES
			('2026-12-15', 'vegetable', '甘藍', 20, 1000, 1), ('2026-12-15', 'fruit', '香蕉', 30, 2000, 1),
			('2026-12-16', 'vegetable', '甘藍', 22, 1500, 1), ('2026-12-16', 'fruit', '香蕉', 28, 2000, 1)`,
		`INSERT INTO data.poultry_price (day, egg_farm, broiler_large) VALUES
			('2026-12-15', 30, 33), ('2026-12-16', 31, NULL)`,
		`INSERT INTO data.hog_trade (day, market, head, price) VALUES
			('2026-12-15', '甲', 100, 80), ('2026-12-16', '甲', 120, 82)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO data.crude_oil_price (day, benchmark, usd_per_barrel) VALUES
		($1::date - 1, 'brent', 90.16), ($1::date, 'brent', 84.04),
		($1::date - 1, 'wti', 70.00), ($1::date, 'wti', 71.25), ($1::date, 'dubai', 80.00)`, today); err != nil {
		t.Fatal(err)
	}
	cat, err := component.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	thresholds := func(score float64) string {
		switch {
		case score >= 38:
			return "red"
		case score >= 32:
			return "yellow_red"
		case score >= 23:
			return "green"
		case score >= 17:
			return "yellow_blue"
		}
		return "blue"
	}
	signals := seedPoints(t, db, cat, "business-signal-list")
	if len(signals) != 9 {
		t.Fatalf("business-signal-list: %d rows", len(signals))
	}
	for _, p := range signals {
		score, ok := p.Extra["score"].(float64)
		period, _ := p.Extra["period"].(string)
		if !ok || len(period) != 7 || p.Extra["light"] != thresholds(score) {
			t.Errorf("business-signal-list row %q: extra %v", p.X, p.Extra)
		}
	}
	if signals[0].Extra["period"] != "2026-09" || signals[0].Extra["light"] != "blue" || signals[8].Extra["light"] != "red" {
		t.Errorf("business-signal-list order or lights: %v … %v", signals[0].Extra, signals[8].Extra)
	}

	econ := seedPoints(t, db, cat, "econ-summary")
	if len(econ) != 3 || econ[0].Extra["light"] != "blue" || econ[0].Extra["previous"] != 17.0 ||
		econ[0].Extra["previous_at"] != "2026-08" || econ[1].Extra["light"] != nil ||
		econ[1].Extra["previous"] != 1.5 || econ[2].Extra["previous"] != nil {
		t.Errorf("econ-summary: %+v", econ)
	}

	crude := seedPoints(t, db, cat, "crude-oil-now")
	if len(crude) != 3 || crude[0].X != "布蘭特" || crude[1].X != "西德州" || crude[2].X != "杜拜" {
		t.Fatalf("crude-oil-now: %+v", crude)
	}
	for _, p := range crude[:2] {
		prev, ok1 := p.Extra["previous"].(float64)
		change, ok2 := p.Extra["change"].(float64)
		if !ok1 || !ok2 || math.Abs(prev+change-*p.Y) > 1e-9 || p.Extra["previous_at"] == nil {
			t.Errorf("crude-oil-now %s: y %v extra %v", p.X, *p.Y, p.Extra)
		}
	}
	if crude[0].Extra["change"] != -6.12 || crude[2].Extra != nil {
		t.Errorf("crude-oil-now: brent %v, dubai %v", crude[0].Extra, crude[2].Extra)
	}

	fuel := seedPoints(t, db, cat, "fuel-price-now")
	if len(fuel) != 2 || fuel[0].Extra["previous"] != 30.9 || fuel[1].Extra != nil {
		t.Errorf("fuel-price-now: %+v", fuel)
	}

	farm := seedPoints(t, db, cat, "farm-summary")
	if len(farm) != 4 || *farm[0].Y != 22 || farm[0].Extra["previous"] != 20.0 ||
		farm[0].Extra["previous_at"] != "2026-12-15" || farm[2].Extra["change_sense"] != "neutral" {
		t.Errorf("farm-summary: %+v", farm)
	}

	live := seedPoints(t, db, cat, "livestock-summary")
	if len(live) != 4 || live[0].Extra["previous"] != 30.0 || live[0].Extra["previous_at"] != "2026-12-15" ||
		*live[1].Y != 33 || live[1].Extra["previous"] != nil ||
		live[2].Extra["previous"] != 80.0 || live[3].Extra["previous"] != 100.0 || live[3].Extra["change_sense"] != "neutral" {
		t.Errorf("livestock-summary: %+v", live)
	}

	for slug, c := range cat.Components {
		if c.ChangeSense != "" && !component.ChangeSenses[c.ChangeSense] {
			t.Errorf("%s: change_sense %q", slug, c.ChangeSense)
		}
	}
	if cat.Components["econ-summary"].ChangeSense != "up_bad" || len(cat.Components["business-signal-list"].Levels) == 0 {
		t.Error("meta fields not loaded into the catalog")
	}
	if cat.Components["aqi-by-county"].ChangeSense != "" || cat.Components["aqi-by-county"].Levels != nil {
		t.Error("components without meta must stay empty")
	}
}
