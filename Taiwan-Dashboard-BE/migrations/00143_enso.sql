-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 美國 NOAA 氣候預測中心 Niño 3.4 海域每月平均海溫與距平
CREATE TABLE data.enso_month (
    month       date PRIMARY KEY,
    sst_c       numeric(5, 2) NOT NULL,
    anomaly_c   numeric(5, 2) NOT NULL,
    ingested_at timestamptz NOT NULL DEFAULT now()
);

GRANT SELECT ON data.enso_month TO dashboard_reader;

-- +goose Down
DROP TABLE data.enso_month;
