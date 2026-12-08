-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 年底 15 歲以上人口的最高就讀學歷，含肄業，由村里資料加總
CREATE TABLE data.education_town (
    year         smallint NOT NULL,
    town_code    char(8) NOT NULL REFERENCES ref.town (code),
    level        text NOT NULL CHECK (level IN ('研究所', '大學', '專科', '高中職', '國中', '國小以下')),
    people       integer NOT NULL,
    PRIMARY KEY (year, town_code, level)
);

GRANT SELECT ON data.education_town TO dashboard_reader;

-- +goose Down
DROP TABLE data.education_town;
