-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 各縣市外僑居留人數（內政部統計處，每年）
CREATE TABLE data.foreign_resident (
    year         smallint NOT NULL,                -- 西元年，年底人數
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    nationality  text NOT NULL,                    -- 總計、越南、印尼……
    residents    integer NOT NULL,
    PRIMARY KEY (year, county_code, nationality)
);

-- 各縣市國中小與高中職的班級數、學生數與專任教師數（教育部統計處，每學年）
CREATE TABLE data.school_students (
    school_year  smallint NOT NULL,                -- 民國學年度
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    level        text NOT NULL CHECK (level IN ('elementary', 'junior', 'senior')),
    classes      integer NOT NULL,
    students     integer NOT NULL,
    teachers     integer,                          -- 高中職檔案沒有
    PRIMARY KEY (school_year, county_code, level)
);

-- 海象測站（浮標站、潮位站等），來自氣象署網站的測站清單
CREATE TABLE ref.marine_station (
    station_id   text PRIMARY KEY,
    name         text NOT NULL,
    area         text,                             -- 例如成功大武沿海
    county_code  char(5) REFERENCES ref.county (code),
    geom         geometry(Point, 4326),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

-- 海象觀測（O-B0075-001，48 小時），保留兩天
CREATE TABLE data.marine_obs (
    station_id      text NOT NULL,
    observed_at     timestamptz NOT NULL,
    tide_height_m   numeric,
    tide_level      text,                          -- 漲潮、退潮
    wave_height_m   numeric,
    wave_dir        text,
    wave_period_s   numeric,
    sea_temp_c      numeric,
    air_temp_c      numeric,
    pressure_hpa    numeric,
    wind_ms         numeric,
    wind_dir        text,
    PRIMARY KEY (station_id, observed_at)
);
CREATE INDEX marine_obs_time_idx ON data.marine_obs (observed_at);

GRANT SELECT ON data.foreign_resident, data.school_students, ref.marine_station, data.marine_obs TO dashboard_reader;

-- +goose Down
DROP TABLE data.marine_obs;
DROP TABLE ref.marine_station;
DROP TABLE data.school_students;
DROP TABLE data.foreign_resident;
