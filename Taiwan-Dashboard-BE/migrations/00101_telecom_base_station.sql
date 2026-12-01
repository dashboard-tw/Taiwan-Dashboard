-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 各縣市各業者的行動通信基地臺執照數。period 是統計期的最後一天
CREATE TABLE data.telecom_base_station (
    period       date NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    operator     text NOT NULL,
    tech         text NOT NULL CHECK (tech IN ('2G', '3G', '4G', '5G')),
    stations     integer NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (period, county_code, operator, tech)
);

GRANT SELECT ON data.telecom_base_station TO dashboard_reader;

-- +goose Down
DROP TABLE data.telecom_base_station;
