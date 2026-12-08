// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package population

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultEducationURL = "https://www.ris.gov.tw/rs-opendata/api/v1/datastore/ODRP020/%d?page=%d"

var EducationLevels = []string{"研究所", "大學", "專科", "高中職", "國中", "國小以下"}

var educationPrefixes = map[string][]string{
	"研究所":  {"edu_doctor_", "edu_master_"},
	"大學":   {"edu_university_"},
	"專科":   {"edu_juniorcollege_2ys_", "edu_juniorcollege_5ys_final2y_"},
	"高中職":  {"edu_senior_", "edu_seniorvocational_", "edu_juniorcollege_5ys_first3y_"},
	"國中":   {"edu_junior_", "edu_juniorvocational_"},
	"國小以下": {"edu_primary_", "edu_selftaught", "edu_illiterate_"},
}

type EducationRow struct {
	Town   string
	Total  int
	Levels map[string]int
}

type EducationPage struct {
	TotalPages int
	Rows       []EducationRow
}

func levelOf(key string) string {
	for _, l := range EducationLevels {
		for _, p := range educationPrefixes[l] {
			if strings.HasPrefix(key, p) {
				return l
			}
		}
	}
	return ""
}

// ParseEducationPage 讀一頁村里教育程度。各學歷人數要加總等於 15 歲以上人口。
func ParseEducationPage(body []byte) (EducationPage, error) {
	var doc struct {
		Code      string              `json:"responseCode"`
		Message   string              `json:"responseMessage"`
		TotalPage string              `json:"totalPage"`
		Data      []map[string]string `json:"responseData"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(body), &doc); err != nil {
		return EducationPage{}, fmt.Errorf("decode education: %w", err)
	}
	if !strings.HasSuffix(doc.Code, "-S") {
		return EducationPage{}, fmt.Errorf("戶政司回應 %s %s", doc.Code, doc.Message)
	}
	p := EducationPage{}
	p.TotalPages, _ = strconv.Atoi(doc.TotalPage)
	for _, r := range doc.Data {
		code := strings.TrimSpace(r["district_code"])
		if len(code) < 8 {
			continue
		}
		row := EducationRow{Town: code[:8], Levels: map[string]int{}}
		total, err := strconv.Atoi(strings.TrimSpace(r["edu_age_15up_total"]))
		if err != nil {
			return EducationPage{}, fmt.Errorf("%s 的 15 歲以上人口不是數字", code)
		}
		row.Total = total
		sum := 0
		for k, v := range r {
			l := levelOf(k)
			if l == "" {
				continue
			}
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || n < 0 {
				return EducationPage{}, fmt.Errorf("%s 的欄位 %s 不是數字：%q", code, k, v)
			}
			row.Levels[l] += n
			sum += n
		}
		if sum != total {
			return EducationPage{}, fmt.Errorf("%s 各學歷加總 %d，和 15 歲以上人口 %d 不同", code, sum, total)
		}
		p.Rows = append(p.Rows, row)
	}
	return p, nil
}

type EducationPipeline struct {
	URL string
}

func (p *EducationPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "education_town",
		Name:         "各鄉鎮市區 15 歲以上人口教育程度",
		SourceAgency: "內政部戶政司",
		SourceURL:    "https://data.gov.tw/dataset/8409",
		UpdateFreq:   365 * 24 * time.Hour,
		StaleAfter:   500 * 24 * time.Hour,
	}
}

func (p *EducationPipeline) fetchYear(ctx context.Context, env pipeline.Env, roc int) (map[string]*EducationRow, int, error) {
	url := p.URL
	if url == "" {
		url = DefaultEducationURL
	}
	towns := map[string]*EducationRow{}
	villages := 0
	for page, total := 1, 1; page <= total && page <= maxPages; page++ {
		u := fmt.Sprintf(url, roc, page)
		body, err := env.Fetch.Get(ctx, u, u)
		var he *pipeline.HTTPError
		if errors.As(err, &he) && he.Status == 404 && page == 1 {
			return nil, 0, nil
		}
		if err != nil {
			return nil, 0, err
		}
		pg, err := ParseEducationPage(body)
		if err != nil {
			return nil, 0, fmt.Errorf("%d 年第 %d 頁：%w", roc, page, err)
		}
		total = pg.TotalPages
		for _, r := range pg.Rows {
			t := towns[r.Town]
			if t == nil {
				t = &EducationRow{Town: r.Town, Levels: map[string]int{}}
				towns[r.Town] = t
			}
			t.Total += r.Total
			for l, n := range r.Levels {
				t.Levels[l] += n
			}
			villages++
		}
	}
	if villages == 0 {
		return nil, 0, nil
	}
	return towns, villages, nil
}

func (p *EducationPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	known, err := codes(ctx, env, `SELECT code FROM ref.town`)
	if err != nil {
		return res, err
	}
	latest := env.Now().In(pipeline.Taipei).Year() - 1
	stored := 0
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for year := latest; year >= latest-3 && stored < 2; year-- {
		towns, villages, err := p.fetchYear(ctx, env, year-1911)
		if err != nil {
			return res, err
		}
		if towns == nil {
			continue
		}
		res.RowsFetched += villages
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.education_town WHERE year = $1`, year); err != nil {
			return res, err
		}
		var unknown []string
		var data [][]any
		for code, t := range towns {
			if !known[code] {
				unknown = append(unknown, code)
				continue
			}
			for _, l := range EducationLevels {
				data = append(data, []any{year, code, l, t.Levels[l]})
			}
		}
		n, err := pipeline.InsertRows(ctx, tx,
			`INSERT INTO data.education_town (year, town_code, level, people) VALUES`, data, ``)
		if err != nil {
			return res, fmt.Errorf("insert data.education_town: %w", err)
		}
		res.RowsInserted += n
		if len(unknown) > 0 {
			sort.Strings(unknown)
			res.Warnf("%d 年有對不到的鄉鎮代碼 %s", year, strings.Join(unknown, "、"))
		}
		if stored == 0 {
			res.ObserveTime(time.Date(year, 12, 31, 0, 0, 0, 0, pipeline.Taipei))
		}
		stored++
	}
	if stored == 0 {
		return res, errors.New("找不到最近幾年的教育程度資料")
	}
	return res, tx.Commit()
}
