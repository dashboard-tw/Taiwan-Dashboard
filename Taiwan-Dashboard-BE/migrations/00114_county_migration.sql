-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 不含同一縣市內跨鄉鎮市區的遷移
CREATE TABLE data.migration_month (
    month        date NOT NULL,                     -- 該月 1 日
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    moved_in     integer NOT NULL,
    moved_out    integer NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (month, county_code)
);

GRANT SELECT ON data.migration_month TO dashboard_reader;

-- +goose Down
DROP TABLE data.migration_month;
