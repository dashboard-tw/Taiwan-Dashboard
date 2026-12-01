-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- level：0 總指數、1 大類、2 中類、3 小類。idx 基期民國 110 年 = 100，yoy 是年增率（%）
CREATE TABLE data.cpi_item (
    month   date     NOT NULL,
    item    text     NOT NULL,
    level   smallint NOT NULL,
    parent  text,
    sort    smallint NOT NULL,
    idx     numeric,
    yoy     numeric,
    PRIMARY KEY (month, item)
);

CREATE TABLE data.business_count (
    year         smallint NOT NULL,
    county_code  text     NOT NULL,
    count        numeric  NOT NULL,
    PRIMARY KEY (year, county_code)
);

-- area：縣市代碼，TW 為全國。金額單位是新臺幣元
CREATE TABLE data.business_tax (
    year             smallint NOT NULL,
    area             text     NOT NULL,
    declarers        numeric  NOT NULL,
    sales_total      numeric  NOT NULL,
    sales_taxable    numeric  NOT NULL,
    sales_zero_rate  numeric  NOT NULL,
    sales_exempt     numeric  NOT NULL,
    sales_special    numeric  NOT NULL,
    tax_payable      numeric  NOT NULL,
    tax_refund       numeric  NOT NULL,
    PRIMARY KEY (year, area)
);

GRANT SELECT ON data.cpi_item, data.business_count, data.business_tax TO dashboard_reader;

-- +goose Down
DROP TABLE data.business_tax;
DROP TABLE data.business_count;
DROP TABLE data.cpi_item;
