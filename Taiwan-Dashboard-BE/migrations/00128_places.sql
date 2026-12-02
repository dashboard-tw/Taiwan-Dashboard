-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

ALTER TABLE data.public_toilet ADD COLUMN address text;

-- OpenStreetMap 的便利商店、超市、咖啡廳、公園。osm_id 是 n、w、r 加上 OSM 編號
CREATE TABLE data.osm_place (
    osm_id         text PRIMARY KEY,
    category       text NOT NULL,
    name           text NOT NULL,
    brand          text,
    opening_hours  text,
    lat            numeric NOT NULL,
    lng            numeric NOT NULL
);

CREATE INDEX osm_place_category ON data.osm_place (category);

GRANT SELECT ON data.osm_place TO dashboard_reader;

-- +goose Down
DROP TABLE data.osm_place;
ALTER TABLE data.public_toilet DROP COLUMN address;
