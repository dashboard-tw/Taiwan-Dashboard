-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 台電向各縣市再生能源案場躉購的容量與購電量。容量是當年 12 月底累計
CREATE TABLE data.renewable_county (
    year          smallint NOT NULL,
    county_code   char(5) NOT NULL REFERENCES ref.county (code),
    source        text NOT NULL CHECK (source IN ('solar', 'wind', 'other')),
    cases         integer NOT NULL,
    capacity_kw   numeric NOT NULL,
    purchased_kwh bigint NOT NULL,
    ingested_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (year, county_code, source)
);

GRANT SELECT ON data.renewable_county TO dashboard_reader;

-- +goose Down
DROP TABLE data.renewable_county;
