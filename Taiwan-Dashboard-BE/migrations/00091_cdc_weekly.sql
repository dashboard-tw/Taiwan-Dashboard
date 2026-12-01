-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- disease：flu_severe 流感併發重症、ev_severe 腸病毒感染併發重症、tb 結核病新案
-- year、week：流感與腸病毒是發病年週，結核病是建檔年週
CREATE TABLE data.cdc_weekly_county (
    disease      text NOT NULL CHECK (disease IN ('flu_severe', 'ev_severe', 'tb')),
    year         smallint NOT NULL,
    week         smallint NOT NULL,
    week_start   date NOT NULL,                    -- 該週的星期日
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    cases        integer NOT NULL,
    PRIMARY KEY (disease, year, week, county_code)
);
CREATE INDEX cdc_weekly_county_start_idx ON data.cdc_weekly_county (disease, week_start);

-- age_min：年齡層下限，排序用
CREATE TABLE data.cdc_age_year (
    disease      text NOT NULL CHECK (disease IN ('flu_severe', 'ev_severe', 'tb')),
    year         smallint NOT NULL,
    age_group    text NOT NULL,
    age_min      smallint NOT NULL,
    cases        integer NOT NULL,
    PRIMARY KEY (disease, year, age_group)
);

GRANT SELECT ON data.cdc_weekly_county, data.cdc_age_year TO dashboard_reader;

-- +goose Down
DROP TABLE data.cdc_age_year;
DROP TABLE data.cdc_weekly_county;
