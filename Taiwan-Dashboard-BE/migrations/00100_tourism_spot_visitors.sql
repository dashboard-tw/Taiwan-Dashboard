-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- area：觀光遊憩區，沒有上層遊憩區時是空字串
CREATE TABLE data.tourism_spot_visitors (
    year         smallint NOT NULL,
    month        smallint NOT NULL CHECK (month BETWEEN 1 AND 12),
    area         text NOT NULL,
    spot         text NOT NULL,
    category     text NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    visitors     numeric NOT NULL,
    PRIMARY KEY (year, month, area, spot)
);

CREATE INDEX tourism_spot_visitors_county ON data.tourism_spot_visitors (county_code, year);

GRANT SELECT ON data.tourism_spot_visitors TO dashboard_reader;

-- +goose Down
DROP TABLE data.tourism_spot_visitors;
