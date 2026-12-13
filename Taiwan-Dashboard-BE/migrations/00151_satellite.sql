-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

CREATE TABLE data.satellite_gp (
    norad_id         integer PRIMARY KEY,
    name             text NOT NULL,
    object_id        text,
    epoch            timestamptz NOT NULL,
    mean_motion      double precision NOT NULL,
    eccentricity     double precision NOT NULL,
    inclination      double precision NOT NULL,
    raan             double precision NOT NULL,
    arg_perigee      double precision NOT NULL,
    mean_anomaly     double precision NOT NULL,
    bstar            double precision NOT NULL,
    mean_motion_dot  double precision NOT NULL,
    mean_motion_ddot double precision NOT NULL,
    ingested_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE data.satellite_cat (
    norad_id    integer PRIMARY KEY,
    name        text NOT NULL,
    object_id   text,
    object_type text NOT NULL,
    ops_status  text,
    owner       text NOT NULL,
    launch_date date,
    launch_site text,
    period_min  real,
    inclination real,
    apogee_km   integer,
    perigee_km  integer,
    ingested_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX satellite_cat_owner_idx ON data.satellite_cat (owner);

GRANT SELECT ON data.satellite_gp, data.satellite_cat TO dashboard_reader;

ALTER TABLE app.component DROP CONSTRAINT component_topic_check;
ALTER TABLE app.component ADD CONSTRAINT component_topic_check
    CHECK (topic IN ('aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather', 'warning', 'traffic', 'resources',
                     'population', 'tourism', 'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food', 'fire',
                     'housing', 'disease', 'aviation', 'economy', 'animal', 'forecast', 'health', 'ocean', 'flood',
                     'fuel', 'power-use', 'education', 'crime', 'labor', 'finance', 'facility', 'building', 'welfare',
                     'death', 'trade', 'election', 'closure', 'er', 'farming', 'geology', 'satellite'));

-- +goose Down
UPDATE app.component SET topic = 'ocean' WHERE topic = 'satellite';
ALTER TABLE app.component DROP CONSTRAINT component_topic_check;
ALTER TABLE app.component ADD CONSTRAINT component_topic_check
    CHECK (topic IN ('aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather', 'warning', 'traffic', 'resources',
                     'population', 'tourism', 'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food', 'fire',
                     'housing', 'disease', 'aviation', 'economy', 'animal', 'forecast', 'health', 'ocean', 'flood',
                     'fuel', 'power-use', 'education', 'crime', 'labor', 'finance', 'facility', 'building', 'welfare',
                     'death', 'trade', 'election', 'closure', 'er', 'farming', 'geology'));
DROP TABLE data.satellite_cat;
DROP TABLE data.satellite_gp;
