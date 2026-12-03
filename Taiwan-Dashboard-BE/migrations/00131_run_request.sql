-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 後台手動抓取的請求。網站只寫入請求，由 worker 執行
CREATE TABLE app.run_request (
    id                bigserial PRIMARY KEY,
    dataset_id        text NOT NULL,
    status            text NOT NULL DEFAULT 'pending'
                      CHECK (status IN ('pending', 'running', 'done', 'failed')),
    code              text NOT NULL DEFAULT '',
    rows_fetched      integer NOT NULL DEFAULT 0,
    rows_inserted     integer NOT NULL DEFAULT 0,
    warnings          jsonb NOT NULL DEFAULT '[]',
    last_observed_at  timestamptz,
    error             text NOT NULL DEFAULT '',
    requested_at      timestamptz NOT NULL DEFAULT now(),
    started_at        timestamptz,
    finished_at       timestamptz
);
CREATE INDEX run_request_pending_idx ON app.run_request (id) WHERE status = 'pending';

-- +goose Down
DROP TABLE app.run_request;
