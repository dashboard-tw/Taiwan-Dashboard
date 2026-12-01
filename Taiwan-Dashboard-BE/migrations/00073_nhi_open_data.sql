-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 健保醫療品質指標，院所明細留最近兩年
CREATE TABLE data.nhi_indicator (
    indicator    text NOT NULL,                    -- triage1_8h、hospice、antibiotic、checkup_65……
    quarter      text NOT NULL,                    -- 2026Q2
    hosp_id      text NOT NULL,
    hosp_name    text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    value_pct    numeric,
    PRIMARY KEY (indicator, quarter, hosp_id)
);

CREATE TABLE data.nhi_indicator_national (
    indicator     text NOT NULL,
    quarter       text NOT NULL,
    national_pct  numeric NOT NULL,
    PRIMARY KEY (indicator, quarter)
);

-- 醫院 CT、MRI 設備（每次整批更新）
CREATE TABLE data.imaging_device (
    kind         text NOT NULL,                    -- CT、MRI
    hosp_id      text NOT NULL,
    hosp_name    text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    brand        text NOT NULL,
    model        text NOT NULL,
    spec         numeric,                          -- CT 切數、MRI 磁場強度（T）
    age_years    integer
);

-- 自付差額特材各院所收費
CREATE TABLE data.self_pay_item (
    hosp_id      text NOT NULL,
    hosp_name    text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    category     text NOT NULL,
    func_class   text NOT NULL,
    item_code    text NOT NULL,
    name         text NOT NULL,
    nhi_points   numeric,
    price        numeric NOT NULL
);

-- 居家醫療整合照護參與院所
CREATE TABLE data.home_care (
    hosp_id      text NOT NULL,
    hosp_name    text NOT NULL,
    county_code  char(5) REFERENCES ref.county (code),
    team_code    text NOT NULL,
    team_name    text NOT NULL,
    lead         boolean NOT NULL
);

-- 健保藥品申報量，依分類分組加總
CREATE TABLE data.drug_claim (
    year    integer NOT NULL,
    name    text NOT NULL,
    qty     numeric NOT NULL,
    months  integer NOT NULL,
    PRIMARY KEY (year, name)
);

GRANT SELECT ON data.nhi_indicator, data.nhi_indicator_national, data.imaging_device, data.self_pay_item,
    data.home_care, data.drug_claim TO dashboard_reader;

-- +goose Down
DROP TABLE data.drug_claim;
DROP TABLE data.home_care;
DROP TABLE data.self_pay_item;
DROP TABLE data.imaging_device;
DROP TABLE data.nhi_indicator_national;
DROP TABLE data.nhi_indicator;
