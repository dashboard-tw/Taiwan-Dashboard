-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 農糧署農作物災害損失年報。value_k 單位是千元
CREATE TABLE data.agri_disaster_crop (
    year          smallint NOT NULL,
    disaster      text NOT NULL,
    kind          text NOT NULL,                  -- 颱風、豪雨、寒害、乾旱、高溫、強風、冰雹、地震、其他
    county_code   char(5) NOT NULL REFERENCES ref.county (code),
    crop          text NOT NULL,
    month         smallint,                       -- 最早的發生月份
    area_ha       numeric NOT NULL,
    loss_area_ha  numeric NOT NULL,
    tons          numeric NOT NULL,
    value_k       numeric NOT NULL,
    ingested_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (year, disaster, county_code, crop)
);

CREATE INDEX agri_disaster_crop_county ON data.agri_disaster_crop (county_code, year);

GRANT SELECT ON data.agri_disaster_crop TO dashboard_reader;

-- +goose Down
DROP TABLE data.agri_disaster_crop;
