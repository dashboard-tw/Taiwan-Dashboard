-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- kind：service 是出勤與送醫合計，nontrauma、trauma 是急救人數的細項
CREATE TABLE data.ems_month (
    month        date NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    kind         text NOT NULL CHECK (kind IN ('service', 'nontrauma', 'trauma')),
    item         text NOT NULL,
    value        integer NOT NULL,
    PRIMARY KEY (month, county_code, kind, item)
);

GRANT SELECT ON data.ems_month TO dashboard_reader;

-- +goose Down
DROP TABLE data.ems_month;
