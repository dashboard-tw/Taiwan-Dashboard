-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- year 是西元年。估計數為 NULL 表示該年沒有調查
CREATE TABLE data.pet_population (
    year            smallint NOT NULL,
    county_code     char(5) NOT NULL REFERENCES ref.county (code),
    household_dogs  integer,
    household_cats  integer,
    stray_dogs      integer,
    PRIMARY KEY (year, county_code)
);

GRANT SELECT ON data.pet_population TO dashboard_reader;

-- +goose Down
DROP TABLE data.pet_population;
