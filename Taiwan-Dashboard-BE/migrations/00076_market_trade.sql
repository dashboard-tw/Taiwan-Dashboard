-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 新頁面：金融與貿易
ALTER TABLE app.component DROP CONSTRAINT component_topic_check;
ALTER TABLE app.component ADD CONSTRAINT component_topic_check
    CHECK (topic IN ('aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather', 'warning', 'traffic', 'resources',
                     'population', 'tourism', 'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food', 'fire',
                     'housing', 'disease', 'aviation', 'economy', 'animal', 'forecast', 'health', 'ocean', 'flood',
                     'fuel', 'power-use', 'education', 'crime', 'labor', 'finance', 'facility', 'building', 'welfare',
                     'death', 'trade'));
ALTER TABLE app.api_survey DROP CONSTRAINT api_survey_topics_check;
ALTER TABLE app.api_survey ADD CONSTRAINT api_survey_topics_check
    CHECK (cardinality(topics) > 0 AND topics <@ ARRAY['aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather',
                                                       'warning', 'traffic', 'resources', 'population', 'tourism',
                                                       'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food',
                                                       'fire', 'housing', 'disease', 'aviation', 'economy', 'animal',
                                                       'forecast', 'health', 'ocean', 'flood', 'fuel', 'power-use',
                                                       'education', 'crime', 'labor', 'finance', 'facility', 'building',
                                                       'welfare', 'death', 'trade']);

CREATE TABLE data.market_daily (
    date    date NOT NULL,
    series  text NOT NULL,                         -- 美元、日圓、歐元、人民幣（兌新台幣）、加權指數
    value   numeric NOT NULL,
    PRIMARY KEY (date, series)
);

CREATE TABLE data.trade_month (
    month    date PRIMARY KEY,
    exports  numeric NOT NULL,                     -- 百萬美元
    imports  numeric NOT NULL
);

CREATE TABLE data.trade_country (
    month    date NOT NULL,
    country  text NOT NULL,                        -- 含洲別小計與總計
    flow     text NOT NULL,                        -- 出口、進口
    value    numeric NOT NULL,                     -- 千美元
    PRIMARY KEY (month, country, flow)
);

CREATE TABLE data.industry_index (
    month     date NOT NULL,
    industry  text NOT NULL,
    value     numeric NOT NULL,                    -- 110年=100
    PRIMARY KEY (month, industry)
);

CREATE TABLE data.export_orders (
    month        date PRIMARY KEY,
    usd_million  numeric NOT NULL
);

CREATE TABLE data.visitor_year (
    year      integer NOT NULL,
    region    text NOT NULL,
    country   text NOT NULL,                       -- 含小計、合計、總計
    visitors  numeric NOT NULL,
    PRIMARY KEY (year, region, country)
);

CREATE TABLE data.crop_output (
    year    integer NOT NULL,
    crop    text NOT NULL,
    output  numeric,                               -- 公噸
    value   numeric,                               -- 千元
    PRIMARY KEY (year, crop)
);

GRANT SELECT ON data.market_daily, data.trade_month, data.trade_country, data.industry_index, data.export_orders,
    data.visitor_year, data.crop_output TO dashboard_reader;

-- +goose Down
DROP TABLE data.crop_output, data.visitor_year, data.export_orders, data.industry_index, data.trade_country,
    data.trade_month, data.market_daily;
