-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 每列一個場次，每次抓取整批換掉
CREATE TABLE data.culture_event (
    uid          text NOT NULL,
    seq          smallint NOT NULL,
    title        text NOT NULL,
    category     text NOT NULL,
    starts_at    timestamptz NOT NULL,
    ends_at      timestamptz NOT NULL,
    venue        text,
    address      text,
    county_code  char(5) REFERENCES ref.county (code),
    lon          float8,
    lat          float8,
    geom         geometry(Point, 4326) GENERATED ALWAYS AS (
                     CASE WHEN lon IS NULL OR lat IS NULL THEN NULL ELSE ST_SetSRID(ST_MakePoint(lon, lat), 4326) END) STORED,
    is_free      boolean NOT NULL,
    url          text,
    PRIMARY KEY (uid, seq)
);
CREATE INDEX culture_event_time_idx ON data.culture_event (starts_at, ends_at);
CREATE INDEX culture_event_county_idx ON data.culture_event (county_code);
CREATE INDEX culture_event_gix ON data.culture_event USING gist (geom);

GRANT SELECT ON data.culture_event TO dashboard_reader;

-- +goose Down
DROP TABLE data.culture_event;
