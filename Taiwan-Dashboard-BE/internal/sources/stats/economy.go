// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// ---------- 縣市別失業率（主計總處，年與半年） ----------

const DefaultUnempURL = "https://ws.dgbas.gov.tw/001/Upload/461/relfile/11525/230038/mp0101a10.xml"

type UnempPipeline struct{ URL string }

func (p *UnempPipeline) Dataset() pipeline.Dataset {
	return ds("unemp_county", "人力資源調查縣市別失業率", "行政院主計總處", "https://data.gov.tw/dataset/6640", 30*day, 246*day)
}

var periodRe = regexp.MustCompile(`^(\d{4})(Jan\.-June|July-Dec\.)?$`)

// UnempPeriod：「2026」→ 2026，「2026Jan.-June」→ 2026H1，「2025July-Dec.」→ 2025H2。
func UnempPeriod(s string) string {
	m := periodRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return ""
	}
	switch m[2] {
	case "Jan.-June":
		return m[1] + "H1"
	case "July-Dec.":
		return m[1] + "H2"
	}
	return m[1]
}

func (p *UnempPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	recs, err := FlatXML(b)
	if err != nil {
		return res, err
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var data [][]any
	latest := ""
	for _, rec := range recs {
		if len(rec) == 0 {
			continue
		}
		period := UnempPeriod(rec[0][1])
		if period == "" || period < "2011" { // 五都改制前的縣市不能比
			continue
		}
		seen := map[string]bool{}
		for _, f := range rec[1:] {
			name, _, _ := strings.Cut(f[0], "_")
			v := num(f[1])
			if v == nil {
				continue
			}
			area := ""
			if name == "臺灣地區" {
				area = "TW"
			} else if c, ok := counties.Code(name); ok && !strings.HasSuffix(name, "地區") {
				area = c
			}
			if area == "" || seen[area] {
				continue
			}
			seen[area] = true
			data = append(data, []any{period, area, *v})
		}
		if period > latest {
			latest = period
		}
	}
	res.RowsFetched = len(data)
	if len(data) < 100 {
		return res, fmt.Errorf("縣市別失業率只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.unemp_county", `INSERT INTO data.unemp_county (period, area, rate) VALUES`, data)
	if y, e := strconv.Atoi(latest[:4]); e == nil {
		m := time.December
		if strings.HasSuffix(latest, "H1") {
			m = time.June
		}
		res.ObserveTime(time.Date(y, m, 1, 0, 0, 0, 0, pipeline.Taipei).AddDate(0, 1, -1))
	}
	return res, err
}

// ---------- 受僱員工每人每月總薪資（主計總處，每月） ----------

const DefaultWageURL = "https://ws.dgbas.gov.tw/001/Upload/461/relfile/11525/230037/mp05001.xml"

type WagePipeline struct{ URL string }

func (p *WagePipeline) Dataset() pipeline.Dataset {
	return ds("wage_month", "受僱員工每人每月總薪資", "行政院主計總處", "https://data.gov.tw/dataset/9634", 7*day, 106*day)
}

var ymRe = regexp.MustCompile(`^(\d{4})(\d{2})`)

func (p *WagePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	recs, err := FlatXML(b)
	if err != nil {
		return res, err
	}
	var data [][]any
	var latest time.Time
	for _, rec := range recs {
		if len(rec) == 0 {
			continue
		}
		m := ymRe.FindStringSubmatch(rec[0][1])
		if m == nil || m[1] < "2015" {
			continue
		}
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		month := time.Date(y, time.Month(mo), 1, 0, 0, 0, 0, pipeline.Taipei)
		for _, f := range rec[1:] {
			name, _, _ := strings.Cut(f[0], "_")
			if v := num(f[1]); v != nil && name != "" {
				data = append(data, []any{month.Format(time.DateOnly), name, *v})
			}
		}
		if month.After(latest) {
			latest = month
		}
	}
	res.RowsFetched = len(data)
	if len(data) < 500 {
		return res, fmt.Errorf("薪資只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.wage_month", `INSERT INTO data.wage_month (month, industry, wage) VALUES`, data)
	res.ObserveTime(latest.AddDate(0, 1, -1))
	return res, err
}

// ---------- 重大職業災害（勞動部，最近三個年度檔） ----------

type InjuryPipeline struct{ Base string }

func (p *InjuryPipeline) Dataset() pipeline.Dataset {
	return ds("occ_injury", "重大職業災害", "勞動部職業安全衛生署", "https://data.gov.tw/dataset/126835", 7*day, 16*day)
}

func ParseInjury(b []byte, counties *pipeline.Counties) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	if _, ok := hdr["發生日期"]; !ok {
		return nil, errors.New("職災資料欄位改變了")
	}
	var out [][]any
	for _, rec := range rows {
		d, err := time.ParseInLocation("20060102", col(rec, hdr, "發生日期"), pipeline.Taipei)
		if err != nil {
			continue
		}
		var county any
		if c, ok := counties.CodeFromAddress(strings.ReplaceAll(col(rec, hdr, "地址"), " ", "")); ok {
			county = c
		}
		ind := col(rec, hdr, "行業別")
		if i := strings.IndexAny(ind, "(（"); i > 0 {
			ind = ind[:i]
		}
		victims := int(numOr0(col(rec, hdr, "罹災人數（數量）")))
		if victims == 0 {
			victims = 1
		}
		out = append(out, []any{d.Format(time.DateOnly), strings.ReplaceAll(col(rec, hdr, "事業單位"), " ", ""), ind,
			col(rec, hdr, "災害類型"), victims, county})
	}
	return out, nil
}

func (p *InjuryPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	list, err := distributions(ctx, env, p.Base, 126835)
	if err != nil {
		return res, err
	}
	var urls []string
	for _, d := range list {
		if d.Format == "CSV" {
			urls = append(urls, d.URL)
		}
	}
	if len(urls) > 3 {
		urls = urls[len(urls)-3:]
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var data [][]any
	for _, u := range urls {
		b, err := get(ctx, env, u)
		if err != nil {
			return res, err
		}
		rows, err := ParseInjury(b, counties)
		if err != nil {
			return res, err
		}
		data = append(data, rows...)
	}
	res.RowsFetched = len(data)
	if len(data) < 100 {
		return res, fmt.Errorf("職災只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.occ_injury",
		`INSERT INTO data.occ_injury (date, company, industry, disaster_type, victims, county_code) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 賦稅收入（財政部） ----------

const (
	DefaultTaxRegionURL = "https://web02.mof.gov.tw/njswww/webMain.aspx?sys=220&ym=9000&kind=21&type=5&funid=i0424&cycle=41&outmode=12&compmode=00&outkind=2&fldspc=0,30,&codspc0=0,39,40,3,&utf=1"
	DefaultTaxMonthURL  = "https://web02.mof.gov.tw/njswww/webMain.aspx?sys=220&ym=6300&kind=21&type=5&funid=i0421&cycle=41&outmode=12&compmode=00&outkind=11&fldspc=0,44,45,9,&utf=1"
)

type TaxPipeline struct{ RegionURL, MonthURL string }

func (p *TaxPipeline) Dataset() pipeline.Dataset {
	return ds("tax_revenue", "全國賦稅收入實徵淨額（按稅目、按地區）", "財政部統計處", "https://data.gov.tw/dataset/6671", 7*day, 81*day)
}

// 長照基金等拆帳欄位與小計不存
func keepTax(name string) bool {
	return name != "" && !strings.ContainsAny(name, "(（") && !strings.Contains(name, "小計")
}

// ParseTaxRegion：「90年/ 新北市(改制後)」每年各縣市各稅目。
func ParseTaxRegion(b []byte, counties *pipeline.Counties, since int) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(hdr))
	for h, i := range hdr {
		names[i] = h
	}
	var out [][]any
	for _, rec := range rows {
		ys, region, ok := strings.Cut(rec[0], "/")
		y, mo, ok2 := rocYM(ys)
		if !ok || !ok2 || mo != 0 || y < since {
			continue
		}
		region = strings.TrimSpace(region)
		area := ""
		if region == "總計" {
			area = "TW"
		} else if c, ok := countyCode(counties, region); ok {
			area = c
		}
		if area == "" {
			continue
		}
		for i := 1; i < len(rec) && i < len(names); i++ {
			if v := num(rec[i]); v != nil && keepTax(names[i]) {
				out = append(out, []any{y, area, names[i], *v})
			}
		}
	}
	return out, nil
}

// ParseTaxMonth：「63年 1月」每月各稅目。
func ParseTaxMonth(b []byte, since int) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(hdr))
	for h, i := range hdr {
		names[i] = h
	}
	var out [][]any
	for _, rec := range rows {
		y, mo, ok := rocYM(rec[0])
		if !ok || mo == 0 || y < since {
			continue
		}
		month := time.Date(y, time.Month(mo), 1, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly)
		for i := 1; i < len(rec) && i < len(names); i++ {
			if v := num(rec[i]); v != nil && keepTax(names[i]) {
				out = append(out, []any{month, names[i], *v})
			}
		}
	}
	return out, nil
}

func (p *TaxPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	since := env.Now().In(pipeline.Taipei).Year() - 10
	b, err := get(ctx, env, p.RegionURL)
	if err != nil {
		return res, err
	}
	region, err := ParseTaxRegion(b, counties, since)
	if err != nil {
		return res, err
	}
	b, err = get(ctx, env, p.MonthURL)
	if err != nil {
		return res, err
	}
	month, err := ParseTaxMonth(b, since)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(region) + len(month)
	if len(region) < 100 || len(month) < 100 {
		return res, fmt.Errorf("賦稅資料太少：地區 %d 筆、每月 %d 筆", len(region), len(month))
	}
	n, err := replaceAll(ctx, env, "data.tax_region", `INSERT INTO data.tax_region (year, area, tax, amount) VALUES`, region)
	if err != nil {
		return res, err
	}
	m, err := replaceAll(ctx, env, "data.tax_month", `INSERT INTO data.tax_month (month, tax, amount) VALUES`, month)
	res.RowsInserted = n + m
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 核發建造執照（內政部統計處，每月、各縣市） ----------

const DefaultPermitURL = "https://statis.moi.gov.tw/micst/webMain.aspx?sys=220&kind=21&type=1&funid=c0850101&cycle=41&outmode=12&utf=1&compmode=0&outkind=3&fldspc=0,36,&codspc0=0,2,3,2,6,1,9,1,12,1,15,18,"

type PermitPipeline struct{ URL string }

func (p *PermitPipeline) Dataset() pipeline.Dataset {
	return ds("building_permit", "核發建築物建造執照（各縣市每月）", "內政部統計處", "https://data.gov.tw/dataset/13481", 7*day, 126*day)
}

// ParsePermit：「114年 1月/ 新北市」的件數、住宅件數、總樓地板面積。
func ParsePermit(b []byte, counties *pipeline.Counties) ([][]any, error) {
	r := csvReader(b)
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	casesCol, homeCol, areaCol := 1, -1, -1
	for i, h := range head {
		h = strings.TrimSpace(h)
		if h == "住宿類(H類)/住宅" && homeCol < 0 {
			homeCol = i
		}
		if strings.HasPrefix(h, "總樓地板面積") {
			areaCol = i
		}
	}
	if homeCol < 0 || areaCol < 0 {
		return nil, errors.New("建照統計欄位改變了")
	}
	all, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	var out [][]any
	for _, rec := range all {
		ys, region, ok := strings.Cut(rec[0], "/")
		y, mo, ok2 := rocYM(ys)
		if !ok || !ok2 || mo == 0 || len(rec) <= areaCol {
			continue
		}
		region = strings.TrimSpace(region)
		area := ""
		if region == "區域別總計" {
			area = "TW"
		} else if c, ok := counties.Code(region); ok {
			area = c
		}
		if area == "" {
			continue
		}
		month := time.Date(y, time.Month(mo), 1, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly)
		out = append(out, []any{month, area, numOr0(rec[casesCol]), numOr0(rec[homeCol]), numOr0(rec[areaCol])})
	}
	return out, nil
}

func (p *PermitPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	now := env.Now().In(pipeline.Taipei)
	from := now.AddDate(-3, 0, 0)
	u := fmt.Sprintf("%s&ym=%d01&ymt=%d%02d", p.URL, from.Year()-1911, now.Year()-1911, int(now.Month()))
	b, err := get(ctx, env, u)
	if err != nil {
		return res, err
	}
	data, err := ParsePermit(b, counties)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 200 {
		return res, fmt.Errorf("建照統計只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.building_permit",
		`INSERT INTO data.building_permit (month, area, cases, home_cases, floor_area) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 低收入戶（衛福部，每年） ----------

const DefaultLowIncomeURL = "https://www.mohw.gov.tw/dl-102334-d982f4bd-767e-464b-b8ff-d84fd1bfc66e.html"

type LowIncomePipeline struct{ URL string }

func (p *LowIncomePipeline) Dataset() pipeline.Dataset {
	return ds("low_income", "低收入戶及中低收入戶戶數與人數", "衛生福利部社會救助及社工司", "https://data.gov.tw/dataset/178543", 30*day, 523*day)
}

func ParseLowIncome(b []byte) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	if _, ok := hdr["低收入戶人數"]; !ok {
		return nil, errors.New("低收入戶欄位改變了")
	}
	var out [][]any
	for _, rec := range rows {
		y, err := strconv.Atoi(rec[0])
		if err != nil {
			continue
		}
		out = append(out, []any{y, num(col(rec, hdr, "低收入戶戶數")), num(col(rec, hdr, "低收入戶人數")),
			num(col(rec, hdr, "中低收入戶戶數")), num(col(rec, hdr, "中低收入戶人數"))})
	}
	return out, nil
}

func (p *LowIncomePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	data, err := ParseLowIncome(b)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 5 {
		return res, fmt.Errorf("低收入戶只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.low_income",
		`INSERT INTO data.low_income (year, li_households, li_persons, mli_households, mli_persons) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 就業保險育嬰留職停薪津貼（勞保局，每月） ----------

type ParentalPipeline struct{ Base string }

func (p *ParentalPipeline) Dataset() pipeline.Dataset {
	return ds("parental_leave", "就業保險育嬰留職停薪津貼核付人數（按性別）", "勞動部勞工保險局", "https://data.gov.tw/dataset/40328", 30*day, 123*day)
}

func ParseParental(b []byte) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	var out [][]any
	for _, rec := range rows {
		m := ymRe.FindStringSubmatch(col(rec, hdr, "年月"))
		if m == nil {
			continue
		}
		out = append(out, []any{m[1] + "-" + m[2] + "-01", numOr0(col(rec, hdr, "男性核付人數")), numOr0(col(rec, hdr, "女性核付人數")),
			numOr0(col(rec, hdr, "男性核付金額")), numOr0(col(rec, hdr, "女性核付金額"))})
	}
	return out, nil
}

func (p *ParentalPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	list, err := distributions(ctx, env, p.Base, 40328)
	if err != nil {
		return res, err
	}
	seen := map[string]bool{}
	var data [][]any
	for _, d := range list {
		if d.Format != "CSV" {
			continue
		}
		b, err := get(ctx, env, d.URL)
		if err != nil {
			return res, err
		}
		rows, err := ParseParental(b)
		if err != nil {
			return res, err
		}
		for _, r := range rows {
			if !seen[r[0].(string)] {
				seen[r[0].(string)] = true
				data = append(data, r)
			}
		}
	}
	res.RowsFetched = len(data)
	if len(data) < 24 {
		return res, fmt.Errorf("育嬰津貼只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.parental_leave",
		`INSERT INTO data.parental_leave (month, male, female, male_amount, female_amount) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}
