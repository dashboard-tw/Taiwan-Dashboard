-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- TDX 路外停車場與公車站牌（每月整批更新）
CREATE TABLE data.car_park (
    car_park_id   text PRIMARY KEY,                -- 縣市代碼:停車場代碼
    name          text NOT NULL,
    county_code   char(5) REFERENCES ref.county (code),
    address       text NOT NULL,
    total_spaces  integer,
    lat           numeric,
    lng           numeric
);

CREATE TABLE data.bus_stop (
    stop_uid     text PRIMARY KEY,
    station_id   text NOT NULL,
    name         text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    lat          numeric,
    lng          numeric
);

GRANT SELECT ON data.car_park, data.bus_stop TO dashboard_reader;

-- +goose Down
DROP TABLE data.bus_stop, data.car_park;
