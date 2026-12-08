-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- x、y 是經緯度乘以 500 後四捨五入，約 200 公尺一格
CREATE TABLE data.accident_a2_cell (
    month        date NOT NULL,
    county_code  char(5) NOT NULL REFERENCES ref.county (code),
    town_code    char(8) REFERENCES ref.town (code),
    x            integer NOT NULL,
    y            integer NOT NULL,
    accidents    integer NOT NULL,
    injuries     integer NOT NULL,
    deaths       integer NOT NULL,
    PRIMARY KEY (month, county_code, x, y)
);
CREATE INDEX accident_a2_cell_town_idx ON data.accident_a2_cell (town_code, month);

ALTER TABLE data.accident_a2_national ADD COLUMN has_cells boolean NOT NULL DEFAULT false;

GRANT SELECT ON data.accident_a2_cell TO dashboard_reader;

-- +goose Down
ALTER TABLE data.accident_a2_national DROP COLUMN has_cells;
DROP TABLE data.accident_a2_cell;
