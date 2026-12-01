-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 新頁面：勞動與薪資、財政稅收、公共設施、建築執照、社會福利、死因與癌症
ALTER TABLE app.component DROP CONSTRAINT component_topic_check;
ALTER TABLE app.component ADD CONSTRAINT component_topic_check
    CHECK (topic IN ('aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather', 'warning', 'traffic', 'resources',
                     'population', 'tourism', 'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food', 'fire',
                     'housing', 'disease', 'aviation', 'economy', 'animal', 'forecast', 'health', 'ocean', 'flood',
                     'fuel', 'power-use', 'education', 'crime', 'labor', 'finance', 'facility', 'building', 'welfare',
                     'death'));
ALTER TABLE app.api_survey DROP CONSTRAINT api_survey_topics_check;
ALTER TABLE app.api_survey ADD CONSTRAINT api_survey_topics_check
    CHECK (cardinality(topics) > 0 AND topics <@ ARRAY['aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather',
                                                       'warning', 'traffic', 'resources', 'population', 'tourism',
                                                       'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food',
                                                       'fire', 'housing', 'disease', 'aviation', 'economy', 'animal',
                                                       'forecast', 'health', 'ocean', 'flood', 'fuel', 'power-use',
                                                       'education', 'crime', 'labor', 'finance', 'facility', 'building',
                                                       'welfare', 'death']);

-- area：縣市代碼，TW 為全國
CREATE TABLE data.unemp_county (
    period  text NOT NULL,                         -- 2025、2026H1
    area    text NOT NULL,
    rate    numeric NOT NULL,
    PRIMARY KEY (period, area)
);

CREATE TABLE data.wage_month (
    month     date NOT NULL,
    industry  text NOT NULL,
    wage      numeric NOT NULL,
    PRIMARY KEY (month, industry)
);

CREATE TABLE data.occ_injury (
    date           date NOT NULL,
    company        text NOT NULL,
    industry       text NOT NULL,
    disaster_type  text NOT NULL,
    victims        integer NOT NULL,
    county_code    char(5) REFERENCES ref.county (code)
);

CREATE TABLE data.tax_region (
    year    integer NOT NULL,
    area    text NOT NULL,
    tax     text NOT NULL,
    amount  numeric NOT NULL,                      -- 千元
    PRIMARY KEY (year, area, tax)
);

CREATE TABLE data.tax_month (
    month   date NOT NULL,
    tax     text NOT NULL,
    amount  numeric NOT NULL,                      -- 千元
    PRIMARY KEY (month, tax)
);

CREATE TABLE data.aed (
    aed_id       text NOT NULL,
    place        text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    town         text NOT NULL,
    address      text NOT NULL,
    category     text NOT NULL,
    spot         text NOT NULL,
    lat          numeric,
    lng          numeric
);

CREATE TABLE data.public_toilet (
    number       text NOT NULL,
    name         text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    type         text NOT NULL,
    place_type   text NOT NULL,
    grade        text NOT NULL,
    diaper       boolean NOT NULL,
    lat          numeric,
    lng          numeric
);

CREATE TABLE data.library (
    name         text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    town         text NOT NULL,
    address      text NOT NULL,
    lat          numeric,
    lng          numeric
);

CREATE TABLE data.sports_venue (
    name         text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    town         text NOT NULL,
    category     text NOT NULL,
    open_status  text NOT NULL,
    lat          numeric,
    lng          numeric
);

CREATE TABLE data.building_permit (
    month       date NOT NULL,
    area        text NOT NULL,
    cases       numeric NOT NULL,
    home_cases  numeric NOT NULL,
    floor_area  numeric NOT NULL,
    PRIMARY KEY (month, area)
);

CREATE TABLE data.low_income (
    year            integer PRIMARY KEY,
    li_households   numeric,
    li_persons      numeric,
    mli_households  numeric,
    mli_persons     numeric
);

CREATE TABLE data.welfare_facility (
    code         text NOT NULL,
    name         text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    category     text NOT NULL,
    subcategory  text NOT NULL,
    address      text NOT NULL,
    lat          numeric,
    lng          numeric
);

CREATE TABLE data.parental_leave (
    month          date PRIMARY KEY,
    male           numeric NOT NULL,
    female         numeric NOT NULL,
    male_amount    numeric NOT NULL,
    female_amount  numeric NOT NULL
);

CREATE TABLE data.death_cause (
    year         integer NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    cause        text NOT NULL,
    deaths       numeric NOT NULL,
    PRIMARY KEY (year, county_code, cause)
);

CREATE TABLE data.cancer_incidence (
    year    integer NOT NULL,
    area    text NOT NULL,
    sex     text NOT NULL,                         -- 全、男、女
    cancer  text NOT NULL,
    asr     numeric,                               -- 年齡標準化發生率（每十萬人）
    cases   numeric NOT NULL,
    PRIMARY KEY (year, area, sex, cancer)
);

GRANT SELECT ON data.unemp_county, data.wage_month, data.occ_injury, data.tax_region, data.tax_month, data.aed,
    data.public_toilet, data.library, data.sports_venue, data.building_permit, data.low_income, data.welfare_facility,
    data.parental_leave, data.death_cause, data.cancer_incidence TO dashboard_reader;

-- +goose Down
DROP TABLE data.cancer_incidence, data.death_cause, data.parental_leave, data.welfare_facility, data.low_income,
    data.building_permit, data.sports_venue, data.library, data.public_toilet, data.aed, data.tax_month,
    data.tax_region, data.occ_injury, data.wage_month, data.unemp_county;
