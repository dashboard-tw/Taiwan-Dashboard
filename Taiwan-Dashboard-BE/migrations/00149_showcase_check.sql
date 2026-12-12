-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.showcase_app
    ADD COLUMN check_status text NOT NULL DEFAULT '' CHECK (check_status IN ('', 'testing', 'ok', 'issue')),
    ADD COLUMN check_note   text NOT NULL DEFAULT '' CHECK (char_length(check_note) <= 200),
    ADD COLUMN checked_at   timestamptz;

-- +goose Down
ALTER TABLE app.showcase_app
    DROP COLUMN check_status,
    DROP COLUMN check_note,
    DROP COLUMN checked_at;
