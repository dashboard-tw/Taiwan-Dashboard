-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- month 是統計月份的 1 日。tribe 為「尚未申報」表示沒有申報族別
CREATE TABLE data.indigenous_population (
    month        date NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    tribe        text NOT NULL,
    population   integer NOT NULL,
    PRIMARY KEY (month, county_code, tribe)
);

GRANT SELECT ON data.indigenous_population TO dashboard_reader;

-- +goose Down
DROP TABLE data.indigenous_population;
