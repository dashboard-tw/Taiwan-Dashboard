-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 食品藥物管理署回收藥品。recall_id 是日期、許可證、產品、批號、文號的雜湊
CREATE TABLE data.drug_recall (
    recall_id     text PRIMARY KEY,
    recalled_on   date NOT NULL,
    grade         text,
    doc_no        text,
    product       text NOT NULL,
    license_no    text,
    batch         text,
    holder        text,
    reason        text,
    first_seen_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX drug_recall_recalled_idx ON data.drug_recall (recalled_on);

-- 食品藥物管理署違規食品廣告，每次整批換新
CREATE TABLE data.food_ad_violation (
    id          bigserial PRIMARY KEY,
    punished_on date NOT NULL,
    county_code char(5) REFERENCES ref.county (code),
    authority   text NOT NULL,
    product     text NOT NULL,
    media_type  text,
    media       text,
    status      text
);
CREATE INDEX food_ad_violation_punished_idx ON data.food_ad_violation (punished_on);

-- 標準檢驗局市場監督檢查案件，來源一次一個月，依月份換新
CREATE TABLE data.product_inspection (
    id           bigserial PRIMARY KEY,
    inspected_on date NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    unit         text,
    case_type    text,
    dealer       text,
    product      text NOT NULL,
    violation    boolean
);
CREATE INDEX product_inspection_inspected_idx ON data.product_inspection (inspected_on);

GRANT SELECT ON data.drug_recall, data.food_ad_violation, data.product_inspection TO dashboard_reader;

-- +goose Down
DROP TABLE data.product_inspection;
DROP TABLE data.food_ad_violation;
DROP TABLE data.drug_recall;
