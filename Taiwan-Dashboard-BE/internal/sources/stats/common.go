// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package stats 抓各部會的統計與設施資料：勞動、財政、公共設施、建築、社福、死因與癌症。
package stats

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DataGovBase = "https://data.gov.tw/api/v2/rest/dataset/"

func get(ctx context.Context, env pipeline.Env, url string) ([]byte, error) {
	return env.Fetch.Get(ctx, url, url)
}

func csvReader(b []byte) *csv.Reader {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	return r
}

// ReadCSV 回傳表頭欄位位置與資料列（已去頭尾空白）。
func ReadCSV(b []byte) (map[string]int, [][]string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	all, err := r.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(all) == 0 {
		return nil, nil, errors.New("CSV 是空的")
	}
	hdr := map[string]int{}
	for i, h := range all[0] {
		hdr[strings.TrimSpace(h)] = i
	}
	rows := all[1:]
	for _, rec := range rows {
		for i := range rec {
			rec[i] = strings.TrimSpace(rec[i])
		}
	}
	return hdr, rows, nil
}

func col(rec []string, hdr map[string]int, name string) string {
	if i, ok := hdr[name]; ok && i < len(rec) {
		return rec[i]
	}
	return ""
}

// FlatXML 讀 <DataCollection><Row><欄位>值</欄位>…</Row>…</DataCollection>，欄位依出現順序保留。
func FlatXML(b []byte) ([][][2]string, error) {
	d := xml.NewDecoder(bytes.NewReader(pipeline.StripBOM(b)))
	var out [][][2]string
	var cur [][2]string
	depth := 0
	var field string
	var text strings.Builder
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 2 {
				cur = nil
			} else if depth == 3 {
				field = t.Name.Local
				text.Reset()
			}
		case xml.CharData:
			if depth == 3 {
				text.Write(t)
			}
		case xml.EndElement:
			if depth == 3 {
				cur = append(cur, [2]string{field, strings.TrimSpace(text.String())})
			} else if depth == 2 {
				out = append(out, cur)
			}
			depth--
		}
	}
}

func num(s string) *float64 {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func numOr0(s string) float64 {
	if v := num(s); v != nil {
		return *v
	}
	return 0
}

// 民國年月「63年 1月」「90年」
var rocRe = regexp.MustCompile(`^(\d+)年(?:\s*(\d+)月)?`)

func rocYM(s string) (year, month int, ok bool) {
	m := rocRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, 0, false
	}
	y, _ := strconv.Atoi(m[1])
	mo := 0
	if m[2] != "" {
		mo, _ = strconv.Atoi(m[2])
	}
	return y + 1911, mo, true
}

var parenRe = regexp.MustCompile(`[（(].*?[）)]`)

// countyCode 依縣市名稱找代碼，名稱裡的括號註記（改制後）會先拿掉。
func countyCode(c *pipeline.Counties, name string) (string, bool) {
	return c.Code(strings.TrimSpace(parenRe.ReplaceAllString(name, "")))
}

func replaceAll(ctx context.Context, env pipeline.Env, table, head string, data [][]any, where ...string) (int, error) {
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	del := `DELETE FROM ` + table
	if len(where) > 0 {
		del += ` WHERE ` + where[0]
	}
	if _, err := tx.ExecContext(ctx, del); err != nil {
		return 0, err
	}
	n, err := pipeline.InsertRows(ctx, tx, head, data, "")
	if err != nil {
		return 0, fmt.Errorf("insert %s: %w", table, err)
	}
	return n, tx.Commit()
}

type dist struct {
	Format, URL, Desc string
}

// distributions 從政府資料開放平台取得資料集的各個資源。
func distributions(ctx context.Context, env pipeline.Env, base string, nid int) ([]dist, error) {
	b, err := get(ctx, env, fmt.Sprintf("%s%d", base, nid))
	if err != nil {
		return nil, err
	}
	var d struct {
		Result struct {
			Distribution []struct {
				Format string `json:"resourceFormat"`
				URL    string `json:"resourceDownloadUrl"`
				Desc   string `json:"resourceDescription"`
			} `json:"distribution"`
		} `json:"result"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(b), &d); err != nil {
		return nil, fmt.Errorf("decode dataset %d: %w", nid, err)
	}
	var out []dist
	for _, x := range d.Result.Distribution {
		out = append(out, dist{strings.ToUpper(x.Format), x.URL, x.Desc})
	}
	return out, nil
}

func ds(id, name, agency, url string, every, stale time.Duration) pipeline.Dataset {
	return pipeline.Dataset{ID: id, Name: name, SourceAgency: agency, SourceURL: url, UpdateFreq: every, StaleAfter: stale}
}

const day = 24 * time.Hour
