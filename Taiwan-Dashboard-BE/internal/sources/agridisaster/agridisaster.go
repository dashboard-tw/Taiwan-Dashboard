// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package agridisaster 抓農業部農糧署的農作物災害損失年報。
package agridisaster

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// data.gov.tw 113948
const (
	DefaultIndexURL = "https://data.moa.gov.tw/Service/OpenData/agrstat_office_result.aspx?report_code=1140-00-01&IsTransData=1&UnitId=G97"
	DefaultFileURL  = "https://agrstat.moa.gov.tw/moasdweb/inquire/AdminStatReport.ashx"
	fileHost        = "agrstat.moa.gov.tw"
)

type Loss struct {
	Disaster   string
	Kind       string
	CountyCode string
	Crop       string
	Month      *int
	AreaHa     float64
	LossAreaHa float64
	Tons       float64
	ValueK     float64
}

// Kind 依災害名稱分類。
func Kind(name string) string {
	rules := []struct{ kind, words string }{
		{"颱風", "颱風"},
		{"寒害", "寒流 低溫 寒害 霜 雪"},
		{"豪雨", "豪雨 雨害 霪雨 鋒面 西南氣流"},
		{"乾旱", "乾旱 旱災"},
		{"高溫", "高溫"},
		{"強風", "強風 龍捲風"},
		{"冰雹", "冰雹"},
		{"地震", "地震"},
	}
	for _, r := range rules {
		for _, w := range strings.Fields(r.words) {
			if strings.Contains(name, w) {
				return r.kind
			}
		}
	}
	return "其他"
}

// eachODSRow 逐列讀 ODS 所有工作表。
func eachODSRow(body []byte, fn func(cells []string) error) error {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return fmt.Errorf("不是 ODS：%w", err)
	}
	var content *zip.File
	for _, f := range zr.File {
		if f.Name == "content.xml" {
			content = f
		}
	}
	if content == nil {
		return errors.New("ODS 裡沒有 content.xml")
	}
	rc, err := content.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	d := xml.NewDecoder(rc)
	var row []string
	var text strings.Builder
	inCell, repeat := false, 1
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "table-row":
				row = row[:0]
			case "table-cell", "covered-table-cell":
				inCell, repeat = true, 1
				text.Reset()
				for _, a := range t.Attr {
					if a.Name.Local == "number-columns-repeated" {
						if n, err := strconv.Atoi(a.Value); err == nil && n > 1 {
							repeat = min(n, 16)
						}
					}
				}
			}
		case xml.CharData:
			if inCell {
				text.Write(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "table-cell", "covered-table-cell":
				v := strings.TrimSpace(text.String())
				for range repeat {
					row = append(row, v)
				}
				inCell = false
			case "table-row":
				if err := fn(row); err != nil {
					return err
				}
			}
		}
	}
}

func leadingInt(s string) *int {
	s = strings.TrimSpace(s)
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	n, err := strconv.Atoi(s[:i])
	if err != nil || n < 1 || n > 12 {
		return nil
	}
	return &n
}

