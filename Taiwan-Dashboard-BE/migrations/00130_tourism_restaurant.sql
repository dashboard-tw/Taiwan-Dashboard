-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

CREATE TABLE ref.tourism_restaurant (
    restaurant_id  text PRIMARY KEY,
    name           text NOT NULL,
    county_code    char(5) REFERENCES ref.county (code),
    town           text,
    address        text,
    phone          text,
    hours          text,
    geom           geometry(Point, 4326),
    first_seen_at  timestamptz NOT NULL DEFAULT now(),
    last_seen_at   timestamptz NOT NULL DEFAULT now()
);

GRANT SELECT ON ref.tourism_restaurant TO dashboard_reader;

-- +goose Down
DROP TABLE ref.tourism_restaurant;
