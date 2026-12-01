-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
CREATE TABLE app.api_usage_warning (
    user_id  bigint NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    day      date NOT NULL,
    PRIMARY KEY (user_id, day)
);

ALTER TABLE app.api_usage_warning ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.api_usage_warning FORCE ROW LEVEL SECURITY;
CREATE POLICY owner_only ON app.api_usage_warning
    USING (app.rls_bypass() OR user_id = app.current_user_id());

-- +goose Down
DROP TABLE app.api_usage_warning;
