-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 登記工廠名錄每月快照，每家工廠只算第一個行業
CREATE TABLE data.factory_industry_county (
    month          date    NOT NULL,
    county_code    char(5) NOT NULL REFERENCES ref.county (code),
    industry_code  text    NOT NULL,
    industry_name  text    NOT NULL,
    factories      integer NOT NULL,
    PRIMARY KEY (month, county_code, industry_code)
);

CREATE TABLE data.factory_operating_county (
    year         smallint NOT NULL,
    county_code  char(5)  NOT NULL REFERENCES ref.county (code),
    factories    integer  NOT NULL,
    PRIMARY KEY (year, county_code)
);

GRANT SELECT ON data.factory_industry_county, data.factory_operating_county TO dashboard_reader;

-- +goose Down
DROP TABLE data.factory_operating_county;
DROP TABLE data.factory_industry_county;
