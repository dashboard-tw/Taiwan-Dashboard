-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- level_rank：0 水情正常，1 水情稍緊，2 至 4 為一至三階限水
CREATE TABLE data.drought_alert (
    notice_date  date     NOT NULL,
    supply_area  text     NOT NULL,
    level        text     NOT NULL,
    level_rank   smallint NOT NULL,
    reservoir    text,
    title        text,
    PRIMARY KEY (notice_date, supply_area)
);

-- consumption 單位是立方公尺，per_person 是公升/人/日。已改制的舊縣沒有 county_code
CREATE TABLE data.water_use (
    year         smallint NOT NULL,
    unit         text     NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    consumption  numeric  NOT NULL,
    population   numeric  NOT NULL,
    per_person   numeric,
    PRIMARY KEY (year, unit)
);

-- kind：company 台水全公司，branch 台水各區管理處，utility 其他自來水事業
CREATE TABLE data.water_coverage (
    period           date    NOT NULL,
    unit             text    NOT NULL,
    kind             text    NOT NULL CHECK (kind IN ('company', 'branch', 'utility')),
    area_population  numeric NOT NULL,
    served           numeric NOT NULL,
    rate             numeric,
    PRIMARY KEY (period, unit)
);

GRANT SELECT ON data.drought_alert, data.water_use, data.water_coverage TO dashboard_reader;

-- +goose Down
DROP TABLE data.water_coverage;
DROP TABLE data.water_use;
DROP TABLE data.drought_alert;
