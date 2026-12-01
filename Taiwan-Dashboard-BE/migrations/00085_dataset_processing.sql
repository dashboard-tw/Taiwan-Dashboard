-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- processing：資料來源處理中，排程不抓取，前端顯示「資料來源處理中」
ALTER TABLE app.dataset DROP CONSTRAINT dataset_status_check;
ALTER TABLE app.dataset ADD CONSTRAINT dataset_status_check
    CHECK (status IN ('pending', 'ok', 'stale', 'error', 'processing'));

-- +goose Down
UPDATE app.dataset SET status = 'ok' WHERE status = 'processing';
ALTER TABLE app.dataset DROP CONSTRAINT dataset_status_check;
ALTER TABLE app.dataset ADD CONSTRAINT dataset_status_check
    CHECK (status IN ('pending', 'ok', 'stale', 'error'));
