-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- period：該期第一個月的 1 日。prize_code：A 特別獎、0 特獎、1 頭獎，其餘照來源
CREATE TABLE data.invoice_prize_county (
    period       date NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    prize_code   text NOT NULL,
    prize_name   text NOT NULL,
    invoices     integer NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (period, county_code, prize_code)
);

CREATE TABLE data.invoice_prize_industry (
    period         date NOT NULL,
    industry_code  text NOT NULL,
    industry_name  text NOT NULL,
    prize_code     text NOT NULL,
    prize_name     text NOT NULL,
    invoices       integer NOT NULL,
    ingested_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (period, industry_code, prize_code)
);

GRANT SELECT ON data.invoice_prize_county, data.invoice_prize_industry TO dashboard_reader;

-- +goose Down
DROP TABLE data.invoice_prize_industry;
DROP TABLE data.invoice_prize_county;
