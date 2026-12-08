// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package snapshot 登記用 migration 匯入的固定圖資，並確認資料表有資料。
package snapshot

import (
	"context"
	"fmt"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

type Pipeline struct {
	Info  pipeline.Dataset
	Table string
	Date  time.Time // 圖資的版本日期
}

func (p *Pipeline) Dataset() pipeline.Dataset { return p.Info }

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	var n int
	if err := env.DB.QueryRowContext(ctx, `SELECT count(*) FROM `+p.Table).Scan(&n); err != nil {
		return res, err
	}
	if n == 0 {
		return res, fmt.Errorf("%s 沒有資料", p.Table)
	}
	res.RowsFetched = n
	res.ObserveTime(p.Date)
	return res, nil
}

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, pipeline.Taipei)
}

const year = 365 * 24 * time.Hour

func All() []*Pipeline {
	return []*Pipeline{
		{Info: pipeline.Dataset{
			ID: "debris_stream", Name: "土石流潛勢溪流與影響範圍", SourceAgency: "農業部農村發展及水土保持署",
			SourceURL: "https://data.gov.tw/dataset/176524", UpdateFreq: year, StaleAfter: 3 * year,
		}, Table: "ref.debris_stream", Date: day(2026, 1, 26)},
		{Info: pipeline.Dataset{
			ID: "landslide_large", Name: "大規模崩塌潛勢區", SourceAgency: "農業部農村發展及水土保持署",
			SourceURL: "https://data.gov.tw/dataset/176527", UpdateFreq: year, StaleAfter: 3 * year,
		}, Table: "ref.landslide_large", Date: day(2026, 1, 14)},
		{Info: pipeline.Dataset{
			ID: "geology_250k", Name: "25 萬分之一地質圖地層與斷層", SourceAgency: "經濟部地質調查及礦業管理中心",
			SourceURL: "https://www.geologycloud.tw/", UpdateFreq: 5 * year, StaleAfter: 20 * year,
		}, Table: "ref.geology_unit", Date: day(2026, 12, 9)},
	}
}
