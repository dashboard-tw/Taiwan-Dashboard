-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 各縣市立案短期補習班家數，依類別（教育部短期補習班資訊管理系統，每週更新）
CREATE TABLE data.cram_school_county (
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    category     text NOT NULL,                    -- 文理類、外語類、技藝類……
    schools      integer NOT NULL,
    updated_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (county_code, category)
);

-- 各縣市幼兒園家數，依學年度與設立別（教育部統計處幼兒園名錄）
CREATE TABLE data.kindergarten_county (
    school_year   smallint NOT NULL,               -- 民國學年度
    county_code   char(5) NOT NULL REFERENCES ref.county (code),
    operator      text NOT NULL CHECK (operator IN ('public', 'nonprofit', 'private')),
    kindergartens integer NOT NULL,
    PRIMARY KEY (school_year, county_code, operator)
);

GRANT SELECT ON data.cram_school_county, data.kindergarten_county TO dashboard_reader;

-- +goose Down
DROP TABLE data.kindergarten_county;
DROP TABLE data.cram_school_county;
