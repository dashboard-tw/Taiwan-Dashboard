-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- 地質雲的順向坡、落石、土石流地形、溫泉露頭和 GPS 連續觀測站，由 worker 下載

-- +goose Up
CREATE TABLE ref.dip_slope (
    id           serial PRIMARY KEY,
    county_code  char(5) REFERENCES ref.county (code),
    direction    text,
    geom         geometry(MultiPolygon, 4326) NOT NULL
);
CREATE INDEX dip_slope_county_idx ON ref.dip_slope (county_code);

CREATE TABLE ref.rock_fall (
    id           serial PRIMARY KEY,
    county_code  char(5) REFERENCES ref.county (code),
    activity     text,
    geom         geometry(MultiPolygon, 4326) NOT NULL
);
CREATE INDEX rock_fall_county_idx ON ref.rock_fall (county_code);

CREATE TABLE ref.debris_terrain (
    id           serial PRIMARY KEY,
    county_code  char(5) REFERENCES ref.county (code),
    kind         text NOT NULL CHECK (kind IN ('流動區', '扇狀地', '堆積區')),
    target       text,
    geom         geometry(MultiPolygon, 4326) NOT NULL
);
CREATE INDEX debris_terrain_county_idx ON ref.debris_terrain (county_code);

CREATE TABLE ref.hot_spring (
    id           serial PRIMARY KEY,
    county_code  char(5) REFERENCES ref.county (code),
    name         text NOT NULL,
    ph           numeric,
    temperature  numeric,
    type         text,
    geom         geometry(Point, 4326) NOT NULL
);

CREATE TABLE ref.cgps_station (
    code         text PRIMARY KEY,
    county_code  char(5) REFERENCES ref.county (code),
    name         text NOT NULL,
    kind         text,
    geom         geometry(Point, 4326) NOT NULL
);

GRANT SELECT ON ref.dip_slope, ref.rock_fall, ref.debris_terrain, ref.hot_spring, ref.cgps_station TO dashboard_reader;

-- +goose Down
DROP TABLE ref.cgps_station;
DROP TABLE ref.hot_spring;
DROP TABLE ref.debris_terrain;
DROP TABLE ref.rock_fall;
DROP TABLE ref.dip_slope;
