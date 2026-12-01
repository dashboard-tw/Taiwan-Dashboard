// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen

import (
	"context"
	"testing"

	"dashboard.tw/backend/internal/testdb"
)

func TestNearbyPointOutOfRange(t *testing.T) {
	s := New(nil, nil)
	_, err := s.NearbyPoint(context.Background(), 139, 35)
	if e, ok := IsClientError(err); !ok || e.Code != "out_of_range" {
		t.Fatalf("err = %v", err)
	}
}

func TestNearby(t *testing.T) {
	db := testdb.New(t)
	ctx := context.Background()
	for _, q := range []string{
		`INSERT INTO ref.forecast_town (geocode, county_code, name, geom)
		 VALUES ('63000050', '63000', '中正區', ST_SetSRID(ST_MakePoint(121.518, 25.032), 4326)),
		        ('64000080', '64000', '苓雅區', ST_SetSRID(ST_MakePoint(120.301, 22.627), 4326))`,
		`INSERT INTO ref.shelter (shelter_id, name, county_code, address, is_open, geom)
		 VALUES ('s1', '近的學校', '63000', '中正區一號', false, ST_SetSRID(ST_MakePoint(121.519, 25.032), 4326)),
		        ('s2', '遠的學校', '63000', '中正區二號', false, ST_SetSRID(ST_MakePoint(121.530, 25.040), 4326)),
		        ('s3', '開設中的學校', '63000', '中正區三號', true, ST_SetSRID(ST_MakePoint(121.560, 25.050), 4326))`,
		`INSERT INTO data.water_outage (source, case_id, county_code, district, area, starts_at, ends_at, last_seen_at)
		 VALUES ('taipei', '1', '63000', '', '臺北市中正區某路', now() - interval '1 hour', now() + interval '1 hour', now())`,
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	s := New(db, nil)
	n, err := s.NearbyTown(ctx, "63000050")
	if err != nil {
		t.Fatal(err)
	}
	if len(n.Shelters) != 3 || n.Shelters[0].Name != "開設中的學校" || n.Shelters[1].Name != "近的學校" {
		t.Errorf("shelters %+v", n.Shelters)
	}
	if len(n.Outages) != 1 || n.Outages[0].Kind != "water" {
		t.Errorf("outages %+v", n.Outages)
	}
	p, err := s.NearbyPoint(ctx, 120.302, 22.628)
	if err != nil || p.Town.Geocode != "64000080" || len(p.Shelters) != 3 {
		t.Errorf("point %+v, %v", p, err)
	}
	if _, err := s.NearbyTown(ctx, "99999999"); err == nil {
		t.Error("unknown town should fail")
	}
}