// Parse 讀一年的農作物災害損失表，同一災害、縣市、作物的列加總。total 是表上的總計價值。
func Parse(body []byte, counties *pipeline.Counties) (rows []Loss, total *float64, unknown []string, err error) {
	type key struct{ disaster, county, crop string }
	idx := map[key]int{}
	sawHeader := false
	disaster, county := "", ""
	countyKnown := false
	seenUnknown := map[string]bool{}
	err = eachODSRow(body, func(c []string) error {
		for len(c) < 10 {
			c = append(c, "")
		}
		switch {
		case c[2] == "災害別":
			if !strings.HasPrefix(c[3], "發生日期") || !strings.Contains(c[8], "估") {
				return errors.New("農作物災害損失的欄位格式改變了")
			}
			sawHeader = true
			return nil
		case c[1] == "總計":
			v, err := pipeline.ParseNumber(c[9])
			if err != nil {
				return fmt.Errorf("總計：%w", err)
			}
			total = v
			return nil
		case c[1] == "小計":
			disaster = strings.Join(strings.Fields(c[2]), "")
			county, countyKnown = "", false
			return nil
		case c[4] == "":
			return nil
		}
		if !sawHeader {
			return errors.New("農作物災害損失找不到表頭")
		}
		if c[1] != "" {
			county, countyKnown = counties.Code(c[1])
			if !countyKnown && !seenUnknown[c[1]] {
				seenUnknown[c[1]] = true
				unknown = append(unknown, c[1])
			}
		}
		if disaster == "" {
			return fmt.Errorf("%s %s 沒有災害別", c[1], c[4])
		}
		if county == "" && !countyKnown {
			return nil
		}
		var nums [4]float64
		for i, col := range []int{5, 7, 8, 9} {
			v, err := pipeline.ParseNumber(c[col])
			if err != nil {
				return fmt.Errorf("%s %s %s：%w", disaster, c[1], c[4], err)
			}
			if v != nil {
				nums[i] = *v
			}
		}
		k := key{disaster, county, c[4]}
		m := leadingInt(c[3])
		if i, ok := idx[k]; ok {
			r := &rows[i]
			r.AreaHa += nums[0]
			r.LossAreaHa += nums[1]
			r.Tons += nums[2]
			r.ValueK += nums[3]
			if m != nil && (r.Month == nil || *m < *r.Month) {
				r.Month = m
			}
			return nil
		}
		idx[k] = len(rows)
		rows = append(rows, Loss{Disaster: disaster, Kind: Kind(disaster), CountyCode: county, Crop: c[4], Month: m,
			AreaHa: nums[0], LossAreaHa: nums[1], Tons: nums[2], ValueK: nums[3]})
		return nil
	})
	if err != nil {
		return nil, nil, nil, err
	}
	if !sawHeader {
		return nil, nil, nil, errors.New("農作物災害損失找不到表頭")
	}
	return rows, total, unknown, nil
}

type indexEntry struct {
	Year     int
	FileID   string
	FileName string
}

