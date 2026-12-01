-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

ALTER TABLE app.oauth_code ADD COLUMN used_at timestamptz;

-- +goose Down

ALTER TABLE app.oauth_code DROP COLUMN used_at;
