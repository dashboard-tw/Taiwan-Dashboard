-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.component
    ADD COLUMN change_sense text CHECK (change_sense IN ('up_good', 'up_bad', 'neutral', 'market')),
    ADD COLUMN levels jsonb CHECK (levels IS NULL OR jsonb_typeof(levels) = 'array');
-- +goose Down
ALTER TABLE app.component DROP COLUMN levels, DROP COLUMN change_sense;
