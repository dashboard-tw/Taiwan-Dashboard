-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.user_preferences
    ADD COLUMN overview_style text CHECK (overview_style IN ('groups', 'folders', 'categories')),
    ADD COLUMN shows_popular  boolean,
    ADD COLUMN pin_order      text[],
    ADD COLUMN pin_folders    jsonb CHECK (pin_folders IS NULL OR jsonb_typeof(pin_folders) = 'array');

-- +goose Down
ALTER TABLE app.user_preferences
    DROP COLUMN pin_folders,
    DROP COLUMN pin_order,
    DROP COLUMN shows_popular,
    DROP COLUMN overview_style;
