-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
-- 早報改成選天氣項目
ALTER TABLE app.push_digest RENAME COLUMN slugs TO items;
-- +goose Down
ALTER TABLE app.push_digest RENAME COLUMN items TO slugs;
