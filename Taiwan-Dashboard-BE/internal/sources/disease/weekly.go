// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package disease

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const (
	DefaultFluSevereURL = "https://od.cdc.gov.tw/eic/Weekly_Age_County_Gender_487a.csv"
	DefaultEVSevereURL  = "https://od.cdc.gov.tw/eic/Weekly_Age_County_Gender_0749.csv"
	DefaultTBURL        = "https://od.cdc.gov.tw/eic/Weekly_Age_County_Gender_010.csv"
)

var DefaultWeeklyURLs = map[string]string{"flu_severe": DefaultFluSevereURL, "ev_severe": DefaultEVSevereURL, "tb": DefaultTBURL}

var weeklyDiseases = map[string]bool{"flu_severe": true, "ev_severe": true, "tb": true}

type WeeklyCount struct {
	Year, Week int
	County     string // name as written in the file
	Cases      int
}

type AgeCount struct {
	Year     int
	AgeGroup string
	AgeMin   int
	Cases    int
}

func ParseWeekly(body []byte) ([]WeeklyCount, []AgeCount, error) {
	rows, err := readCSV(body)
	if err != nil {
		return nil, nil, fmt.Errorf("decode weekly cases: %w", err)
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.TrimSpace(h)] = i
	}
	pick := func(names ...string) (int, error) {
		for _, n := range names {
			if i, ok := col[n]; ok {
				return i, nil
			}
		}
		return 0, fmt.Errorf("weekly cases: 沒有欄位 %s", names[0])
	}
	var idx [5]int
	for i, names := range [][]string{{"發病年份", "建檔年份"}, {"發病週別", "建檔週別"}, {"縣市"}, {"年齡層"}, {"確定病例數"}} {
		if idx[i], err = pick(names...); err != nil {
			return nil, nil, err
		}
	}
	get := func(r []string, i int) string {
		if idx[i] < len(r) {
			return strings.TrimSpace(r[idx[i]])
		}
		return ""
	}
	type wkey struct {
		year, week int
		county     string
	}
	type akey struct {
		year int
		age  string
	}
	weekly := map[wkey]int{}
	ages := map[akey]int{}
	for _, r := range rows[1:] {
		year, err1 := strconv.Atoi(get(r, 0))
		week, err2 := strconv.Atoi(get(r, 1))
		n, err3 := pipeline.ParseNumber(get(r, 4))
		if err1 != nil || err2 != nil || err3 != nil || n == nil || *n <= 0 || week < 1 || week > 53 {
			continue
		}
		cases := int(*n)
		weekly[wkey{year, week, get(r, 2)}] += cases
		if age := get(r, 3); age != "" {
			ages[akey{year, age}] += cases
		}
	}
	wout := make([]WeeklyCount, 0, len(weekly))
	for k, n := range weekly {
		wout = append(wout, WeeklyCount{Year: k.year, Week: k.week, County: k.county, Cases: n})
	}
	sort.Slice(wout, func(i, j int) bool {
		a, b := wout[i], wout[j]
		if a.Year != b.Year {
			return a.Year < b.Year
		}
		if a.Week != b.Week {
			return a.Week < b.Week
		}
		return a.County < b.County
	})
	aout := make([]AgeCount, 0, len(ages))
	for k, n := range ages {
		aout = append(aout, AgeCount{Year: k.year, AgeGroup: k.age, AgeMin: ageMin(k.age), Cases: n})
	}
	sort.Slice(aout, func(i, j int) bool {
		a, b := aout[i], aout[j]
		if a.Year != b.Year {
			return a.Year < b.Year
		}
		return a.AgeMin < b.AgeMin
	})
	return wout, aout, nil
}

// 疾管署的週別從星期日開始，第 1 週包含 1 月 4 日
func EpiWeekStart(year, week int) time.Time {
	jan4 := time.Date(year, 1, 4, 0, 0, 0, 0, time.UTC)
	return jan4.AddDate(0, 0, -int(jan4.Weekday())+(week-1)*7)
}

func ageMin(s string) int {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	n, _ := strconv.Atoi(s[:end])
	return n
}

