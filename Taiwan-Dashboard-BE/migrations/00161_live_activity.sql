-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
-- App 給的即時動態開始用 token，一台裝置一個
CREATE TABLE app.live_activity_start (
    device_id   uuid PRIMARY KEY REFERENCES app.push_device (id) ON DELETE CASCADE,
    token       text NOT NULL CHECK (length(token) BETWEEN 8 AND 4096),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- 每台裝置每個停水的即時動態
CREATE TABLE app.live_outage (
    device_id     uuid NOT NULL REFERENCES app.push_device (id) ON DELETE CASCADE,
    outage_id     text NOT NULL CHECK (length(outage_id) <= 200),
    activity_id   text CHECK (length(activity_id) <= 200),
    update_token  text CHECK (length(update_token) BETWEEN 8 AND 4096),
    state         jsonb NOT NULL DEFAULT '{}',
    status        text NOT NULL DEFAULT 'started' CHECK (status IN ('started', 'ended')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (device_id, outage_id)
);
CREATE INDEX live_outage_started_idx ON app.live_outage (device_id) WHERE status = 'started';

ALTER TABLE app.live_activity_start ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.live_activity_start FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.live_activity_start USING (app.rls_bypass());
ALTER TABLE app.live_outage ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.live_outage FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.live_outage USING (app.rls_bypass());
-- +goose Down
DROP TABLE app.live_outage;
DROP TABLE app.live_activity_start;
