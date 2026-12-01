-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 總統、政黨票、縣市長的鄉鎮市區得票
CREATE TABLE data.election_town (
    election_id  text NOT NULL REFERENCES data.election (election_id) ON DELETE CASCADE,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    town         text NOT NULL,
    cand_no      text NOT NULL,
    votes        numeric NOT NULL,
    pct          numeric NOT NULL,
    PRIMARY KEY (election_id, county_code, town, cand_no)
);

-- 分選區的選舉：區域立委、縣市議員。county_code 是縣市代碼，全國不分縣市的原住民立委是 TW
CREATE TABLE data.election_seat (
    election_id  text NOT NULL REFERENCES data.election (election_id) ON DELETE CASCADE,
    county_code  text NOT NULL,
    district     text NOT NULL,
    cand_no      text NOT NULL,
    name         text NOT NULL,
    party        text NOT NULL,
    votes        numeric NOT NULL,
    pct          numeric NOT NULL,
    elected      boolean NOT NULL,
    PRIMARY KEY (election_id, county_code, district, cand_no)
);

-- 全國性公民投票
CREATE TABLE data.referendum (
    case_no      integer PRIMARY KEY,
    year         integer NOT NULL,
    title        text NOT NULL,
    electorate   numeric NOT NULL,
    agree        numeric NOT NULL,
    disagree     numeric NOT NULL,
    valid_votes  numeric NOT NULL,
    total_votes  numeric NOT NULL,
    turnout_pct  numeric NOT NULL,
    agree_pct    numeric NOT NULL,                 -- 同意票占有效票
    passed       boolean NOT NULL
);

CREATE TABLE data.referendum_county (
    case_no      integer NOT NULL REFERENCES data.referendum (case_no) ON DELETE CASCADE,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    electorate   numeric NOT NULL,
    agree        numeric NOT NULL,
    disagree     numeric NOT NULL,
    valid_votes  numeric NOT NULL,
    total_votes  numeric NOT NULL,
    turnout_pct  numeric NOT NULL,
    agree_pct    numeric NOT NULL,
    PRIMARY KEY (case_no, county_code)
);

GRANT SELECT ON data.election_town, data.election_seat, data.referendum, data.referendum_county TO dashboard_reader;

-- +goose Down
DROP TABLE data.referendum_county, data.referendum, data.election_seat, data.election_town;
