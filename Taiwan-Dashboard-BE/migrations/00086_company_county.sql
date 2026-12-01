-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- area：縣市代碼，TW 為全國。資本額單位是新臺幣百萬元
CREATE TABLE data.company_county (
    month           date NOT NULL,
    area            text NOT NULL,
    new_count       numeric NOT NULL,
    new_capital     numeric NOT NULL,
    closed_count    numeric NOT NULL,
    closed_capital  numeric NOT NULL,
    total_count     numeric NOT NULL,
    total_capital   numeric NOT NULL,
    PRIMARY KEY (month, area)
);

GRANT SELECT ON data.company_county TO dashboard_reader;

-- +goose Down
DROP TABLE data.company_county;
