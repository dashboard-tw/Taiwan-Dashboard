-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- month 是發生月份的 1 日。deaths 是超過 24 小時才死亡的人數
CREATE TABLE data.accident_a2_month (
    month        date NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    accidents    integer NOT NULL,
    injuries     integer NOT NULL,
    deaths       integer NOT NULL,
    PRIMARY KEY (month, county_code)
);

-- 全國含對不到縣市的事故。last_day 是檔案裡最晚的發生日期
CREATE TABLE data.accident_a2_national (
    month      date PRIMARY KEY,
    accidents  integer NOT NULL,
    injuries   integer NOT NULL,
    deaths     integer NOT NULL,
    last_day   date NOT NULL
);

GRANT SELECT ON data.accident_a2_month, data.accident_a2_national TO dashboard_reader;

-- +goose Down
DROP TABLE data.accident_a2_national;
DROP TABLE data.accident_a2_month;
