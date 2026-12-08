-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 年底戶籍人口，由村里資料加總
CREATE TABLE data.population_town (
    year         smallint NOT NULL,
    town_code    char(8) NOT NULL REFERENCES ref.town (code),
    households   integer NOT NULL,
    population   integer NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (year, town_code)
);

-- quarter 是季的第一天。town 是來源寫的鄉鎮名稱，沒寫時是空字串
CREATE TABLE data.crime_town (
    quarter      date NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    town         text NOT NULL,
    town_code    char(8) REFERENCES ref.town (code),
    crime        text NOT NULL,
    cases        integer NOT NULL,
    PRIMARY KEY (quarter, county_code, town, crime)
);
CREATE INDEX crime_town_code_idx ON data.crime_town (town_code, quarter);

GRANT SELECT ON data.population_town, data.crime_town TO dashboard_reader;

-- +goose Down
DROP TABLE data.crime_town;
DROP TABLE data.population_town;
