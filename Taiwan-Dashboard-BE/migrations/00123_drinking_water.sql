-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- source：tap 自來水，packaged 包裝及盛裝飲用水水源。period：該年 1 月 1 日或該月 1 日
CREATE TABLE data.drinking_water_test (
    source       text NOT NULL CHECK (source IN ('tap', 'packaged')),
    period_type  text NOT NULL CHECK (period_type IN ('year', 'month')),
    period       date NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    tested       integer NOT NULL,
    failed       integer NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (source, period_type, period, county_code)
);

-- year 是西元年。failed 是該項目不合格的件數
CREATE TABLE data.drinking_water_failed_item (
    source       text NOT NULL CHECK (source IN ('tap', 'packaged')),
    year         smallint NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    item         text NOT NULL,
    failed       integer NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (source, year, county_code, item)
);

GRANT SELECT ON data.drinking_water_test, data.drinking_water_failed_item TO dashboard_reader;

-- +goose Down
DROP TABLE data.drinking_water_failed_item;
DROP TABLE data.drinking_water_test;
