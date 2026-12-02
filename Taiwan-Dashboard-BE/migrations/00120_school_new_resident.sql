-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 新住民子女就讀國中小學生數（教育部統計處，每學年）
CREATE TABLE data.new_resident_county (
    school_year  smallint NOT NULL,                -- 民國學年度
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    level        text NOT NULL CHECK (level IN ('elementary', 'junior')),
    male         integer NOT NULL,
    female       integer NOT NULL,
    PRIMARY KEY (school_year, county_code, level)
);

-- nationality：父或母的原生國籍
CREATE TABLE data.new_resident_nationality (
    school_year  smallint NOT NULL,
    nationality  text NOT NULL,
    level        text NOT NULL CHECK (level IN ('elementary', 'junior')),
    male         integer NOT NULL,
    female       integer NOT NULL,
    PRIMARY KEY (school_year, nationality, level)
);

GRANT SELECT ON data.new_resident_county, data.new_resident_nationality TO dashboard_reader;

-- +goose Down
DROP TABLE data.new_resident_nationality;
DROP TABLE data.new_resident_county;
