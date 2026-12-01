-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- year：西元年，為該年年底的人數
CREATE TABLE data.migrant_county (
    year         smallint NOT NULL,
    county_code  char(5)  NOT NULL REFERENCES ref.county (code),
    nationality  text     NOT NULL,
    workers      integer  NOT NULL,
    PRIMARY KEY (year, county_code, nationality)
);

-- sector：產業、社福。item 為「合計」的是該類的總數
CREATE TABLE data.migrant_sector (
    year     smallint NOT NULL,
    sector   text     NOT NULL CHECK (sector IN ('產業', '社福')),
    item     text     NOT NULL,
    workers  integer  NOT NULL,
    PRIMARY KEY (year, sector, item)
);

GRANT SELECT ON data.migrant_county TO dashboard_reader;
GRANT SELECT ON data.migrant_sector TO dashboard_reader;

-- +goose Down
DROP TABLE data.migrant_sector;
DROP TABLE data.migrant_county;
