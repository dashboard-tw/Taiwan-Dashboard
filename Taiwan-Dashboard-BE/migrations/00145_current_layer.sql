-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE data.weather_image DROP CONSTRAINT weather_image_product_check;
ALTER TABLE data.weather_image ADD CONSTRAINT weather_image_product_check
    CHECK (product IN ('radar', 'satellite', 'radar_layer', 'cloud_layer', 'wind_layer', 'sst_anom_layer', 'current_layer'));

-- +goose Down
DELETE FROM data.weather_image WHERE product = 'current_layer';
ALTER TABLE data.weather_image DROP CONSTRAINT weather_image_product_check;
ALTER TABLE data.weather_image ADD CONSTRAINT weather_image_product_check
    CHECK (product IN ('radar', 'satellite', 'radar_layer', 'cloud_layer', 'wind_layer', 'sst_anom_layer'));
