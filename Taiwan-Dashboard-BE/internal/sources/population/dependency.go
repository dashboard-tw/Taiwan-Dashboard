// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package population

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 內政部統計處「依賴人口比率─按區域別分」（data.gov.tw 14229），ym、ymt 是民國年月
const DefaultDependencyURL = "https://statis.moi.gov.tw/micst/webMain.aspx?sys=220&kind=21&type=1&funid=c0110202&cycle=41" +
	"&outmode=12&utf=1&compmode=0&outkind=3&fldlst=1111&codspc0=0,2,3,2,6,1,9,1,12,1,15,16,"

const dependencyMonths = 24

type DependencyRow struct {
	Month      time.Time
	County     string // 區域別總計 為全國
	Dependency float64
	Child      float64
	Elderly    float64
	Aging      float64
}

var dependencyMonthRe = regexp.MustCompile(`^(\d+)年\s*(\d+)月$`)

// ParseDependency keeps the monthly rows; yearly and year-to-date rows are skipped.
func ParseDependency(body []byte) ([]DependencyRow, []string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("read header: %w", err)
	}
	want := []string{"扶養比", "幼年人口依賴比", "老年人口依賴比", "老化指數"}
	if len(header) < len(want)+1 {
		return nil, nil, errors.New("依賴人口比率的欄位格式改變了")
	}
	for i, w := range want {
		if strings.TrimSpace(header[i+1]) != w {
			return nil, nil, errors.New("依賴人口比率的欄位格式改變了")
		}
	}
	var out []DependencyRow
	var warnings []string
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		parts := strings.Split(rec[0], "/")
		if len(parts) != 2 || len(rec) < len(want)+1 {
			continue
		}
		m := dependencyMonthRe.FindStringSubmatch(strings.TrimSpace(parts[0]))
		if m == nil {
			continue
		}
		roc, _ := strconv.Atoi(m[1])
		mon, _ := strconv.Atoi(m[2])
		if mon < 1 || mon > 12 {
			continue
		}
		var v [4]float64
		ok := true
		for i := range v {
			n, err := pipeline.ParseNumber(rec[i+1])
			if err != nil || n == nil {
				ok = false
				break
			}
			v[i] = *n
		}
		if !ok {
			warnings = append(warnings, fmt.Sprintf("「%s」的數值無法辨識", rec[0]))
			continue
		}
		out = append(out, DependencyRow{
			Month:  time.Date(roc+1911, time.Month(mon), 1, 0, 0, 0, 0, pipeline.Taipei),
			County: strings.TrimSpace(parts[1]), Dependency: v[0], Child: v[1], Elderly: v[2], Aging: v[3],
		})
	}
	return out, warnings, nil
}

type DependencyPipeline struct {
	URL string
}

func (p *DependencyPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "dependency",
		Name:         "各縣市扶養比與老化指數",
		SourceAgency: "內政部統計處",
		SourceURL:    "https://data.gov.tw/dataset/14229",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   81 * 24 * time.Hour,
	}
}

func (p *DependencyPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	now := env.Now().In(pipeline.Taipei)
	from := now.AddDate(0, -dependencyMonths, 0)
	url := fmt.Sprintf("%s&ym=%d%02d&ymt=%d%02d", p.URL, from.Year()-1911, int(from.Month()), now.Year()-1911, int(now.Month()))
	body, err := env.Fetch.Get(ctx, url, url)
	if err != nil {
		return res, err
	}
	rows, warnings, err := ParseDependency(body)
	if err != nil {
		return res, err
	}
	res.Warnings = warnings
	res.RowsFetched = len(rows)
	if len(rows) == 0 {
		return res, errors.New("依賴人口比率是空的")
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var data [][]any
	var latest time.Time
	unknown := map[string]bool{}
	for _, r := range rows {
		area := "TW"
		if r.County != "區域別總計" {
			code, ok := counties.Code(r.County)
			if !ok {
				if !unknown[r.County] {
					unknown[r.County] = true
					res.Warnf("縣市「%s」對不到縣市代碼", r.County)
				}
				continue
			}
			area = code
		}
		data = append(data, []any{r.Month.Format(time.DateOnly), area, r.Dependency, r.Child, r.Elderly, r.Aging})
		if r.Month.After(latest) {
			latest = r.Month
		}
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.dependency_month (month, area, dependency_ratio, child_ratio, elderly_ratio, aging_index) VALUES`, data,
		`ON CONFLICT (month, area) DO UPDATE SET dependency_ratio = EXCLUDED.dependency_ratio, child_ratio = EXCLUDED.child_ratio,
			elderly_ratio = EXCLUDED.elderly_ratio, aging_index = EXCLUDED.aging_index, ingested_at = now()
		WHERE (data.dependency_month.dependency_ratio, data.dependency_month.child_ratio,
		       data.dependency_month.elderly_ratio, data.dependency_month.aging_index)
		      IS DISTINCT FROM (EXCLUDED.dependency_ratio, EXCLUDED.child_ratio, EXCLUDED.elderly_ratio, EXCLUDED.aging_index)`)
	if err != nil {
		return res, fmt.Errorf("upsert dependency: %w", err)
	}
	res.RowsInserted = n
	res.ObserveTime(latest.AddDate(0, 1, -1))
	return res, tx.Commit()
}
