-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 選舉專區：選舉期間才在側邊欄顯示
CREATE TABLE data.election_event (
    event_id   text PRIMARY KEY,                   -- 2026-local
    name       text NOT NULL,
    vote_date  date NOT NULL,
    starts_at  timestamptz NOT NULL,               -- 專區開始顯示
    ends_at    timestamptz NOT NULL                -- 專區結束顯示，結果併入歷屆選舉
);

GRANT SELECT ON data.election_event TO dashboard_reader;

-- +goose Down
DROP TABLE data.election_event;
