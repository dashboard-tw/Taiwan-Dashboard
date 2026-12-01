-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 新頁面：選舉
ALTER TABLE app.component DROP CONSTRAINT component_topic_check;
ALTER TABLE app.component ADD CONSTRAINT component_topic_check
    CHECK (topic IN ('aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather', 'warning', 'traffic', 'resources',
                     'population', 'tourism', 'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food', 'fire',
                     'housing', 'disease', 'aviation', 'economy', 'animal', 'forecast', 'health', 'ocean', 'flood',
                     'fuel', 'power-use', 'education', 'crime', 'labor', 'finance', 'facility', 'building', 'welfare',
                     'death', 'trade', 'election'));
ALTER TABLE app.api_survey DROP CONSTRAINT api_survey_topics_check;
ALTER TABLE app.api_survey ADD CONSTRAINT api_survey_topics_check
    CHECK (cardinality(topics) > 0 AND topics <@ ARRAY['aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather',
                                                       'warning', 'traffic', 'resources', 'population', 'tourism',
                                                       'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food',
                                                       'fire', 'housing', 'disease', 'aviation', 'economy', 'animal',
                                                       'forecast', 'health', 'ocean', 'flood', 'fuel', 'power-use',
                                                       'education', 'crime', 'labor', 'finance', 'facility', 'building',
                                                       'welfare', 'death', 'trade', 'election']);

CREATE TABLE data.election (
    election_id  text PRIMARY KEY,                 -- 2024-president、2024-party、2022-mayor
    year         integer NOT NULL,
    kind         text NOT NULL,                    -- president、party、mayor
    name         text NOT NULL
);

-- area：縣市代碼，TW 為全國（縣市長沒有全國列）
CREATE TABLE data.election_result (
    election_id  text NOT NULL REFERENCES data.election (election_id) ON DELETE CASCADE,
    area         text NOT NULL,
    cand_no      text NOT NULL,
    name         text NOT NULL,
    party        text NOT NULL,
    votes        numeric NOT NULL,
    pct          numeric NOT NULL,
    elected      boolean NOT NULL,
    PRIMARY KEY (election_id, area, cand_no)
);

CREATE TABLE data.election_turnout (
    election_id  text NOT NULL REFERENCES data.election (election_id) ON DELETE CASCADE,
    area         text NOT NULL,
    electorate   numeric NOT NULL,
    total_votes  numeric NOT NULL,
    valid_votes  numeric NOT NULL,
    turnout_pct  numeric NOT NULL,
    PRIMARY KEY (election_id, area)
);

-- 家暴與兒少保護通報，彙總到縣市、性別、關係
CREATE TABLE data.protection_case (
    year         integer NOT NULL,
    kind         text NOT NULL,                    -- 家庭暴力、兒少保護
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    gender       text NOT NULL,
    relation     text NOT NULL,
    cases        integer NOT NULL,
    PRIMARY KEY (year, kind, county_code, gender, relation)
);

CREATE TABLE data.fishery (
    year     integer NOT NULL,
    area     text NOT NULL,                        -- 縣市代碼，TW 為全國
    fishery  text NOT NULL,
    tons     numeric NOT NULL,
    PRIMARY KEY (year, area, fishery)
);

GRANT SELECT ON data.election, data.election_result, data.election_turnout, data.protection_case, data.fishery
    TO dashboard_reader;

-- +goose Down
DROP TABLE data.fishery, data.protection_case, data.election_turnout, data.election_result, data.election;
