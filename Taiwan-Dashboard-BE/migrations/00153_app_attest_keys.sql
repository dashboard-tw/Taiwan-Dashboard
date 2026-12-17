-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
CREATE TABLE app.attest_keys (
    key_id       bytea PRIMARY KEY CHECK (octet_length(key_id) = 32),
    public_key   bytea NOT NULL,
    environment  text NOT NULL CHECK (environment IN ('development', 'production')),
    counter      bigint NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    revoked_at   timestamptz
);

ALTER TABLE app.attest_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.attest_keys FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.attest_keys USING (app.rls_bypass());

-- +goose Down
DROP TABLE app.attest_keys;
