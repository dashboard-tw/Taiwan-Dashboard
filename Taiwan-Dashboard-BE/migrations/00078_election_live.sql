-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 選舉日即時開票：各縣市長候選人得票（每兩分鐘整批更新）
CREATE TABLE data.election_live (
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    cand_no      integer NOT NULL,
    name         text NOT NULL,
    party        text NOT NULL,
    photo        text NOT NULL,                    -- 本站快取的中選會候選人照片路徑，沒有時為空字串
    votes        numeric,                          -- 開票前為 null
    pct          numeric,
    elected      boolean NOT NULL,
    updated_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (county_code, cand_no)
);

CREATE TABLE data.election_live_progress (
    county_code  char(5) PRIMARY KEY REFERENCES ref.county (code),
    sent         integer NOT NULL,                 -- 已送投開票所
    total        integer NOT NULL,                 -- 應送投開票所
    updated_at   timestamptz NOT NULL DEFAULT now()
);

GRANT SELECT ON data.election_live, data.election_live_progress TO dashboard_reader;

-- +goose Down
DROP TABLE data.election_live_progress, data.election_live;
