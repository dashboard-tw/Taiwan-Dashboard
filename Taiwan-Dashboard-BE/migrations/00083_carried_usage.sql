-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

CREATE TABLE app.carried_usage (
    identity_hash bytea NOT NULL CHECK (length(identity_hash) = 32),
    day           date NOT NULL,
    requests      integer NOT NULL DEFAULT 0,
    bytes         bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (identity_hash, day)
);

-- +goose Down

DROP TABLE app.carried_usage;
