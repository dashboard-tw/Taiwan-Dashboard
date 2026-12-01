-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 公立就業服務機構每月新登記求職、求才人數（全國，勞動力發展署）
CREATE TABLE data.job_service_month (
    month     date PRIMARY KEY,
    seekers   numeric NOT NULL,
    openings  numeric NOT NULL,
    ratio     numeric
);

-- 每年新登記求職、求才人數，依職業或辦理單位（勞動部）
CREATE TABLE data.job_service_year (
    year      smallint NOT NULL,                                 -- 西元年
    kind      text NOT NULL CHECK (kind IN ('occupation', 'office')),
    item      text NOT NULL,
    seekers   numeric,
    openings  numeric,
    placed    numeric,                                           -- 新登記求職推介就業人數
    hired     numeric,                                           -- 新登記求才僱用人數
    PRIMARY KEY (year, kind, item)
);

GRANT SELECT ON data.job_service_month, data.job_service_year TO dashboard_reader;

-- +goose Down
DROP TABLE data.job_service_year;
DROP TABLE data.job_service_month;