// 縣市欄會出現「台南縣(舊)」這類合併前的名稱
func weeklyCountyCode(counties *pipeline.Counties, name string) (string, bool) {
	name = pipeline.NormalizeCountyText(strings.TrimSuffix(strings.TrimSpace(name), "(舊)"))
	if code, ok := counties.Code(name); ok {
		return code, true
	}
	if strings.HasSuffix(name, "縣") && !strings.HasPrefix(name, "臺北") {
		return counties.Code(strings.TrimSuffix(name, "縣") + "市")
	}
	return "", false
}

type WeeklyPipeline struct {
	URLs map[string]string // disease (flu_severe, ev_severe, tb) → URL

	lastModified map[string]string
}

func (p *WeeklyPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "cdc_weekly",
		Name:         "法定傳染病每週確定病例（流感併發重症、腸病毒併發重症、結核病）",
		SourceAgency: "衛生福利部疾病管制署",
		SourceURL:    "https://data.cdc.gov.tw/dataset/aagstable-weekly-influenza",
		UpdateFreq:   7 * 24 * time.Hour,
		StaleAfter:   21 * 24 * time.Hour,
	}
}

func headLastModified(ctx context.Context, f *pipeline.Fetcher, url string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", f.UserAgent)
	resp, err := f.Client.Do(req)
	if err != nil {
		return ""
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	return resp.Header.Get("Last-Modified")
}

func (p *WeeklyPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	if p.lastModified == nil {
		p.lastModified = map[string]string{}
	}
	diseases := make([]string, 0, len(p.URLs))
	for d := range p.URLs {
		if !weeklyDiseases[d] {
			return res, fmt.Errorf("unknown disease %q", d)
		}
		diseases = append(diseases, d)
	}
	sort.Strings(diseases)
	var latest time.Time
	ok := 0
	for _, d := range diseases {
		u := p.URLs[d]
		lm := headLastModified(ctx, env.Fetch, u)
		if lm != "" && lm == p.lastModified[d] {
			ok++
			continue
		}
		body, err := env.Fetch.Get(ctx, u, u)
		if err != nil {
			res.Warnf("%s：%v", d, err)
			continue
		}
		weekly, ages, err := ParseWeekly(body)
		if err != nil {
			res.Warnf("%s：%v", d, err)
			continue
		}
		if len(weekly) == 0 {
			res.Warnf("%s：沒有病例資料", d)
			continue
		}
		res.RowsFetched += len(weekly)
		type key struct {
			year, week int
			code       string
		}
		sum := map[key]int{}
		unknown := 0
		for _, w := range weekly {
			code, found := weeklyCountyCode(counties, w.County)
			if !found {
				unknown += w.Cases
				continue
			}
			sum[key{w.Year, w.Week, code}] += w.Cases
		}
		if unknown > 0 {
			res.Warnf("%s：%d 個病例對不到縣市", d, unknown)
		}
		rows := make([][]any, 0, len(sum))
		for k, n := range sum {
			start := EpiWeekStart(k.year, k.week)
			if start.After(latest) {
				latest = start
			}
			rows = append(rows, []any{d, k.year, k.week, start, k.code, n})
		}
		ageRows := make([][]any, 0, len(ages))
		for _, a := range ages {
			ageRows = append(ageRows, []any{d, a.Year, a.AgeGroup, a.AgeMin, a.Cases})
		}
		n, err := p.store(ctx, env, d, rows, ageRows)
		if err != nil {
			return res, fmt.Errorf("%s: %w", d, err)
		}
		res.RowsInserted += n
		if lm != "" {
			p.lastModified[d] = lm
		}
		ok++
	}
	if ok == 0 {
		return res, errors.New("三種疾病的每週病例都沒有取得")
	}
	if !latest.IsZero() {
		end := pipeline.DateColumn(latest.AddDate(0, 0, 6))
		if now := env.Now(); end.After(now) {
			end = now
		}
		res.ObserveTime(end)
	}
	return res, nil
}

func (p *WeeklyPipeline) store(ctx context.Context, env pipeline.Env, disease string, rows, ageRows [][]any) (int, error) {
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	for _, table := range []string{"data.cdc_weekly_county", "data.cdc_age_year"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE disease = $1`, disease); err != nil {
			return 0, err
		}
	}
	n, err := pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.cdc_weekly_county (disease, year, week, week_start, county_code, cases) VALUES`, rows, "")
	if err != nil {
		return 0, err
	}
	m, err := pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.cdc_age_year (disease, year, age_group, age_min, cases) VALUES`, ageRows, "")
	if err != nil {
		return 0, err
	}
	return n + m, tx.Commit()
}
