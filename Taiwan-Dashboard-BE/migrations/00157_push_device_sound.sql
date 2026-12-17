-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.push_device
    ADD COLUMN sound text NOT NULL DEFAULT 'default'
        CHECK (sound = 'default' OR sound ~ '^dtw-[a-z0-9-]{1,40}\.wav$');

-- +goose Down
ALTER TABLE app.push_device DROP COLUMN sound;
