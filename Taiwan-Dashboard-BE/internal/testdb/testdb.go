// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package testdb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver

	"dashboard.tw/backend/internal/sources/osm"
	"dashboard.tw/backend/migrations"
)

func NewEmpty(t *testing.T) *sql.DB {
	t.Helper()
	return create(t, "")
}

// New 回傳已經跑完所有 migration 的資料庫，從範本複製
func New(t *testing.T) *sql.DB {
	t.Helper()
	return create(t, template(t))
}

func create(t *testing.T, from string) *sql.DB {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })

	name := fmt.Sprintf("dtw_test_%d_%s", time.Now().Unix(), randomSuffix(t))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	dropStale(ctx, admin, time.Now().Add(-staleAfter))
	ensureReaderRole(t, ctx, admin)
	stmt := `CREATE DATABASE "` + name + `"`
	if from != "" {
		stmt += ` TEMPLATE "` + from + `"`
	}
	for i := 0; ; i++ {
		_, err = admin.ExecContext(ctx, stmt)
		if err == nil || i == 20 || !strings.Contains(err.Error(), "is being accessed by other users") {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("create test database: %v", err)
	}

	db, err := sql.Open("pgx", withDatabase(t, base, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, `DROP DATABASE IF EXISTS "`+name+`" WITH (FORCE)`); err != nil {
			t.Logf("drop test database %s: %v", name, err)
		}
	})
	return db
}

var (
	templateOnce sync.Once
	templateName string
	templateErr  error
)

// template 回傳跑完 migration 的範本資料庫名稱。migration 內容沒變就沿用，不同套件的測試共用同一個
func template(t *testing.T) string {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	templateOnce.Do(func() { templateName, templateErr = buildTemplate(base) })
	if templateErr != nil {
		t.Fatalf("prepare template database: %v", templateErr)
	}
	return templateName
}

func buildTemplate(base string) (string, error) {
	name := "dtw_tmpl_" + migrations.Fingerprint()[:16]
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	admin, err := sql.Open("pgx", base)
	if err != nil {
		return "", err
	}
	defer admin.Close()
	conn, err := admin.Conn(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock(hashtext('dtw_test_template'))`); err != nil {
		return "", err
	}
	defer conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock(hashtext('dtw_test_template'))`)

	var exists bool
	if err := conn.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
		return "", err
	}
	if !exists {
		if _, err := conn.ExecContext(ctx, `
			DO $$
			BEGIN
				IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '`+ReaderRole+`') THEN
					CREATE ROLE `+ReaderRole+` NOLOGIN;
				END IF;
			EXCEPTION WHEN duplicate_object OR unique_violation THEN
				NULL;
			END
			$$`); err != nil {
			return "", err
		}
		building := name + "_building"
		if _, err := conn.ExecContext(ctx, `DROP DATABASE IF EXISTS "`+building+`" WITH (FORCE)`); err != nil {
			return "", err
		}
		if _, err := conn.ExecContext(ctx, `CREATE DATABASE "`+building+`"`); err != nil {
			return "", err
		}
		db, err := sql.Open("pgx", withDatabaseURL(base, building))
		if err != nil {
			return "", err
		}
		_, err = migrations.Up(ctx, db)
		db.Close()
		if err != nil {
			return "", fmt.Errorf("migrate: %w", err)
		}
		if _, err := conn.ExecContext(ctx, `ALTER DATABASE "`+building+`" RENAME TO "`+name+`"`); err != nil {
			return "", err
		}
	}

	rows, err := conn.QueryContext(ctx, `
		SELECT d.datname FROM pg_database d
		 WHERE d.datname LIKE 'dtw\_tmpl\_%' AND d.datname <> $1
		   AND NOT EXISTS (SELECT 1 FROM pg_stat_activity a WHERE a.datname = d.datname)`, name)
	if err == nil {
		var old []string
		for rows.Next() {
			var n string
			if rows.Scan(&n) == nil {
				old = append(old, n)
			}
		}
		rows.Close()
		for _, n := range old {
			_, _ = conn.ExecContext(ctx, `DROP DATABASE IF EXISTS "`+n+`"`)
		}
	}
	return name, nil
}

const ReaderRole = "dashboard_reader"

