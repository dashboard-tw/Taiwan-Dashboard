-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
-- 每台裝置的每日早報設定。at_minute 是臺灣時間從 0 點起的分鐘數
CREATE TABLE app.push_digest (
    device_id   uuid PRIMARY KEY REFERENCES app.push_device (id) ON DELETE CASCADE,
    enabled     boolean NOT NULL DEFAULT false,
    at_minute   smallint NOT NULL CHECK (at_minute BETWEEN 0 AND 1410 AND at_minute % 30 = 0),
    slugs       text[] NOT NULL DEFAULT '{}' CHECK (cardinality(slugs) <= 5),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX push_digest_due_idx ON app.push_digest (at_minute) WHERE enabled;
ALTER TABLE app.push_digest ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.push_digest FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.push_digest USING (app.rls_bypass());
-- +goose Down
DROP TABLE app.push_digest;