// ParseIndex 從農業部的報表清單挑出 ODS 檔，依年份排序。
func ParseIndex(body []byte) ([]indexEntry, error) {
	var list []struct {
		FileName string `json:"finalized_file_name"`
		FileURL  string `json:"finalized_file_url"`
		Year     string `json:"year"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(body), &list); err != nil {
		return nil, fmt.Errorf("decode report list: %w", err)
	}
	byYear := map[int]indexEntry{}
	for _, e := range list {
		if !strings.HasSuffix(strings.ToLower(strings.TrimSpace(e.FileName)), ".ods") {
			continue
		}
		roc, err := strconv.Atoi(strings.TrimSpace(e.Year))
		if err != nil || roc < 90 || roc > 200 {
			continue
		}
		u, err := url.Parse(strings.TrimSpace(e.FileURL))
		if err != nil || u.Host != fileHost || u.Query().Get("id") == "" {
			continue
		}
		byYear[roc+1911] = indexEntry{Year: roc + 1911, FileID: u.Query().Get("id"), FileName: e.FileName}
	}
	out := make([]indexEntry, 0, len(byYear))
	for _, e := range byYear {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Year < out[j].Year })
	return out, nil
}

type Pipeline struct {
	IndexURL string
	FileURL  string
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "agri_disaster_crop",
		Name:         "農作物災害損失（按災害、縣市、作物）",
		SourceAgency: "農業部農糧署",
		SourceURL:    "https://data.gov.tw/dataset/113948",
		UpdateFreq:   365 * 24 * time.Hour,
		StaleAfter:   560 * 24 * time.Hour,
	}
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.IndexURL, p.IndexURL)
	if err != nil {
		return res, err
	}
	entries, err := ParseIndex(body)
	if err != nil {
		return res, err
	}
	if len(entries) == 0 {
		return res, errors.New("農作物災害損失清單裡沒有 ODS 檔")
	}
	have := map[int]bool{}
	rs, err := env.DB.QueryContext(ctx, `SELECT DISTINCT year FROM data.agri_disaster_crop`)
	if err != nil {
		return res, err
	}
	for rs.Next() {
		var y int
		if err := rs.Scan(&y); err != nil {
			rs.Close()
			return res, err
		}
		have[y] = true
	}
	rs.Close()
	if err := rs.Err(); err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}

	latest := entries[len(entries)-1].Year
	for y := range have {
		res.ObserveTime(time.Date(y, 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	}
	for _, e := range entries {
		if have[e.Year] && e.Year != latest {
			continue
		}
		u := p.FileURL + "?id=" + url.QueryEscape(e.FileID)
		b, err := env.Fetch.Get(ctx, u, u)
		if err != nil {
			return res, err
		}
		rows, total, unknown, err := Parse(b, counties)
		if err != nil {
			return res, fmt.Errorf("%d 年：%w", e.Year, err)
		}
		if len(rows) == 0 {
			res.Warnf("%d 年的農作物災害損失是空的", e.Year)
			continue
		}
		if len(unknown) > 0 {
			res.Warnf("%d 年有對不到的縣市：%s", e.Year, strings.Join(unknown, "、"))
		}
		var sum float64
		for _, r := range rows {
			sum += r.ValueK
		}
		if total != nil && len(unknown) == 0 && math.Abs(sum-*total) > math.Max(5, *total*0.001) {
			res.Warnf("%d 年各列加總 %.0f 千元，表上總計 %.0f 千元", e.Year, sum, *total)
		}
		n, err := p.save(ctx, env, e.Year, rows)
		if err != nil {
			return res, err
		}
		res.RowsFetched += len(rows)
		res.RowsInserted += n
		res.ObserveTime(time.Date(e.Year, 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	}
	return res, nil
}

func (p *Pipeline) save(ctx context.Context, env pipeline.Env, year int, rows []Loss) (int, error) {
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	data := make([][]any, 0, len(rows))
	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		data = append(data, []any{year, r.Disaster, r.Kind, r.CountyCode, r.Crop, r.Month, r.AreaHa, r.LossAreaHa, r.Tons, r.ValueK})
		keys = append(keys, r.Disaster+"|"+r.CountyCode+"|"+r.Crop)
	}
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.agri_disaster_crop
		(year, disaster, kind, county_code, crop, month, area_ha, loss_area_ha, tons, value_k) VALUES`, data,
		`ON CONFLICT (year, disaster, county_code, crop) DO UPDATE SET
			kind = EXCLUDED.kind, month = EXCLUDED.month, area_ha = EXCLUDED.area_ha, loss_area_ha = EXCLUDED.loss_area_ha,
			tons = EXCLUDED.tons, value_k = EXCLUDED.value_k, ingested_at = now()
		WHERE (data.agri_disaster_crop.kind, data.agri_disaster_crop.month, data.agri_disaster_crop.area_ha,
			data.agri_disaster_crop.loss_area_ha, data.agri_disaster_crop.tons, data.agri_disaster_crop.value_k)
			IS DISTINCT FROM (EXCLUDED.kind, EXCLUDED.month, EXCLUDED.area_ha, EXCLUDED.loss_area_ha, EXCLUDED.tons, EXCLUDED.value_k)`)
	if err != nil {
		return 0, fmt.Errorf("upsert agri disaster %d: %w", year, err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.agri_disaster_crop
		WHERE year = $1 AND NOT (disaster || '|' || county_code || '|' || crop = ANY($2::text[]))`, year, keys); err != nil {
		return 0, fmt.Errorf("prune agri disaster %d: %w", year, err)
	}
	return n, tx.Commit()
}
