-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- area：縣市代碼，TW 為全國。比率單位是 %
CREATE TABLE data.dependency_month (
    month             date NOT NULL,
    area              text NOT NULL,
    dependency_ratio  numeric NOT NULL,
    child_ratio       numeric NOT NULL,
    elderly_ratio     numeric NOT NULL,
    aging_index       numeric NOT NULL,
    ingested_at       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (month, area)
);

GRANT SELECT ON data.dependency_month TO dashboard_reader;

-- +goose Down
DROP TABLE data.dependency_month;
