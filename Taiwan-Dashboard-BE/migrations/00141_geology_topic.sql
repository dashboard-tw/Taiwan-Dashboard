-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- 新頁面：地質
ALTER TABLE app.component DROP CONSTRAINT component_topic_check;
ALTER TABLE app.component ADD CONSTRAINT component_topic_check
    CHECK (topic IN ('aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather', 'warning', 'traffic', 'resources',
                     'population', 'tourism', 'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food', 'fire',
                     'housing', 'disease', 'aviation', 'economy', 'animal', 'forecast', 'health', 'ocean', 'flood',
                     'fuel', 'power-use', 'education', 'crime', 'labor', 'finance', 'facility', 'building', 'welfare',
                     'death', 'trade', 'election', 'closure', 'er', 'farming', 'geology'));

-- +goose Down
UPDATE app.component SET topic = 'earthquake' WHERE topic = 'geology';
ALTER TABLE app.component DROP CONSTRAINT component_topic_check;
ALTER TABLE app.component ADD CONSTRAINT component_topic_check
    CHECK (topic IN ('aqi', 'reservoir', 'power', 'outage', 'earthquake', 'weather', 'warning', 'traffic', 'resources',
                     'population', 'tourism', 'rail', 'bike', 'safety', 'family', 'sustain', 'agri', 'food', 'fire',
                     'housing', 'disease', 'aviation', 'economy', 'animal', 'forecast', 'health', 'ocean', 'flood',
                     'fuel', 'power-use', 'education', 'crime', 'labor', 'finance', 'facility', 'building', 'welfare',
                     'death', 'trade', 'election', 'closure', 'er', 'farming'));
