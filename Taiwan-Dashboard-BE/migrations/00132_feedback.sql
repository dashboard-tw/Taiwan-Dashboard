-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
CREATE TABLE app.feedback (
    id           bigserial PRIMARY KEY,
    kind         text NOT NULL CHECK (kind IN ('want', 'issue')),
    user_id      bigint NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    title        text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 60),
    body         text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 1000),
    component    text NOT NULL DEFAULT '' CHECK (component ~ '^[a-z0-9-]{0,80}$'),
    anonymous    boolean NOT NULL DEFAULT false,
    status       text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'forwarded', 'replied', 'done', 'declined')),
    forwarded_to text[] NOT NULL DEFAULT '{}' CHECK (cardinality(forwarded_to) <= 10),
    forwarded_at timestamptz,
    reply        text NOT NULL DEFAULT '' CHECK (char_length(reply) <= 1000),
    replied_at   timestamptz,
    hidden_at    timestamptz,
    hidden_note  text NOT NULL DEFAULT '' CHECK (char_length(hidden_note) <= 200),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CHECK (kind = 'want' OR component <> ''),
    CHECK (status <> 'forwarded' OR cardinality(forwarded_to) > 0)
);

CREATE INDEX feedback_user_idx ON app.feedback (user_id, created_at DESC);
CREATE INDEX feedback_public_idx ON app.feedback (kind, id DESC) WHERE hidden_at IS NULL;

ALTER TABLE app.feedback ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.feedback FORCE ROW LEVEL SECURITY;
CREATE POLICY owner_only ON app.feedback
    USING (app.rls_bypass() OR user_id = app.current_user_id());

CREATE TABLE app.feedback_vote (
    feedback_id  bigint NOT NULL REFERENCES app.feedback (id) ON DELETE CASCADE,
    user_id      bigint NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (feedback_id, user_id)
);

CREATE INDEX feedback_vote_user_idx ON app.feedback_vote (user_id);

ALTER TABLE app.feedback_vote ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.feedback_vote FORCE ROW LEVEL SECURITY;
CREATE POLICY owner_only ON app.feedback_vote
    USING (app.rls_bypass() OR user_id = app.current_user_id());

-- +goose StatementBegin
INSERT INTO app.mail_template (key, name, sort, subject, body) VALUES
('feedback_replied', '意見已回覆', 100, '臺灣儀表板回覆了你的意見：{{.Title}}', $m${{.Name}} 您好：

你在互動專區提出的「{{.Title}}」有新的回覆：

{{.Reply}}

查看完整內容：
{{.Link}}$m$);
-- +goose StatementEnd

UPDATE app.notify_channel SET events = array_append(events, 'feedback_submitted')
 WHERE 'app_submitted' = ANY (events) AND NOT 'feedback_submitted' = ANY (events);

-- +goose Down
UPDATE app.notify_channel SET events = array_remove(events, 'feedback_submitted');
DELETE FROM app.mail_template WHERE key = 'feedback_replied';
DROP TABLE app.feedback_vote;
DROP TABLE app.feedback;
