// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen

import (
	"context"
	"encoding/json"
	"time"
)

const satellitesTTL = time.Hour

// SatelliteFields 是 Satellites 每一列的欄位順序
var SatelliteFields = []string{"norad_id", "name", "epoch", "mean_motion", "eccentricity", "inclination", "raan",
	"arg_perigee", "mean_anomaly", "bstar", "mean_motion_dot", "mean_motion_ddot", "owner", "launch_date", "launch_site"}

// Satellites 回傳所有運作中衛星的軌道根數。位置由瀏覽器計算
func (s *Service) Satellites(ctx context.Context) ([]byte, error) {
	b, _, err := s.satellites.Get(ctx, "all", []string{"satellite_gp", "satellite_cat"}, satellitesTTL, func(ctx context.Context) ([]byte, error) {
		rows, err := s.App.QueryContext(ctx, `
			SELECT g.norad_id, g.name, g.epoch, g.mean_motion, g.eccentricity, g.inclination, g.raan, g.arg_perigee,
			       g.mean_anomaly, g.bstar, g.mean_motion_dot, g.mean_motion_ddot, coalesce(c.owner, ''),
			       coalesce(to_char(c.launch_date, 'YYYY-MM-DD'), ''), coalesce(c.launch_site, ''), g.ingested_at
			FROM data.satellite_gp g
			LEFT JOIN data.satellite_cat c USING (norad_id)
			ORDER BY g.norad_id`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		data := [][]any{}
		var updated time.Time
		for rows.Next() {
			var id int
			var name, owner, launch, site string
			var epoch, ingested time.Time
			var mm, ecc, inc, raan, argp, ma, bstar, mmd, mmdd float64
			if err := rows.Scan(&id, &name, &epoch, &mm, &ecc, &inc, &raan, &argp, &ma, &bstar, &mmd, &mmdd, &owner, &launch, &site, &ingested); err != nil {
				return nil, err
			}
			if ingested.After(updated) {
				updated = ingested
			}
			data = append(data, []any{id, name, epoch.UTC().Format("2006-01-02T15:04:05.000000"), mm, ecc, inc, raan, argp, ma,
				bstar, mmd, mmdd, owner, launch, site})
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		var up any
		if !updated.IsZero() {
			up = updated.UTC().Format(time.RFC3339)
		}
		return json.Marshal(map[string]any{"fields": SatelliteFields, "updated_at": up, "rows": data})
	})
	return b, err
}
