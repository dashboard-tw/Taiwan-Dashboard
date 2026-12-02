-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- year 是西元年。county_code 是投保單位所在縣市。sex：F 女、M 男。wage_grade 是月投保薪資等級，單位元
CREATE TABLE data.labor_insurance (
    year         smallint NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    sex          char(1) NOT NULL CHECK (sex IN ('F', 'M')),
    wage_grade   integer NOT NULL,
    insured      integer NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (year, county_code, sex, wage_grade)
);

GRANT SELECT ON data.labor_insurance TO dashboard_reader;

-- +goose Down
DROP TABLE data.labor_insurance;
