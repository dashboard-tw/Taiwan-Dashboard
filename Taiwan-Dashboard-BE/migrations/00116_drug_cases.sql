-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 全國地方檢察署合計。offense 含「罪名合計」與各級小計，outcome 含「偵查終結情形合計」
CREATE TABLE data.drug_prosecution_month (
    month        date NOT NULL,                     -- 該月 1 日
    offense      text NOT NULL,
    outcome      text NOT NULL,
    cases        integer NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (month, offense, outcome)
);

GRANT SELECT ON data.drug_prosecution_month TO dashboard_reader;

-- +goose Down
DROP TABLE data.drug_prosecution_month;
