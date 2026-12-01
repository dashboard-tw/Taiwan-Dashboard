-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.api_usage_daily ADD COLUMN rejected integer NOT NULL DEFAULT 0;
COMMENT ON COLUMN app.api_usage_daily.rejected IS '超過每分鐘或每天額度而被拒絕的請求數（不算進 requests）';

CREATE TABLE app.api_usage_dataset_daily (
    day       date NOT NULL,
    dataset   text NOT NULL,                        -- 資料集 id；清單是 _list
    requests  integer NOT NULL DEFAULT 0,
    PRIMARY KEY (day, dataset)
);

-- +goose Down
DROP TABLE app.api_usage_dataset_daily;
ALTER TABLE app.api_usage_daily DROP COLUMN rejected;
