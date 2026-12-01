-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.api_key ADD COLUMN secret_hint text CHECK (char_length(secret_hint) <= 40);

-- +goose Down
ALTER TABLE app.api_key DROP COLUMN secret_hint;
