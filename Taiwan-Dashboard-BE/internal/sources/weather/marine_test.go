// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package weather

import "testing"

func TestParseMarine(t *testing.T) {
	stations := ParseMarineStations(read(t, "testdata/marine_stations.js"))
	if len(stations) == 0 || stations[0].ID != "46761F" || stations[0].Name != "成功浮球式波浪站" ||
		stations[0].County != "臺東縣" || stations[0].Lat == nil || *stations[0].Lon != 121.4201 {
		t.Fatalf("stations = %+v", stations)
	}
	obs, err := ParseMarine(read(t, "testdata/marine.json"))
	if err != nil || len(obs) != 6 {
		t.Fatalf("obs=%d err=%v", len(obs), err)
	}
	if obs[0].StationID == "" || obs[0].At.IsZero() {
		t.Errorf("first = %+v", obs[0])
	}
	if marineNum("None") != nil || *marineNum("1.25") != 1.25 {
		t.Error("None should be NULL")
	}
}
