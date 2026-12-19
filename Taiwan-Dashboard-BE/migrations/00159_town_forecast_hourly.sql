-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
-- 鄉鎮 3 天預報裡每小時的溫度、體感溫度和濕度
CREATE TABLE data.town_forecast_hourly (
    geocode       text NOT NULL REFERENCES ref.forecast_town (geocode),
    at            timestamptz NOT NULL,
    temp_c        smallint,
    apparent_c    smallint,
    humidity_pct  smallint,
    ingested_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (geocode, at)
);
CREATE INDEX town_forecast_hourly_at_idx ON data.town_forecast_hourly (at);
GRANT SELECT ON data.town_forecast_hourly TO dashboard_reader;
-- +goose Down
DROP TABLE data.town_forecast_hourly;
