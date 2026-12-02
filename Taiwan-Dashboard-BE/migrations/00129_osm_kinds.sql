-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- OSM 地點改成每種各自一個資料集，同一個地點可以出現在不同種類
ALTER TABLE data.osm_place DROP CONSTRAINT osm_place_pkey;
ALTER TABLE data.osm_place ADD PRIMARY KEY (category, osm_id);
DELETE FROM app.pipeline_run WHERE dataset_id = 'osm_place';
DELETE FROM app.dataset WHERE id = 'osm_place';

-- +goose Down
DELETE FROM data.osm_place a USING data.osm_place b
 WHERE a.osm_id = b.osm_id AND a.category > b.category;
ALTER TABLE data.osm_place DROP CONSTRAINT osm_place_pkey;
ALTER TABLE data.osm_place ADD PRIMARY KEY (osm_id);
