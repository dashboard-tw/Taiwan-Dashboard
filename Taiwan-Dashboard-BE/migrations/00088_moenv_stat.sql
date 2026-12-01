-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- period：該年 1 月 1 日或該月 1 日。單位是公噸
CREATE TABLE data.recycling_county (
    period_type    text NOT NULL CHECK (period_type IN ('year', 'month')),
    period         date NOT NULL,
    county_code    char(5) NOT NULL REFERENCES ref.county (code),
    total_t        numeric NOT NULL,
    paper_t        numeric,
    metal_t        numeric,
    plastic_t      numeric,
    glass_t        numeric,
    textile_t      numeric,
    appliance_t    numeric,
    battery_t      numeric,
    ict_t          numeric,                         -- 資訊與通訊物品
    pesticide_t    numeric,                         -- 農藥容器
    cooking_oil_t  numeric,                         -- 廢食用油
    other_t        numeric,
    ingested_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (period_type, period, county_code)
);

-- 單位是測站日數。over100_pct 為 AQI 大於 100 的測站日數比率（%）
CREATE TABLE data.aqi_county_days (
    period_type          text NOT NULL CHECK (period_type IN ('year', 'month')),
    period               date NOT NULL,
    county_code          char(5) NOT NULL REFERENCES ref.county (code),
    station_days         numeric NOT NULL,
    good_days            numeric,
    moderate_days        numeric,
    usg_days             numeric,                   -- 對敏感族群不健康
    unhealthy_days       numeric,
    very_unhealthy_days  numeric,
    hazardous_days       numeric,
    over100_pct          numeric,
    ingested_at          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (period_type, period, county_code)
);

-- year 為西元年。ctsi 卡爾森優養指數，chla 葉綠素a（μg/L），tp 總磷（μg/L），sd 透明度（公尺）
CREATE TABLE data.reservoir_trophic (
    year         smallint NOT NULL,
    reservoir    text NOT NULL,
    ctsi         numeric NOT NULL,
    chla         numeric,
    tp           numeric,
    sd           numeric,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (year, reservoir)
);

GRANT SELECT ON data.recycling_county, data.aqi_county_days, data.reservoir_trophic TO dashboard_reader;

-- +goose Down
DROP TABLE data.reservoir_trophic;
DROP TABLE data.aqi_county_days;
DROP TABLE data.recycling_county;
