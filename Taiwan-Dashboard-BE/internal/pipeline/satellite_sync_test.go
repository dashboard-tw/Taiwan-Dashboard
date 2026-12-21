// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline_test

import (
	"context"
	"testing"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/testdb"
)

func TestSyncSatelliteObserved(t *testing.T) {
	db := testdb.New(t)
	ctx := context.Background()
	for _, q := range []string{
		`INSERT INTO app.dataset (id, name, source_agency, source_url, license, update_freq, stale_after,
			last_observed_at, last_ingested_at, status, last_error)
		 VALUES ('satellite_gp', '衛星軌道', 'SpaceFlyover', 'https://spaceflyover.com', 'x', '6 hours', '1 day',
			now() - interval '7 days', now() - interval '7 days', 'error', 'timeout')`,
		`CREATE TABLE data.fetch_state (job text PRIMARY KEY, last_success timestamptz)`,
		`INSERT INTO data.fetch_state VALUES ('satellite_gp', now() - interval '1 hour')`,
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := pipeline.SyncSatelliteObserved(ctx, db); err != nil {
		t.Fatal(err)
	}
	var fresh bool
	var status string
	var lastErr *string
	if err := db.QueryRowContext(ctx, `
		SELECT last_ingested_at > now() - interval '2 hours' AND last_observed_at = last_ingested_at, status, last_error
		FROM app.dataset WHERE id = 'satellite_gp'`).Scan(&fresh, &status, &lastErr); err != nil {
		t.Fatal(err)
	}
	if !fresh || status != "ok" || lastErr != nil {
		t.Errorf("after sync: fresh=%v status=%s last_error=%v", fresh, status, lastErr)
	}
}
