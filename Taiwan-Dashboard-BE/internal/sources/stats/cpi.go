// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// ---------- 消費者物價基本分類指數（主計總處，每月，含小類） ----------

const DefaultCPIItemURL = "https://ws.dgbas.gov.tw/001/Upload/461/relfile/11525/230555/pr0101a1m.xml"

const cpiSince = "2015-01-01"

type CPIItemPipeline struct{ URL string }

func (p *CPIItemPipeline) Dataset() pipeline.Dataset {
	return ds("cpi", "消費者物價基本分類指數", "行政院主計總處", "https://data.gov.tw/dataset/44211", 7*day, 75*day)
}

func (p *CPIItemPipeline) RunTimeout() time.Duration { return 10 * time.Minute }

var (
	cpiL1Re    = regexp.MustCompile(`^[一二三四五六七八九十]+\.`)
	cpiL2Re    = regexp.MustCompile(`^\d+\.`)
	cpiL3Re    = regexp.MustCompile(`^[(（]\d+[)）]`)
	cpiMonthRe = regexp.MustCompile(`^(\d{4})M(\d{2})$`)
)

// CPIClass 把「1.穀類及其製品(指數基期：…)」拆成名稱與層級：0 總指數、1 大類、2 中類、3 小類。
func CPIClass(s string) (string, int) {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "(指數基期"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	if s == "總指數" {
		return s, 0
	}
	for lv, re := range []*regexp.Regexp{cpiL1Re, cpiL2Re, cpiL3Re} {
		if p := re.FindString(s); p != "" {
			return strings.TrimSpace(s[len(p):]), lv + 1
		}
	}
	return "", -1
}

func cpiMonth(s string) (string, bool) {
	m := cpiMonthRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return "", false
	}
	mo, _ := strconv.Atoi(m[2])
	if mo < 1 || mo > 12 {
		return "", false
	}
	return m[1] + "-" + m[2] + "-01", true
}

type cpiClass struct {
	parent string
	level  int
	sort   int
}

type cpiVal struct{ idx, yoy *float64 }

// ParseCPIItems 回傳每列 month, item, level, parent, sort, idx, yoy，只留 since 以後。
func ParseCPIItems(b []byte, since string) ([][]any, string, error) {
	d := xml.NewDecoder(bytes.NewReader(pipeline.StripBOM(b)))
	classes := map[string]cpiClass{}
	vals := map[[2]string]*cpiVal{}
	var parents [4]string
	var field string
	var obs map[string]string
	latest := ""
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, "", fmt.Errorf("decode CPI: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "Obs" {
				obs = map[string]string{}
			}
			field = t.Name.Local
		case xml.CharData:
			if obs != nil && field != "" {
				obs[field] += string(t)
			}
		case xml.EndElement:
			field = ""
			if t.Name.Local != "Obs" || obs == nil {
				continue
			}
			o := obs
			obs = nil
			name, lv := CPIClass(o["Item"])
			if lv < 0 || name == "" {
				continue
			}
			if _, ok := classes[name]; !ok {
				parent := ""
				if lv > 0 {
					parent = parents[lv-1]
				}
				parents[lv] = name
				for i := lv + 1; i < len(parents); i++ {
					parents[i] = ""
				}
				classes[name] = cpiClass{parent, lv, len(classes)}
			}
			month, ok := cpiMonth(o["TIME_PERIOD"])
			if !ok || month < since {
				continue
			}
			v, err := pipeline.ParseNumber(o["Item_VALUE"])
			if err != nil || v == nil {
				continue
			}
			k := [2]string{month, name}
			cur := vals[k]
			if cur == nil {
				cur = &cpiVal{}
				vals[k] = cur
			}
			switch strings.TrimSpace(o["TYPE"]) {
			case "原始值":
				cur.idx = v
			case "年增率(%)":
				cur.yoy = v
			default:
				continue
			}
			if month > latest {
				latest = month
			}
		}
	}
	if _, ok := classes["總指數"]; !ok {
		return nil, "", errors.New("消費者物價沒有總指數")
	}
	keys := make([][2]string, 0, len(vals))
	for k := range vals {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i][0] != keys[j][0] {
			return keys[i][0] < keys[j][0]
		}
		return classes[keys[i][1]].sort < classes[keys[j][1]].sort
	})
	out := make([][]any, 0, len(keys))
	for _, k := range keys {
		c := classes[k[1]]
		var parent any
		if c.parent != "" {
			parent = c.parent
		}
		v := vals[k]
		var idx, yoy any
		if v.idx != nil {
			idx = *v.idx
		}
		if v.yoy != nil {
			yoy = *v.yoy
		}
		out = append(out, []any{k[0], k[1], c.level, parent, c.sort, idx, yoy})
	}
	return out, latest, nil
}

func (p *CPIItemPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	data, latest, err := ParseCPIItems(b, cpiSince)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	major := 0
	for _, r := range data {
		if r[0] == latest && r[2] == 1 {
			major++
		}
	}
	if major < 7 {
		return res, fmt.Errorf("消費者物價 %s 只有 %d 個大類", latest, major)
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.cpi_item",
		`INSERT INTO data.cpi_item (month, item, level, parent, sort, idx, yoy) VALUES`, data)
	if err != nil {
		return res, err
	}
	if t, e := time.ParseInLocation(time.DateOnly, latest, pipeline.Taipei); e == nil {
		res.ObserveTime(t.AddDate(0, 1, -1))
	}
	return res, nil
}
