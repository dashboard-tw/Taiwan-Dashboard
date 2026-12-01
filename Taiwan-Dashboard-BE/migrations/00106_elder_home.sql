-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 老人福利機構（長期照顧、安養機構）各縣市床位與收容人數
-- period：統計截止日。area：縣市代碼，TW 為全國
-- 104 到 111 年的全國年底資料只有 homes、beds、residents，床位類型是 NULL
CREATE TABLE data.elder_home_county (
    period          date NOT NULL,
    area            text NOT NULL,
    homes           integer NOT NULL,
    beds            integer NOT NULL,
    ltc_beds        integer,
    nursing_beds    integer,
    tube_beds       integer,
    dementia_beds   integer,
    settle_beds     integer,
    residents       integer NOT NULL,
    ingested_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (period, area)
);

GRANT SELECT ON data.elder_home_county TO dashboard_reader;

-- +goose Down
DROP TABLE data.elder_home_county;
