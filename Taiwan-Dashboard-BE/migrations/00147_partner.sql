-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
CREATE TABLE app.partner (
    id          bigserial PRIMARY KEY,
    name        text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    grp         text NOT NULL
                CHECK (grp IN ('founder', 'data', 'hosting', 'tech', 'support', 'referral', 'other')),
    description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 120),
    url         text NOT NULL DEFAULT '' CHECK (url = '' OR url ~ '^https://[^\s]{1,200}$'),
    logo        text NOT NULL DEFAULT ''
                CHECK (logo ~ '^(/partners/[a-z0-9-]{1,40}\.(png|svg|webp|jpg)|[0-9a-f]{32}\.(png|jpg))?$'),
    logo_round  boolean NOT NULL DEFAULT false,
    listed      boolean NOT NULL DEFAULT true,
    sort        integer NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE app.partner_badge (
    id            bigserial PRIMARY KEY,
    partner_id    bigint NOT NULL REFERENCES app.partner (id) ON DELETE RESTRICT,
    code          text NOT NULL UNIQUE CHECK (code ~ '^[A-HJ-NP-Z2-9]{12}$'),
    kind          text NOT NULL CHECK (kind IN ('ops', 'data', 'tech')),
    issued_at     timestamptz NOT NULL DEFAULT now(),
    revoked_at    timestamptz,
    revoke_reason text NOT NULL DEFAULT '' CHECK (char_length(revoke_reason) <= 200)
);
CREATE INDEX partner_badge_partner_idx ON app.partner_badge (partner_id);
CREATE UNIQUE INDEX partner_badge_active_kind ON app.partner_badge (partner_id, kind) WHERE revoked_at IS NULL;

CREATE TABLE app.partner_member (
    partner_id bigint NOT NULL REFERENCES app.partner (id) ON DELETE CASCADE,
    user_id    bigint NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (partner_id, user_id)
);
CREATE INDEX partner_member_user_idx ON app.partner_member (user_id);
ALTER TABLE app.partner_member ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.partner_member FORCE ROW LEVEL SECURITY;
CREATE POLICY owner_only ON app.partner_member
    USING (app.rls_bypass() OR user_id = app.current_user_id());

CREATE TABLE app.partner_application (
    id           bigserial PRIMARY KEY,
    user_id      bigint NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    name         text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    url          text NOT NULL CHECK (url ~ '^https://[^\s]{1,200}$'),
    kind         text NOT NULL CHECK (kind IN ('ops', 'data', 'tech')),
    description  text NOT NULL CHECK (char_length(description) BETWEEN 1 AND 1000),
    status       text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'withdrawn')),
    review_note  text NOT NULL DEFAULT '' CHECK (char_length(review_note) <= 500),
    partner_id   bigint REFERENCES app.partner (id) ON DELETE SET NULL,
    badge_code   text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    reviewed_at  timestamptz
);
CREATE INDEX partner_application_user_idx ON app.partner_application (user_id);
CREATE UNIQUE INDEX partner_application_one_pending ON app.partner_application (user_id) WHERE status = 'pending';
ALTER TABLE app.partner_application ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.partner_application FORCE ROW LEVEL SECURITY;
CREATE POLICY owner_only ON app.partner_application
    USING (app.rls_bypass() OR user_id = app.current_user_id());

INSERT INTO app.partner (name, grp, description, url, logo, logo_round, sort) VALUES
    ('雲際科技工作室', 'founder', '發起臺灣儀表板，負責網站的開發、資料整理與日常維護。',
     'https://cloudxact.com/', '/partners/cloudxact.svg', false, 10),
    ('Kevin', 'founder', '雲際科技工作室創辦人，學生開發者。',
     'https://kevin.com.tw/', '/partners/kevin.webp', true, 20),
    ('NothingHost', 'support', '支持臺灣儀表板的營運，協助網站持續提供免費的資料與服務。',
     'https://nothinghost.net/', '/partners/nothinghost.png', false, 30);

INSERT INTO app.partner_badge (partner_id, code, kind, issued_at)
SELECT id, 'ZPWFZJNREZPU', 'ops', '2026-12-10 00:00:00+08' FROM app.partner WHERE name = 'NothingHost';

INSERT INTO app.mail_template (key, name, sort, subject, body) VALUES
('partner_approved', '合作夥伴徽章核發', 120, '合作夥伴徽章已核發：{{.Partner}}', $m${{.Name}} 您好：

你申請的合作夥伴徽章已經通過審核。

合作夥伴：{{.Partner}}
合作類別：{{.Kind}}
徽章代碼：{{.Code}}{{if .Note}}
審核備註：{{.Note}}{{end}}

認證頁：
{{.Site}}/partners/badge/{{.Code}}

徽章圖檔和網頁代碼在合作夥伴專區：
{{.Site}}/me/partner

使用前請先看徽章使用規範：
{{.Site}}/partners/badge$m$),
('partner_rejected', '合作夥伴申請未通過', 130, '合作夥伴申請未通過：{{.Partner}}', $m${{.Name}} 您好：

你申請的合作夥伴徽章這次沒有通過審核。

原因：{{.Note}}

修改後可以在合作夥伴專區重新申請：
{{.Site}}/me/partner$m$);

-- +goose Down
DELETE FROM app.mail_template WHERE key IN ('partner_approved', 'partner_rejected');
DROP TABLE app.partner_application;
DROP TABLE app.partner_member;
DROP TABLE app.partner_badge;
DROP TABLE app.partner;
