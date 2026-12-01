-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.showcase_app
    ADD COLUMN screenshot text NOT NULL DEFAULT '' CHECK (screenshot ~ '^([0-9a-f]{32}\.(png|jpg))?$');

-- +goose Down
ALTER TABLE app.showcase_app DROP COLUMN screenshot;
