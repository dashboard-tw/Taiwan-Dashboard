-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 網站瀏覽人次：每個瀏覽器每次開啟網站算一次，只存每天的總數
CREATE TABLE app.site_visit_daily (
    day     date PRIMARY KEY,
    visits  bigint NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE app.site_visit_daily;
