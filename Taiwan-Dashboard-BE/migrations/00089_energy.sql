-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

CREATE TABLE data.crude_oil_price (
    day             date NOT NULL,
    benchmark       text NOT NULL CHECK (benchmark IN ('wti', 'dubai', 'brent')),
    usd_per_barrel  numeric(8, 2) NOT NULL,
    ingested_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (day, benchmark)
);

-- 單位是千公噸油當量。sector 與 fuel 各自加總等於國內能源消費
CREATE TABLE data.energy_consumption_month (
    month        date NOT NULL,
    breakdown    text NOT NULL CHECK (breakdown IN ('sector', 'fuel')),
    item         text NOT NULL,
    ktoe         numeric(14, 3) NOT NULL,
    ingested_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (month, breakdown, item)
);

GRANT SELECT ON data.crude_oil_price, data.energy_consumption_month TO dashboard_reader;

-- +goose Down
DROP TABLE data.energy_consumption_month;
DROP TABLE data.crude_oil_price;
