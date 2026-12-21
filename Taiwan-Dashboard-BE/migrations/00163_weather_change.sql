-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
ALTER TABLE app.push_template DROP CONSTRAINT push_template_trigger_check;
ALTER TABLE app.push_template ADD CONSTRAINT push_template_trigger_check
    CHECK (trigger IN ('new_item', 'threshold', 'change', 'weather_change'));
SELECT set_config('app.rls_bypass', 'on', true);
INSERT INTO app.push_template (key, name, description, component_slug, dataset_id, trigger, scope,
       cooldown_minutes, title_template, body_template, enabled)
VALUES ('weather-change', '天氣變化', '明天變熱、變冷或下雨時通知', '', '', 'weather_change', 'county',
        0, '明天天氣變化', '{county}明天的天氣跟今天不一樣。', true)
ON CONFLICT (key) DO NOTHING;
-- +goose Down
SELECT set_config('app.rls_bypass', 'on', true);
DELETE FROM app.push_template WHERE trigger = 'weather_change';
ALTER TABLE app.push_template DROP CONSTRAINT push_template_trigger_check;
ALTER TABLE app.push_template ADD CONSTRAINT push_template_trigger_check
    CHECK (trigger IN ('new_item', 'threshold', 'change'));
