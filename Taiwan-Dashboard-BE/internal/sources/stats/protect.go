// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// EachODSRow 逐列讀 ODS（OpenDocument 試算表）第一個工作表，空白儲存格保留位置。
func EachODSRow(body []byte, fn func(cells []string) error) error {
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
	inCell, tables := false, 0
	repeat := 1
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
			case "table":
				tables++
				if tables > 1 {
					return nil
				}
			case "table-row":
				row = row[:0]
			case "table-cell", "covered-table-cell":
				inCell, repeat = true, 1
				text.Reset()
				for _, a := range t.Attr {
					if a.Name.Local == "number-columns-repeated" {
						if n, err := strconv.Atoi(a.Value); err == nil && n > 1 {
							repeat = min(n, 64) // 列尾常有上千個重複的空白格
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
				for i := 0; i < repeat; i++ {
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

// ---------- 家庭暴力與兒少保護通報（衛福部保護服務司，每案一筆，彙總後存） ----------

type ProtectionPipeline struct{ Base string }

func (p *ProtectionPipeline) Dataset() pipeline.Dataset {
	return ds("protection_case", "家庭暴力與兒少保護通報（按縣市、性別、關係）", "衛生福利部保護服務司", "https://data.gov.tw/dataset/157217", 30*day, 623*day)
}

func (p *ProtectionPipeline) RunTimeout() time.Duration { return 30 * time.Minute }

// 被害人與相對人的關係，依衛福部代碼表 Q16 分組
func relationGroup(code string) string {
	switch {
	case strings.Contains("ABCDE", code) && code != "":
		return "親密關係"
	case strings.Contains("FGHI", code) && code != "":
		return "直系親屬"
	case strings.Contains("JKLMZ", code) && code != "":
		return "其他家屬"
	case code == "" || code == "9":
		return "不詳"
	}
	return "非家屬"
}

// ParseProtection 把一年的通報檔彙總成 年、縣市、性別、關係 的件數。
func ParseProtection(body []byte, kind string, known map[string]bool) (map[[4]string]int, error) {
	out := map[[4]string]int{}
	idx := map[string]int{}
	err := EachODSRow(body, func(c []string) error {
		if len(idx) == 0 {
			for i, h := range c {
				idx[h] = i
			}
			for _, need := range []string{"OWNERCITYCODE", "RECEIVEYYYY", "GENDER", "RELATION"} {
				if _, ok := idx[need]; !ok {
					return fmt.Errorf("通報檔缺少 %s 欄", need)
				}
			}
			return nil
		}
		get := func(k string) string {
			if i := idx[k]; i < len(c) {
				return c[i]
			}
			return ""
		}
		city, year := get("OWNERCITYCODE"), get("RECEIVEYYYY")
		if len(city) < 5 || len(year) != 4 || !known[city[:5]] {
			return nil
		}
		g := map[string]string{"M": "男", "F": "女"}[get("GENDER")]
		if g == "" {
			g = "不詳"
		}
		out[[4]string{year, city[:5], g, relationGroup(get("RELATION"))}]++
		return nil
	})
	return out, err
}

func (p *ProtectionPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	known := map[string]bool{}
	rows, err := env.DB.QueryContext(ctx, `SELECT code FROM ref.county`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			rows.Close()
			return res, err
		}
		known[c] = true
	}
	rows.Close()
	var data [][]any
	for kind, nids := range map[string][]int{"家庭暴力": {157217, 174402}, "兒少保護": {156470, 174408}} {
		sum := map[[4]string]int{}
		for _, nid := range nids {
			list, err := distributions(ctx, env, p.Base, nid)
			if err != nil {
				return res, err
			}
			for _, d := range list {
				if d.Format != "ODS" {
					continue
				}
				b, err := get(ctx, env, d.URL)
				if err != nil {
					res.Warnf("%s：%v", d.Desc, err)
					continue
				}
				m, err := ParseProtection(b, kind, known)
				if err != nil {
					res.Warnf("%s：%v", d.Desc, err)
					continue
				}
				for k, v := range m {
					sum[k] += v
				}
			}
		}
		for k, v := range sum {
			y, _ := strconv.Atoi(k[0])
			data = append(data, []any{y, kind, k[1], k[2], k[3], v})
		}
	}
	res.RowsFetched = len(data)
	if len(data) < 500 {
		return res, fmt.Errorf("保護通報只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.protection_case",
		`INSERT INTO data.protection_case (year, kind, county_code, gender, relation, cases) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 漁業生產量（農業部，按縣市與漁業別，每年） ----------

const DefaultFisheryURL = "https://data.moa.gov.tw/service/opendata/agrstatUnit.aspx?item_code=CF0110&dimension_group_code_1=XX11&dimension_group_code_2=CF01&IsTransData=1&UnitId=888"

type FisheryPipeline struct{ URL string }

func (p *FisheryPipeline) Dataset() pipeline.Dataset {
	return ds("fishery", "漁業生產量（按縣市、漁業別）", "農業部", "https://data.gov.tw/dataset/87894", 30*day, 523*day)
}

type fishRow struct {
	County string  `json:"dname1"`
	Kind   string  `json:"dname2"`
	Year   string  `json:"year"`
	Value  float64 `json:"value"`
}

func (p *FisheryPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	// API 一次最多回 9,999 筆，用 $top、$skip 分頁
	const page = 5000
	var all []fishRow
	for skip := 0; skip < 500*page; skip += page {
		u := p.URL + "&" + url.Values{"$top": {strconv.Itoa(page)}, "$skip": {strconv.Itoa(skip)}}.Encode()
		b, err := get(ctx, env, u)
		if err != nil {
			return res, err
		}
		var list []fishRow
		if err := json.Unmarshal(pipeline.StripBOM(b), &list); err != nil {
			return res, fmt.Errorf("decode fishery: %w", err)
		}
		all = append(all, list...)
		if len(list) < page {
			break
		}
	}
	latest := 0
	for _, r := range all {
		if y, err := strconv.Atoi(r.Year); err == nil && y > latest {
			latest = y
		}
	}
	sum := map[[3]string]float64{}
	for _, r := range all {
		y, err := strconv.Atoi(r.Year)
		if err != nil || y <= latest-10 {
			continue
		}
		area := ""
		name := strings.TrimSpace(r.County)
		if n, ok := oldCountyName[name]; ok {
			name = n
		}
		if name == "合計" {
			area = "TW"
		} else if c, ok := counties.Code(name); ok {
			area = c
		}
		if area == "" {
			continue
		}
		sum[[3]string{strconv.Itoa(y + 1911), area, strings.TrimSpace(r.Kind)}] += r.Value
	}
	var data [][]any
	for k, v := range sum {
		y, _ := strconv.Atoi(k[0])
		data = append(data, []any{y, k[1], k[2], v})
	}
	res.RowsFetched = len(all)
	if len(data) < 500 {
		return res, fmt.Errorf("漁業生產量只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.fishery", `INSERT INTO data.fishery (year, area, fishery, tons) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}
