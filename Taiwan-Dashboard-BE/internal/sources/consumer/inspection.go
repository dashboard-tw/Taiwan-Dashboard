// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package consumer

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultInspectionURL = "https://data.bsmi.gov.tw/opendata/download/313000000G-000012-079.action"

// 保留最近三年
const inspectionMonths = 36

type Inspection struct {
	Date                           time.Time
	County, Unit, CaseType, Dealer string
	Product                        string
	Violation                      *bool
}

type inspectionXML struct {
	Rows []struct {
		Unit      string `xml:"檢查單位"`
		CaseType  string `xml:"案件類型"`
		Dealer    string `xml:"經銷商名稱"`
		Address   string `xml:"經銷商地址"`
		Date      string `xml:"檢查日期"`
		Product   string `xml:"商品名稱"`
		Violation string `xml:"是否涉違規"`
		County    string `xml:"縣市別"`
	} `xml:"row"`
}

func ParseInspection(body []byte, counties *pipeline.Counties) ([]Inspection, error) {
	var doc inspectionXML
	if err := xml.NewDecoder(bytes.NewReader(pipeline.StripBOM(body))).Decode(&doc); err != nil {
		return nil, fmt.Errorf("市場監督檢查案件：%w", err)
	}
	var out []Inspection
	for _, r := range doc.Rows {
		d, err := time.ParseInLocation("20060102", strings.TrimSpace(r.Date), pipeline.Taipei)
		if err != nil {
			continue
		}
		x := Inspection{Date: d, Unit: pipeline.Truncate(oneLine(r.Unit), 100), CaseType: pipeline.Truncate(oneLine(r.CaseType), 50),
			Dealer: pipeline.Truncate(oneLine(r.Dealer), 200), Product: pipeline.Truncate(oneLine(r.Product), 200)}
		if x.Product == "" {
			continue
		}
		switch strings.TrimSpace(r.Violation) {
		case "是":
			v := true
			x.Violation = &v
		case "否":
			v := false
			x.Violation = &v
		}
		name := strings.TrimPrefix(pipeline.NormalizeCountyText(r.County), "臺灣省")
		if c, ok := counties.Code(name); ok {
			x.County = c
		} else if c, ok := counties.CodeFromAddress(r.Address); ok {
			x.County = c
		}
		out = append(out, x)
	}
	return out, nil
}

type InspectionPipeline struct{ URL string }

func (p *InspectionPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "product_inspection",
		Name:         "市售商品檢查",
		SourceAgency: "經濟部標準檢驗局",
		SourceURL:    "https://data.gov.tw/dataset/96320",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   75 * 24 * time.Hour,
	}
}

func monthOf(t time.Time) string {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly)
}

func (p *InspectionPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	list, err := ParseInspection(body, counties)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	if len(list) == 0 {
		return res, errors.New("市場監督檢查案件是空的")
	}
	now := env.Now().In(pipeline.Taipei)
	since := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, pipeline.Taipei).AddDate(0, -inspectionMonths, 0)
	monthSet := map[string]bool{}
	var rows [][]any
	for _, x := range list {
		if x.Date.Before(since) || x.Date.After(now) {
			continue
		}
		monthSet[monthOf(x.Date)] = true
		rows = append(rows, []any{x.Date.Format(time.DateOnly), pipeline.NullIfEmpty(x.County), pipeline.NullIfEmpty(x.Unit),
			pipeline.NullIfEmpty(x.CaseType), pipeline.NullIfEmpty(x.Dealer), x.Product, x.Violation})
		res.ObserveTime(x.Date)
	}
	if len(rows) == 0 {
		return res, errors.New("市場監督檢查案件沒有近期資料")
	}
	months := make([]string, 0, len(monthSet))
	for m := range monthSet {
		months = append(months, m)
	}
	sort.Strings(months)

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.product_inspection
		WHERE inspected_on < $1 OR date_trunc('month', inspected_on)::date = ANY($2::date[])`,
		since.Format(time.DateOnly), "{"+strings.Join(months, ",")+"}"); err != nil {
		return res, err
	}
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.product_inspection (inspected_on, county_code, unit, case_type, dealer, product, violation) VALUES`,
		rows, "")
	if err != nil {
		return res, fmt.Errorf("insert data.product_inspection: %w", err)
	}
	return res, tx.Commit()
}
