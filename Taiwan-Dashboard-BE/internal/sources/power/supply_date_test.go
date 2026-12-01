// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package power

import (
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

func TestForecastROCDates(t *testing.T) {
	body := []byte("\ufeff日期,預估淨尖峰供電能力(萬瓩),預估瞬時尖峰負載(萬瓩),預估尖峰備轉容量(萬瓩),預估尖峰備轉容量率(%),備註\n" +
		"1151221,3500.0,3206.3,293.7,9.16,0\n1160101,3671.1,3259.9,411.2,12.61,0\n")
	rows, warnings, err := ParseForecastCSV(body)
	if err != nil || len(warnings) != 0 || len(rows) != 2 {
		t.Fatalf("rows=%+v warnings=%v err=%v", rows, warnings, err)
	}
	if !rows[0].Date.Equal(time.Date(2026, 12, 21, 0, 0, 0, 0, pipeline.Taipei)) ||
		!rows[1].Date.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, pipeline.Taipei)) || *rows[1].NetPeakCapMW != 36711 {
		t.Errorf("rows = %+v %+v", rows[0], rows[1])
	}
}
