-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.feedback
    ADD COLUMN dataset_name     text NOT NULL DEFAULT '' CHECK (char_length(dataset_name) <= 100),
    ADD COLUMN data_fields      text NOT NULL DEFAULT '' CHECK (char_length(data_fields) <= 500),
    ADD COLUMN suggested_agency text NOT NULL DEFAULT '' CHECK (char_length(suggested_agency) <= 40),
    ADD COLUMN identity         text NOT NULL DEFAULT '' CHECK (char_length(identity) <= 20),
    ADD COLUMN industry         text NOT NULL DEFAULT '' CHECK (char_length(industry) <= 60),
    ADD COLUMN views            integer NOT NULL DEFAULT 0;

UPDATE app.mail_template SET body = replace(body, '你在互動專區提出的', '你在意見交流提出的')
 WHERE key = 'feedback_replied';

ALTER TABLE app.users
    ADD COLUMN reply_signature text NOT NULL DEFAULT '' CHECK (char_length(reply_signature) <= 30);

CREATE TABLE app.feedback_reply (
    id          bigserial PRIMARY KEY,
    feedback_id bigint NOT NULL REFERENCES app.feedback (id) ON DELETE CASCADE,
    author_id   bigint REFERENCES app.users (id) ON DELETE SET NULL,
    signature   text NOT NULL CHECK (char_length(signature) BETWEEN 1 AND 30),
    body        text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 1000),
    created_at  timestamptz NOT NULL DEFAULT now(),
    edited_at   timestamptz,
    hidden_at   timestamptz
);

CREATE INDEX feedback_reply_feedback_idx ON app.feedback_reply (feedback_id, id);

ALTER TABLE app.feedback_reply ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.feedback_reply FORCE ROW LEVEL SECURITY;
CREATE POLICY system_only ON app.feedback_reply USING (app.rls_bypass());

INSERT INTO app.feedback_reply (feedback_id, signature, body, created_at)
SELECT id, '臺灣儀表板', reply, coalesce(replied_at, updated_at) FROM app.feedback WHERE reply <> '';

ALTER TABLE app.feedback DROP COLUMN reply;

-- +goose Down
ALTER TABLE app.feedback ADD COLUMN reply text NOT NULL DEFAULT '' CHECK (char_length(reply) <= 1000);
UPDATE app.feedback f SET reply = r.body
  FROM (SELECT DISTINCT ON (feedback_id) feedback_id, body FROM app.feedback_reply
         WHERE hidden_at IS NULL ORDER BY feedback_id, id DESC) r
 WHERE r.feedback_id = f.id;
DROP TABLE app.feedback_reply;
ALTER TABLE app.users DROP COLUMN reply_signature;
UPDATE app.mail_template SET body = replace(body, '你在意見交流提出的', '你在互動專區提出的')
 WHERE key = 'feedback_replied';
ALTER TABLE app.feedback
    DROP COLUMN dataset_name,
    DROP COLUMN data_fields,
    DROP COLUMN suggested_agency,
    DROP COLUMN identity,
    DROP COLUMN industry,
    DROP COLUMN views;
