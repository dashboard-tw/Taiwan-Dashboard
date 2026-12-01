-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 年底人口。projected 為 false 的年份是歷史實際值，三種情境相同
CREATE TABLE data.population_projection (
    scenario     text NOT NULL CHECK (scenario IN ('high', 'medium', 'low')),
    year         smallint NOT NULL,
    projected    boolean NOT NULL,
    total        bigint NOT NULL,
    age_0_14     bigint NOT NULL,
    age_15_64    bigint NOT NULL,
    age_65_plus  bigint NOT NULL,
    age_6        bigint NOT NULL,
    age_18       bigint NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (scenario, year)
);

GRANT SELECT ON data.population_projection TO dashboard_reader;

-- +goose Down
DROP TABLE data.population_projection;
