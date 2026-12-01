// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package projection

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 國家發展委員會「人口推計」（data.gov.tw 6101），單齡人口，高、中、低推估
const DefaultMetaURL = "https://data.gov.tw/api/v2/rest/dataset/6101"

// 下載網址的 sYear 是推估起始年，改成這一年會連歷史實際值一起下載
const historyFrom = 1960

var scenarios = map[string]string{"高推估": "high", "中推估": "medium", "低推估": "low"}

type Row struct {
	Scenario  string
	Year      int
	Projected bool
	Total     int64
	Child     int64
	Working   int64
	Elderly   int64
	Age6      int64
	Age18     int64
}

func ageCol(n int) string { return strconv.Itoa(n) + "歲" }

// ParseProjection 只取性別「總計」的列，start 以後的年份標成推估。
func ParseProjection(body []byte, start int) ([]Row, []string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("read header: %w", err)
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.TrimSpace(h)] = i
	}
	need := []string{"推估情境", "西元年", "性別", "總計(人)"}
	for a := 0; a <= 64; a++ {
		need = append(need, ageCol(a))
	}
	for _, h := range need {
		if _, ok := idx[h]; !ok {
			return nil, nil, fmt.Errorf("人口推計少了欄位 %s", h)
		}
	}
	field := func(rec []string, name string) string {
		if i := idx[name]; i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	var out []Row
	var warnings []string
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		if field(rec, "性別") != "總計" {
			continue
		}
		sc, ok := scenarios[field(rec, "推估情境")]
		if !ok {
			continue
		}
		year, err := strconv.Atoi(field(rec, "西元年"))
		if err != nil {
			continue
		}
		total, err := pipeline.ParseNumber(field(rec, "總計(人)"))
		if err != nil || total == nil {
			continue
		}
		var ages [65]int64
		ok = true
		for a := range ages {
			v, err := pipeline.ParseNumber(field(rec, ageCol(a)))
			if err != nil || v == nil {
				ok = false
				break
			}
			ages[a] = int64(*v)
		}
		if !ok {
			warnings = append(warnings, fmt.Sprintf("%s %d 年的年齡人數無法辨識", field(rec, "推估情境"), year))
			continue
		}
		row := Row{Scenario: sc, Year: year, Projected: year >= start, Total: int64(*total), Age6: ages[6], Age18: ages[18]}
		for a, v := range ages {
			if a < 15 {
				row.Child += v
			} else {
				row.Working += v
			}
		}
		row.Elderly = row.Total - row.Child - row.Working
		if row.Elderly < 0 {
			warnings = append(warnings, fmt.Sprintf("%s %d 年的總計小於各年齡加總", field(rec, "推估情境"), year))
			continue
		}
		out = append(out, row)
	}
	return out, warnings, nil
}

// CSVURL 從資料集詮釋資料找 CSV 下載網址，回傳改成含歷史年份的網址與推估起始年。
func CSVURL(meta []byte) (string, int, error) {
	var d struct {
		Result struct {
			Distribution []struct {
				Format string `json:"resourceFormat"`
				URL    string `json:"resourceDownloadUrl"`
			} `json:"distribution"`
		} `json:"result"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(meta), &d); err != nil {
		return "", 0, fmt.Errorf("decode dataset 6101: %w", err)
	}
	for _, x := range d.Result.Distribution {
		if !strings.EqualFold(x.Format, "CSV") {
			continue
		}
		u, err := url.Parse(x.URL)
		if err != nil {
			return "", 0, err
		}
		q := u.Query()
		start, err := strconv.Atoi(q.Get("sYear"))
		if err != nil || start < 2000 {
			return "", 0, errors.New("人口推計的下載網址沒有推估起始年")
		}
		q.Set("sYear", strconv.Itoa(historyFrom))
		u.RawQuery = q.Encode()
		return u.String(), start, nil
	}
	return "", 0, errors.New("人口推計找不到 CSV 資源")
}

type Pipeline struct {
	MetaURL string
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "population_projection",
		Name:         "中華民國人口推估",
		SourceAgency: "國家發展委員會",
		SourceURL:    "https://data.gov.tw/dataset/6101",
		UpdateFreq:   2 * 365 * 24 * time.Hour,
		StaleAfter:   3 * 365 * 24 * time.Hour,
	}
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	metaURL := p.MetaURL
	if metaURL == "" {
		metaURL = DefaultMetaURL
	}
	meta, err := env.Fetch.Get(ctx, metaURL, metaURL)
	if err != nil {
		return res, err
	}
	csvURL, start, err := CSVURL(meta)
	if err != nil {
		return res, err
	}
	body, err := env.Fetch.Get(ctx, csvURL, csvURL)
	if err != nil {
		return res, err
	}
	rows, warnings, err := ParseProjection(body, start)
	if err != nil {
		return res, err
	}
	res.Warnings = warnings
	res.RowsFetched = len(rows)
	last := map[string]int{}
	for _, r := range rows {
		if r.Projected && r.Year > last[r.Scenario] {
			last[r.Scenario] = r.Year
		}
	}
	for _, sc := range scenarios {
		if last[sc] < start+20 {
			return res, fmt.Errorf("人口推計的 %s 推估只到 %d 年", sc, last[sc])
		}
	}
	data := make([][]any, 0, len(rows))
	for _, r := range rows {
		data = append(data, []any{r.Scenario, r.Year, r.Projected, r.Total, r.Child, r.Working, r.Elderly, r.Age6, r.Age18})
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.population_projection`); err != nil {
		return res, err
	}
	n, err := pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.population_projection (scenario, year, projected, total, age_0_14, age_15_64, age_65_plus, age_6, age_18) VALUES`,
		data, "")
	if err != nil {
		return res, fmt.Errorf("insert data.population_projection: %w", err)
	}
	res.RowsInserted = n
	res.ObserveTime(time.Date(start, 1, 1, 0, 0, 0, 0, pipeline.Taipei))
	return res, tx.Commit()
}
