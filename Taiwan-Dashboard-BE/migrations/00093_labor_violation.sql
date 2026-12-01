-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- unit_name 不含負責人姓名，NULL 是個人雇主。county_code 對不到縣市時為 NULL。罰鍰單位是新臺幣元
CREATE TABLE data.labor_violation (
    law           text   NOT NULL,
    authority     text   NOT NULL,
    county_code   text,
    published_on  date   NOT NULL,
    decided_on    date,
    doc_no        text   NOT NULL,
    unit_name     text,
    articles      text[] NOT NULL,
    law_articles  text   NOT NULL,
    content       text   NOT NULL,
    fine          numeric
);

CREATE INDEX labor_violation_published ON data.labor_violation (published_on);
CREATE INDEX labor_violation_county ON data.labor_violation (county_code, published_on);
CREATE INDEX labor_violation_law ON data.labor_violation (law);

GRANT SELECT ON data.labor_violation TO dashboard_reader;

-- +goose Down
DROP TABLE data.labor_violation;
