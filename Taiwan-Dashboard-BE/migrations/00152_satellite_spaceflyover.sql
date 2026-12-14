-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                    WHERE table_schema = 'data' AND table_name = 'satellite_cat' AND column_name = 'decay_date') THEN
        ALTER TABLE data.satellite_cat ADD COLUMN decay_date date;
    END IF;
END $$;
-- +goose StatementEnd

UPDATE app.dataset
   SET source_agency = 'SpaceFlyover',
       source_url = 'https://spaceflyover.com/',
       license = 'SpaceFlyover 提供，經本站整理'
 WHERE id IN ('satellite_gp', 'satellite_cat');

-- +goose Down
SELECT 1;
