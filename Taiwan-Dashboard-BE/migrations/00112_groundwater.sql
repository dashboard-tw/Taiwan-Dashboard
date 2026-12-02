-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

CREATE TABLE data.groundwater_well (
    well_id      varchar(20) PRIMARY KEY,           -- 水利署井號，例如 3132015GW09050321
    name         text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    zone         text,                              -- 地下水分區，例如濁水溪沖積扇
    layer        text,                              -- 地下水分層代碼
    depth_m      numeric,
    is_active    boolean NOT NULL DEFAULT true,
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX groundwater_well_county_idx ON data.groundwater_well (county_code);

-- 每天一筆，取抓取當下最近一小時讀數的中位數。只保留兩年
CREATE TABLE data.groundwater_level_daily (
    well_id      varchar(20) NOT NULL REFERENCES data.groundwater_well (well_id),
    date         date NOT NULL,
    level_m      numeric NOT NULL,                  -- 水位（公尺）
    readings     integer NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (well_id, date)
);
CREATE INDEX groundwater_level_daily_date_idx ON data.groundwater_level_daily (date);

-- height_m：當年高程中位數。rate_cm：和前一年比的高程變化，下陷為負
CREATE TABLE data.land_subsidence_gnss (
    station_id    varchar(20) NOT NULL,
    station_name  text NOT NULL,
    county_code   char(5) REFERENCES ref.county (code),
    year          integer NOT NULL,
    height_m      numeric NOT NULL,
    obs_days      integer NOT NULL,
    rate_cm       numeric,
    PRIMARY KEY (station_id, year)
);

GRANT SELECT ON data.groundwater_well, data.groundwater_level_daily, data.land_subsidence_gnss TO dashboard_reader;

-- +goose Down
DROP TABLE data.land_subsidence_gnss;
DROP TABLE data.groundwater_level_daily;
DROP TABLE data.groundwater_well;
