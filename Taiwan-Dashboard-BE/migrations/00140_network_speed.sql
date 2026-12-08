-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- Ookla 每季網速圖磚依鄉鎮市區加總，速度以測速次數加權平均。只在網站顯示，不放進開放資料 API
CREATE TABLE data.network_speed_town (
    quarter      date NOT NULL,
    kind         text NOT NULL CHECK (kind IN ('fixed', 'mobile')),
    town_code    char(8) NOT NULL REFERENCES ref.town (code),
    tiles        integer NOT NULL,
    tests        integer NOT NULL,
    devices      integer NOT NULL,
    down_mbps    numeric(8, 1) NOT NULL,
    up_mbps      numeric(8, 1) NOT NULL,
    latency_ms   numeric(7, 1) NOT NULL,
    PRIMARY KEY (quarter, kind, town_code)
);

GRANT SELECT ON data.network_speed_town TO dashboard_reader;

-- +goose Down
DROP TABLE data.network_speed_town;
