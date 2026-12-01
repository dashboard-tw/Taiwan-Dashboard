-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 各縣市警察局每月取締酒駕與交通違規舉發件數（警政署警政統計）
CREATE TABLE data.traffic_enforcement_month (
    month        date NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    item         text NOT NULL,                                  -- 酒後駕車、超速、違規停車……
    cases        integer NOT NULL,
    PRIMARY KEY (month, county_code, item)
);

-- 全國總計，含國道公路警察局等署所屬機關
CREATE TABLE data.traffic_enforcement_national (
    month  date NOT NULL,
    item   text NOT NULL,
    cases  integer NOT NULL,
    PRIMARY KEY (month, item)
);

GRANT SELECT ON data.traffic_enforcement_month, data.traffic_enforcement_national TO dashboard_reader;

-- +goose Down
DROP TABLE data.traffic_enforcement_national;
DROP TABLE data.traffic_enforcement_month;
