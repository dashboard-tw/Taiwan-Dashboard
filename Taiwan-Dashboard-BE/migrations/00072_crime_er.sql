-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 新頁面：治安
ALTER TABLE app.component DROP CONSTRAINT component_topic_check;
ALTER TABLE app.component ADD CONSTRAINT component_topic_check
    CHECK (topic IN ('aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather', 'warning', 'traffic', 'resources',
                     'population', 'tourism', 'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food', 'fire',
                     'housing', 'disease', 'aviation', 'economy', 'animal', 'forecast', 'health', 'ocean', 'flood',
                     'fuel', 'power-use', 'education', 'crime'));
ALTER TABLE app.api_survey DROP CONSTRAINT api_survey_topics_check;
ALTER TABLE app.api_survey ADD CONSTRAINT api_survey_topics_check
    CHECK (cardinality(topics) > 0 AND topics <@ ARRAY['aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather',
                                                       'warning', 'traffic', 'resources', 'population', 'tourism',
                                                       'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food',
                                                       'fire', 'housing', 'disease', 'aviation', 'economy', 'animal',
                                                       'forecast', 'health', 'ocean', 'flood', 'fuel', 'power-use',
                                                       'education', 'crime']);

-- 各縣市每月刑事案件發生件數（內政部統計處，按機關別分）
CREATE TABLE data.crime_month (
    month        date NOT NULL,                    -- 該月 1 日
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    category     text NOT NULL,                    -- 總計、竊盜、詐欺背信……
    cases        integer NOT NULL,
    PRIMARY KEY (month, county_code, category)
);

-- 急診轉住院暫留急診超過 48 小時案件比率（健保署，每季、每家醫院）
CREATE TABLE data.er_crowding (
    quarter       text NOT NULL,                   -- 2026Q2
    hosp_id       text NOT NULL,
    hosp_name     text NOT NULL,
    county_code   char(5) REFERENCES ref.county (code),
    ratio_pct     numeric,                         -- 院所指標值
    national_pct  numeric,                         -- 全國指標值
    PRIMARY KEY (quarter, hosp_id)
);

GRANT SELECT ON data.crime_month, data.er_crowding TO dashboard_reader;

-- +goose Down
DROP TABLE data.er_crowding;
DROP TABLE data.crime_month;
