-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.api_usage_daily ADD COLUMN bytes bigint NOT NULL DEFAULT 0 CHECK (bytes >= 0);
ALTER TABLE app.api_survey ADD COLUMN wants_push text CHECK (wants_push IN ('yes', 'maybe', 'no'));

-- +goose Down
ALTER TABLE app.api_survey DROP COLUMN wants_push;
ALTER TABLE app.api_usage_daily DROP COLUMN bytes;
