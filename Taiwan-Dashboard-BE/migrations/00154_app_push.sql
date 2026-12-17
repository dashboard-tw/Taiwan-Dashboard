-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
CREATE TABLE app.push_template (
    id               bigserial PRIMARY KEY,
    key              text NOT NULL UNIQUE CHECK (key ~ '^[a-z0-9][a-z0-9-]{1,39}$'),
    name             text NOT NULL CHECK (name <> ''),
    description      text NOT NULL DEFAULT '',
    component_slug   text NOT NULL,
    dataset_id       text NOT NULL,
    trigger          text NOT NULL CHECK (trigger IN ('new_item', 'threshold', 'change')),
    scope            text NOT NULL CHECK (scope IN ('national', 'county')),
    direction        text CHECK (direction IN ('up', 'down')),
    threshold        double precision,
    threshold_min    double precision,
    threshold_max    double precision,
    custom_threshold boolean NOT NULL DEFAULT false,
    cooldown_minutes integer NOT NULL DEFAULT 180 CHECK (cooldown_minutes BETWEEN 0 AND 10080),
    title_template   text NOT NULL,
    body_template    text NOT NULL,
    enabled          boolean NOT NULL DEFAULT false,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CHECK (trigger <> 'threshold' OR (direction IS NOT NULL AND threshold IS NOT NULL)),
    CHECK (NOT custom_threshold OR (trigger = 'threshold' AND threshold_min IS NOT NULL AND threshold_max IS NOT NULL
                                   AND threshold_min <= threshold AND threshold <= threshold_max))
);
CREATE INDEX ON app.push_template (dataset_id) WHERE enabled;

CREATE TABLE app.push_snapshot (
    template_id bigint PRIMARY KEY REFERENCES app.push_template (id) ON DELETE CASCADE,
    state       jsonb NOT NULL,
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE app.push_device (
    id           uuid PRIMARY KEY,
    platform     text NOT NULL CHECK (platform IN ('ios', 'android')),
    token        text NOT NULL UNIQUE CHECK (length(token) BETWEEN 8 AND 4096),
    sandbox      boolean NOT NULL DEFAULT false,
    app_version  text NOT NULL DEFAULT '' CHECK (length(app_version) <= 40),
    locale       text NOT NULL DEFAULT '' CHECK (length(locale) <= 20),
    county_code  text CHECK (county_code ~ '^\d{5}$'),
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON app.push_device (last_seen_at);

CREATE TABLE app.push_subscription (
    device_id   uuid NOT NULL REFERENCES app.push_device (id) ON DELETE CASCADE,
    template_id bigint NOT NULL REFERENCES app.push_template (id) ON DELETE CASCADE,
    threshold   double precision,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (device_id, template_id)
);
CREATE INDEX ON app.push_subscription (template_id);

CREATE TABLE app.push_delivery (
    id              bigserial PRIMARY KEY,
    device_id       uuid REFERENCES app.push_device (id) ON DELETE SET NULL,
    template_id     bigint REFERENCES app.push_template (id) ON DELETE SET NULL,
    template_key    text NOT NULL DEFAULT '',
    event_key       text NOT NULL,
    county_code     text NOT NULL DEFAULT '',
    title           text NOT NULL,
    body            text NOT NULL,
    status          text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sending', 'sent', 'failed')),
    attempts        integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    locked_at       timestamptz,
    last_error      text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    sent_at         timestamptz,
    UNIQUE (device_id, event_key)
);
CREATE INDEX ON app.push_delivery (status, next_attempt_at) WHERE status IN ('pending', 'sending');
CREATE INDEX ON app.push_delivery (device_id, template_id, county_code, created_at);
CREATE INDEX ON app.push_delivery (created_at);

CREATE TABLE app.app_diagnostic (
    id           bigserial PRIMARY KEY,
    kind         text NOT NULL CHECK (kind IN ('diagnostic', 'metric')),
    app_version  text NOT NULL CHECK (length(app_version) <= 40),
    os_version   text NOT NULL CHECK (length(os_version) <= 60),
    device_model text NOT NULL CHECK (length(device_model) <= 60),
    crashes      integer NOT NULL DEFAULT 0,
    hangs        integer NOT NULL DEFAULT 0,
    payload_gz   bytea NOT NULL,
    size         integer NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON app.app_diagnostic (created_at);

ALTER TABLE app.push_template ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.push_template FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.push_template USING (app.rls_bypass());
ALTER TABLE app.push_snapshot ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.push_snapshot FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.push_snapshot USING (app.rls_bypass());
ALTER TABLE app.push_device ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.push_device FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.push_device USING (app.rls_bypass());
ALTER TABLE app.push_subscription ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.push_subscription FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.push_subscription USING (app.rls_bypass());
ALTER TABLE app.push_delivery ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.push_delivery FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.push_delivery USING (app.rls_bypass());
ALTER TABLE app.app_diagnostic ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.app_diagnostic FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.app_diagnostic USING (app.rls_bypass());

-- +goose Down
DROP TABLE app.app_diagnostic;
DROP TABLE app.push_delivery;
DROP TABLE app.push_subscription;
DROP TABLE app.push_device;
DROP TABLE app.push_snapshot;
DROP TABLE app.push_template;
