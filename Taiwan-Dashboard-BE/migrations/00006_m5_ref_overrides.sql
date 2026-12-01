-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE ref.reservoir
    ADD COLUMN capacity_locked boolean NOT NULL DEFAULT false;

COMMENT ON COLUMN ref.reservoir.capacity_locked IS '管理員手動設定有效容量後為 true，資料管線不再覆寫';

-- +goose Down
ALTER TABLE ref.reservoir DROP COLUMN capacity_locked;