func ensureReaderRole(t *testing.T, ctx context.Context, admin *sql.DB) {
	t.Helper()
	_, err := admin.ExecContext(ctx, `
		DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '`+ReaderRole+`') THEN
				CREATE ROLE `+ReaderRole+` NOLOGIN;
			END IF;
		EXCEPTION WHEN duplicate_object OR unique_violation THEN
			NULL;
		END
		$$`)
	if err != nil {
		t.Fatalf("create %s role: %v", ReaderRole, err)
	}
}

func Reader(t *testing.T, db *sql.DB) *sql.DB {
	t.Helper()
	u, err := url.Parse(URL(t, db))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("role", ReaderRole)
	u.RawQuery = q.Encode()
	r, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

const AppRole = "dashboard_test_app"

func App(t *testing.T, db *sql.DB) *sql.DB {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, `
		DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '`+AppRole+`') THEN
				CREATE ROLE `+AppRole+` NOLOGIN NOSUPERUSER NOBYPASSRLS;
			END IF;
		EXCEPTION WHEN duplicate_object OR unique_violation THEN
			NULL;
		END
		$$`); err != nil {
		t.Fatalf("create %s role: %v", AppRole, err)
	}
	if _, err := db.ExecContext(ctx, `
		DO $$
		BEGIN
			GRANT `+ReaderRole+` TO `+AppRole+`;
		EXCEPTION WHEN OTHERS THEN
			IF NOT pg_has_role('`+AppRole+`', '`+ReaderRole+`', 'MEMBER') THEN RAISE; END IF;
		END
		$$`); err != nil {
		t.Fatalf("grant %s to %s: %v", ReaderRole, AppRole, err)
	}
	if _, err := db.ExecContext(ctx, `
		GRANT USAGE ON SCHEMA app, ref, data TO `+AppRole+`;
		GRANT ALL ON ALL TABLES IN SCHEMA app, ref, data TO `+AppRole+`;
		GRANT ALL ON ALL SEQUENCES IN SCHEMA app, ref, data TO `+AppRole); err != nil {
		t.Fatalf("grant privileges to %s: %v", AppRole, err)
	}
	u, err := url.Parse(URL(t, db))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("role", AppRole)
	u.RawQuery = q.Encode()
	a, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	return a
}

var Datasets = []string{"aqi_obs", "reservoir_obs", "reservoir_ref", "river_station", "river_level", "water_outage", "water_outage_taipei", "power_outage", "earthquake", "earthquake_local", "typhoon_track", "typhoon_warning", "weather_warning", "rain_obs", "radar_image", "satellite_image", "radar_layer", "cloud_layer", "power_gen", "power_supply_daily", "power_supply_forecast",
	"uv_obs", "aqi_forecast", "power_region", "power_load", "power_peak_daily", "weather_obs", "county_forecast", "wind_layer",
	"disaster_alert", "work_closure", "freeway_section", "freeway_traffic", "fuel_price",
	"medical_facility", "ltc_facility", "shelter", "shelter_report",
	"population_year", "traffic_accident", "tourism_attraction", "tourism_hotel",
	"river_quality", "renewable_month", "school",
	"rail_alert", "tra_station", "tra_live", "bike_station", "bike_availability",
	"vital_month", "childcare_center", "power_sales", "waste",
	"farm_price", "food_rejection", "fire_incident",
	"real_estate", "fuel_station",
	"dengue_daily", "nhi_visit", "econ_indicator", "income_town", "shelter_animal", "shelter_stats", "airport", "flight",
	"debris_alert", "flood_sensor", "ev_station", "ev_live", "poultry_price", "hog_trade",
	"town_forecast", "town_forecast_week", "tide_forecast", "sun_moon", "tsunami",
	"weather_advisory", "health_weather", "climate", "marine_obs", "foreign_resident", "school_students",
	"crime_month", "er_crowding",
	"nhi_indicator", "imaging_device", "self_pay_item", "home_care", "drug_claim",
	"unemp_county", "wage_month", "occ_injury", "tax_revenue", "aed", "public_toilet", "library", "sports_venue", "building_permit", "low_income", "welfare_facility", "parental_leave", "death_cause", "cancer_incidence",
	"car_park", "bus_stop", "tourism_restaurant",
	"market_daily", "trade", "industry_stat", "visitor_arrival", "crop_output",
	"election", "protection_case", "fishery", "election_live", "referendum", "company_county",
	"drought_alert", "water_use", "water_coverage", "recycling", "aqi_days", "reservoir_trophic",
	"crude_oil", "energy_consumption", "dependency", "cdc_weekly", "cpi", "business_count", "business_tax", "vehicle_county", "pollution_complaint", "env_fine_count", "env_fine_amount", "drug_recall", "food_ad_violation", "product_inspection", "labor_violation", "population_projection", "renewable_county", "tourism_spot_visitors", "telecom_base_station", "factory_industry_county", "factory_operating_county", "cram_school", "kindergarten", "job_service_month", "job_service_year", "culture_event", "ems_month", "elder_home_county", "elder_home_history", "traffic_enforcement", "migrant_county", "migrant_sector", "library_county", "groundwater_well", "groundwater_level", "land_subsidence", "migration_month", "invoice_prize_county", "invoice_prize_industry", "drug_prosecution_month", "agri_disaster_crop", "new_resident_students", "pet_population", "drinking_water_tap", "drinking_water_packaged", "labor_insurance", "indigenous_population", "accident_a2", "crime_town", "education_town", "debris_stream", "landslide_large", "geology_250k", "network_speed", "enso_month", "sst_anom_layer", "current_layer", "dip_slope", "rock_fall", "debris_terrain", "hot_spring", "cgps_station", "satellite_gp", "satellite_cat"}

