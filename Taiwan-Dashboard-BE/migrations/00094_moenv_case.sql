-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- period：該年 1 月 1 日或該月 1 日。單位是件。air 不含異味，target_public 為機關團體學校醫院
CREATE TABLE data.pollution_complaint (
    period_type          text NOT NULL CHECK (period_type IN ('year', 'month')),
    period               date NOT NULL,
    county_code          char(5) NOT NULL REFERENCES ref.county (code),
    total                numeric NOT NULL,
    air                  numeric,
    odor                 numeric,
    noise                numeric,
    water                numeric,
    waste                numeric,                   -- 廢棄物及環境衛生
    other_reason         numeric,
    target_public        numeric,
    target_commerce      numeric,
    target_industry      numeric,
    target_construction  numeric,
    target_vehicle       numeric,
    target_resident      numeric,
    target_other         numeric,
    ingested_at          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (period_type, period, county_code)
);

-- fine_count 單位是次，fine_amount_k 是實收罰鍰，單位是千元
CREATE TABLE data.env_fine (
    period_type    text NOT NULL CHECK (period_type IN ('year', 'month')),
    period         date NOT NULL,
    county_code    char(5) NOT NULL REFERENCES ref.county (code),
    category       text NOT NULL,
    fine_count     numeric,
    fine_amount_k  numeric,
    ingested_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (period_type, period, county_code, category)
);

GRANT SELECT ON data.pollution_complaint, data.env_fine TO dashboard_reader;

-- +goose Down
DROP TABLE data.env_fine;
DROP TABLE data.pollution_complaint;
