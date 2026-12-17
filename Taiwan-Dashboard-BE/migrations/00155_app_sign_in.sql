-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.session
    ADD COLUMN client       text NOT NULL DEFAULT 'web' CHECK (client IN ('web', 'ios', 'android')),
    ADD COLUMN refresh_hash bytea UNIQUE CHECK (length(refresh_hash) = 32);

CREATE TABLE app.app_access_token (
    token_hash  bytea PRIMARY KEY CHECK (length(token_hash) = 32),
    session_id  bigint NOT NULL REFERENCES app.session (id) ON DELETE CASCADE,
    expires_at  timestamptz NOT NULL
);
CREATE INDEX app_access_token_session_idx ON app.app_access_token (session_id);
CREATE INDEX app_access_token_expires_idx ON app.app_access_token (expires_at);

CREATE TABLE app.app_refresh_used (
    token_hash  bytea PRIMARY KEY CHECK (length(token_hash) = 32),
    session_id  bigint NOT NULL REFERENCES app.session (id) ON DELETE CASCADE
);
CREATE INDEX app_refresh_used_session_idx ON app.app_refresh_used (session_id);

CREATE TABLE app.app_auth_code (
    code_hash   bytea PRIMARY KEY CHECK (length(code_hash) = 32),
    user_id     bigint NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    challenge   text NOT NULL,
    client      text NOT NULL CHECK (client IN ('ios', 'android')),
    created     boolean NOT NULL,
    expires_at  timestamptz NOT NULL
);
CREATE INDEX app_auth_code_expires_idx ON app.app_auth_code (expires_at);

CREATE TABLE app.app_nonce (
    nonce_hash  bytea PRIMARY KEY CHECK (length(nonce_hash) = 32),
    expires_at  timestamptz NOT NULL
);
CREATE INDEX app_nonce_expires_idx ON app.app_nonce (expires_at);

ALTER TABLE app.oauth_login
    ADD COLUMN app_challenge text,
    ADD COLUMN app_client    text CHECK (app_client IN ('ios', 'android')),
    ADD COLUMN app_return    text CHECK (app_return IN ('scheme', 'link'));

CREATE TABLE app.user_preferences (
    user_id       bigint PRIMARY KEY REFERENCES app.users (id) ON DELETE CASCADE,
    county_code   text CHECK (county_code ~ '^\d{5}$'),
    hidden_topics text[] NOT NULL DEFAULT '{}',
    updated_at    timestamptz NOT NULL DEFAULT now(),
    updated_by    text NOT NULL CHECK (updated_by IN ('web', 'ios', 'android'))
);

ALTER TABLE app.push_device
    ADD COLUMN user_id bigint REFERENCES app.users (id) ON DELETE CASCADE;
CREATE INDEX push_device_user_idx ON app.push_device (user_id) WHERE user_id IS NOT NULL;

ALTER TABLE app.app_access_token ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.app_access_token FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.app_access_token USING (app.rls_bypass());
ALTER TABLE app.app_refresh_used ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.app_refresh_used FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.app_refresh_used USING (app.rls_bypass());
ALTER TABLE app.app_auth_code ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.app_auth_code FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.app_auth_code USING (app.rls_bypass());
ALTER TABLE app.app_nonce ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.app_nonce FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.app_nonce USING (app.rls_bypass());
ALTER TABLE app.user_preferences ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.user_preferences FORCE ROW LEVEL SECURITY;
CREATE POLICY owner_only ON app.user_preferences
    USING (app.rls_bypass() OR user_id = app.current_user_id());

-- +goose Down
DROP INDEX app.push_device_user_idx;
ALTER TABLE app.push_device DROP COLUMN user_id;
DROP TABLE app.user_preferences;
ALTER TABLE app.oauth_login DROP COLUMN app_return, DROP COLUMN app_client, DROP COLUMN app_challenge;
DROP TABLE app.app_nonce;
DROP TABLE app.app_auth_code;
DROP TABLE app.app_refresh_used;
DROP TABLE app.app_access_token;
DELETE FROM app.session WHERE client <> 'web';
ALTER TABLE app.session DROP COLUMN refresh_hash, DROP COLUMN client;