func RegisterDatasets(t *testing.T, db *sql.DB) {
	t.Helper()
	ids := append([]string{}, Datasets...)
	for _, k := range osm.Kinds {
		ids = append(ids, "osm_"+k.ID)
	}
	for _, id := range ids {
		if _, err := db.Exec(`
			INSERT INTO app.dataset (id, name, source_agency, source_url, license, update_freq, stale_after)
			VALUES ($1, $1, '測試', 'https://example.test', '測試授權', '1 hour', '3 hours')`, id); err != nil {
			t.Fatal(err)
		}
	}
}

func URL(t *testing.T, db *sql.DB) string {
	t.Helper()
	var name string
	if err := db.QueryRow(`SELECT current_database()`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	return withDatabase(t, os.Getenv("TEST_DATABASE_URL"), name)
}

func withDatabase(t *testing.T, base, name string) string {
	t.Helper()
	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}

func withDatabaseURL(base, name string) string {
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	u.Path = "/" + name
	return u.String()
}

// 測試被中途停掉時清理不會執行，下次建立時刪掉留下來的
const staleAfter = time.Hour

var staleName = regexp.MustCompile(`^dtw_test_(\d+)_[0-9a-f]+$`)

func dropStale(ctx context.Context, admin *sql.DB, before time.Time) {
	rows, err := admin.QueryContext(ctx, `
		SELECT d.datname FROM pg_database d
		 WHERE d.datname LIKE 'dtw_test\_%'
		   AND NOT EXISTS (SELECT 1 FROM pg_stat_activity a WHERE a.datname = d.datname)`)
	if err != nil {
		return
	}
	var names []string
	for rows.Next() {
		var n string
		if rows.Scan(&n) == nil {
			names = append(names, n)
		}
	}
	rows.Close()
	for _, n := range names {
		if StaleName(n, before) {
			_, _ = admin.ExecContext(ctx, `DROP DATABASE IF EXISTS "`+n+`"`)
		}
	}
}

// StaleName 判斷暫時資料庫的名稱是不是在 before 之前建立的
func StaleName(name string, before time.Time) bool {
	m := staleName.FindStringSubmatch(name)
	if m == nil {
		return false
	}
	sec, err := strconv.ParseInt(m[1], 10, 64)
	return err == nil && time.Unix(sec, 0).Before(before)
}

func randomSuffix(t *testing.T) string {
	t.Helper()
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

// Component adds a bare component row so code that checks slugs has something to find.
func Component(t *testing.T, db *sql.DB, slug, status string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO app.component (slug, name, topic, chart_types, status)
		VALUES ($1, $1, 'aqi', '{BarChart}', $2)`, slug, status); err != nil {
		t.Fatalf("insert component %s: %v", slug, err)
	}
}
