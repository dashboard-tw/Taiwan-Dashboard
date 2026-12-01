-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- area：縣市代碼，TW 為臺閩地區。數字為年底領有牌照的車輛數
CREATE TABLE data.vehicle_county (
    year            smallint NOT NULL,
    area            text NOT NULL,
    cars            integer NOT NULL,
    passenger_cars  integer NOT NULL,
    buses_trucks    integer NOT NULL,
    motorcycles     integer NOT NULL,
    PRIMARY KEY (year, area)
);

GRANT SELECT ON data.vehicle_county TO dashboard_reader;

-- +goose Down
DROP TABLE data.vehicle_county;
