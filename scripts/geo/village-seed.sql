-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

SELECT format('INSERT INTO ref.village (code, town_code, name, area_km2, boundary) VALUES (%L, %L, %L, %s, ST_GeomFromGeoJSON(%L));',
       villcode, substr(villcode, 1, 8), villname,
       round((ST_Area(geom::geography) / 1e6)::numeric, 3),
       ST_AsGeoJSON(ST_Multi(ST_SimplifyPreserveTopology(geom, 0.0002)), 4))
FROM import_tmp.village
WHERE villcode ~ '^[0-9]{11}$'
ORDER BY villcode;
