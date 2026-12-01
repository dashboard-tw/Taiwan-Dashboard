-- 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
-- Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
-- SPDX-License-Identifier: AGPL-3.0-only

-- +goose Up

-- year：西元年，為該年 1 到 12 月的全年統計
-- population：圖書館服務轄區人口數
CREATE TABLE data.library_county (
    year              smallint NOT NULL,
    county_code       char(5)  NOT NULL REFERENCES ref.county (code),
    libraries         integer,
    population        integer  NOT NULL,
    books             bigint,
    borrowers         bigint,
    loans             bigint   NOT NULL,
    ebook_loans       bigint,
    events            integer,
    event_attendance  bigint,
    PRIMARY KEY (year, county_code)
);

GRANT SELECT ON data.library_county TO dashboard_reader;

-- +goose Down
DROP TABLE data.library_county;
