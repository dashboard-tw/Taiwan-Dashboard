-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.partner_application
    ADD COLUMN org_type      text NOT NULL DEFAULT 'company'
        CHECK (org_type IN ('company', 'nonprofit', 'school', 'community', 'individual')),
    ADD COLUMN intro         text NOT NULL DEFAULT '' CHECK (char_length(intro) <= 300),
    ADD COLUMN contact_name  text NOT NULL DEFAULT '' CHECK (char_length(contact_name) <= 60),
    ADD COLUMN contact_title text NOT NULL DEFAULT '' CHECK (char_length(contact_title) <= 60),
    ADD COLUMN contact_phone text NOT NULL DEFAULT '' CHECK (contact_phone ~ '^[0-9+()# -]{0,30}$'),
    ADD COLUMN wants         text NOT NULL DEFAULT '' CHECK (char_length(wants) <= 1000),
    ADD COLUMN period        text NOT NULL DEFAULT 'long' CHECK (period IN ('long', 'term', 'once')),
    ADD COLUMN start_month   text NOT NULL DEFAULT '' CHECK (start_month ~ '^([0-9]{4}-(0[1-9]|1[0-2]))?$'),
    ADD COLUMN badge_url     text NOT NULL DEFAULT '' CHECK (badge_url = '' OR badge_url ~ '^https://[^\s]{1,200}$'),
    ADD COLUMN listed        boolean NOT NULL DEFAULT true,
    ADD COLUMN updated_at    timestamptz;

ALTER TABLE app.partner_application DROP CONSTRAINT partner_application_status_check;
ALTER TABLE app.partner_application ADD CONSTRAINT partner_application_status_check
    CHECK (status IN ('pending', 'needs_info', 'approved', 'rejected', 'withdrawn'));

DROP INDEX app.partner_application_one_pending;
CREATE UNIQUE INDEX partner_application_one_pending ON app.partner_application (user_id)
    WHERE status IN ('pending', 'needs_info');

-- +goose StatementBegin
INSERT INTO app.mail_template (key, name, sort, subject, body) VALUES
('partner_needs_info', '合作夥伴申請需要補充', 125, '合作夥伴申請需要補充資料：{{.Partner}}', $m${{.Name}} 您好：

你的合作夥伴申請需要補充資料：

{{.Note}}

請到合作夥伴專區修改後重新送出：
{{.Site}}/me/partner$m$);
-- +goose StatementEnd

-- +goose Down
DELETE FROM app.mail_template WHERE key = 'partner_needs_info';
UPDATE app.partner_application SET status = 'pending' WHERE status = 'needs_info';
DROP INDEX app.partner_application_one_pending;
CREATE UNIQUE INDEX partner_application_one_pending ON app.partner_application (user_id) WHERE status = 'pending';
ALTER TABLE app.partner_application DROP CONSTRAINT partner_application_status_check;
ALTER TABLE app.partner_application ADD CONSTRAINT partner_application_status_check
    CHECK (status IN ('pending', 'approved', 'rejected', 'withdrawn'));
ALTER TABLE app.partner_application
    DROP COLUMN org_type,
    DROP COLUMN intro,
    DROP COLUMN contact_name,
    DROP COLUMN contact_title,
    DROP COLUMN contact_phone,
    DROP COLUMN wants,
    DROP COLUMN period,
    DROP COLUMN start_month,
    DROP COLUMN badge_url,
    DROP COLUMN listed,
    DROP COLUMN updated_at;
