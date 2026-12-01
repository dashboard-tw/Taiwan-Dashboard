// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package school

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 教育部統計處各級學校校別資料（每學年），彙總成各縣市的班級數、學生數與專任教師數
var StudentFiles = []struct {
	Level string
	URL   string
}{
	{"elementary", "https://stats.moe.gov.tw/files/opendata/basec.csv"}, // data.gov.tw 6238
	{"junior", "https://stats.moe.gov.tw/files/opendata/basej.csv"},     // data.gov.tw 6239
	{"senior", "https://stats.moe.gov.tw/files/opendata/base2.csv"},     // 高級中等學校，依科別分列
}

type StudentRow struct {
	SchoolYear int // 民國學年度
	County     string
	Level      string
	Classes    int
	Students   int
	Teachers   *int // 高中職檔案沒有教師數
}

func num(s string) int {
	n, _ := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(s), ",", ""))
	return n
}

// ParseStudents sums each school year and county. Graduates and extended-study students are not counted.
func ParseStudents(body []byte, level string) ([]StudentRow, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	yearIdx, countyIdx := -1, -1
	var classIdx, studentIdx, teacherIdx []int
	for i, h := range header {
		h = strings.TrimSpace(h)
		switch {
		case h == "學年度":
			yearIdx = i
		case h == "縣市名稱":
			countyIdx = i
		case strings.Contains(h, "班級數"):
			classIdx = append(classIdx, i)
		case strings.Contains(h, "學生數") && !strings.Contains(h, "延修") && !strings.Contains(h, "畢業"):
			studentIdx = append(studentIdx, i)
		case strings.Contains(h, "專任教師"):
			teacherIdx = append(teacherIdx, i)
		}
	}
	if yearIdx < 0 || countyIdx < 0 || len(classIdx) == 0 || len(studentIdx) == 0 {
		return nil, errors.New("校別資料的欄位格式改變了")
	}
	type key struct {
		year   int
		county string
	}
	sums := map[key]*StudentRow{}
	var order []key
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if yearIdx >= len(rec) || countyIdx >= len(rec) {
			continue
		}
		year := num(rec[yearIdx])
		county := strings.TrimSpace(rec[countyIdx])
		if county == "桃園縣" { // 2014 年升格前的舊名
			county = "桃園市"
		}
		// 少數資料把鄉鎮區填在縣市欄，無法判斷縣市就略過
		if year == 0 || county == "" || strings.HasSuffix(county, "區") {
			continue
		}
		k := key{year, county}
		s := sums[k]
		if s == nil {
			s = &StudentRow{SchoolYear: year, County: county, Level: level}
			if len(teacherIdx) > 0 {
				zero := 0
				s.Teachers = &zero
			}
			sums[k] = s
			order = append(order, k)
		}
		for _, i := range classIdx {
			if i < len(rec) {
				s.Classes += num(rec[i])
			}
		}
		for _, i := range studentIdx {
			if i < len(rec) {
				s.Students += num(rec[i])
			}
		}
		for _, i := range teacherIdx {
			if i < len(rec) {
				*s.Teachers += num(rec[i])
			}
		}
	}
	out := make([]StudentRow, 0, len(order))
	for _, k := range order {
		out = append(out, *sums[k])
	}
	return out, nil
}

type StudentsPipeline struct{}

func (p *StudentsPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "school_students",
		Name:         "各縣市國中小與高中職學生數",
		SourceAgency: "教育部統計處",
		SourceURL:    "https://data.gov.tw/dataset/6239",
		UpdateFreq:   365 * 24 * time.Hour,
		StaleAfter:   523 * 24 * time.Hour,
	}
}

func (p *StudentsPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	var rows []StudentRow
	for _, f := range StudentFiles {
		body, err := env.Fetch.Get(ctx, f.URL, f.URL)
		if err != nil {
			return res, err
		}
		r, err := ParseStudents(body, f.Level)
		if err != nil {
			return res, fmt.Errorf("%s: %w", f.Level, err)
		}
		rows = append(rows, r...)
	}
	res.RowsFetched = len(rows)
	if len(rows) == 0 {
		return res, errors.New("學生數是空的")
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var data [][]any
	latest := 0
	unknown := map[string]bool{}
	for _, r := range rows {
		code, ok := counties.Code(r.County)
		if !ok {
			if !unknown[r.County] {
				unknown[r.County] = true
				res.Warnf("縣市「%s」對不到縣市代碼", r.County)
			}
			continue
		}
		data = append(data, []any{r.SchoolYear, code, r.Level, r.Classes, r.Students, r.Teachers})
		latest = max(latest, r.SchoolYear)
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.school_students (school_year, county_code, level, classes,
		students, teachers) VALUES`, data, `ON CONFLICT (school_year, county_code, level) DO UPDATE SET
		classes = EXCLUDED.classes, students = EXCLUDED.students, teachers = EXCLUDED.teachers
		WHERE (data.school_students.classes, data.school_students.students, data.school_students.teachers)
		      IS DISTINCT FROM (EXCLUDED.classes, EXCLUDED.students, EXCLUDED.teachers)`)
	if err != nil {
		return res, fmt.Errorf("upsert students: %w", err)
	}
	res.RowsInserted = n
	// 學年度從 8 月開始
	res.ObserveTime(time.Date(latest+1911, 9, 1, 0, 0, 0, 0, pipeline.Taipei))
	return res, tx.Commit()
}
