// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/traditionalchinese"

	"dashboard.tw/backend/internal/pipeline"
)

func upsert(ctx context.Context, env pipeline.Env, head, tail string, data [][]any) (int, error) {
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, head, data, tail)
	if err != nil {
		return 0, err
	}
	return n, tx.Commit()
}

// ---------- 匯率與加權指數（期交所、證交所，每日；來源只給當月，逐日累積） ----------

const (
	DefaultFXURL    = "https://www.taifex.com.tw/data_gov/taifex_open_data.asp?data_name=DailyForeignExchangeRates"
	DefaultTAIEXURL = "https://www.twse.com.tw/indicesReport/MI_5MINS_HIST?response=open_data"
)

type MarketPipeline struct{ FXURL, TAIEXURL string }

func (p *MarketPipeline) Dataset() pipeline.Dataset {
	return ds("market_daily", "新台幣匯率與加權股價指數（每日）", "臺灣期貨交易所、臺灣證券交易所", "https://data.gov.tw/dataset/11339", day, 5*day)
}

func round(v float64, n int) float64 {
	p := math.Pow10(n)
	return math.Round(v*p) / p
}

// ParseFX：美元、人民幣、日圓、歐元兌新台幣（日圓與歐元由美元交叉換算）。
func ParseFX(b []byte) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	if _, ok := hdr["美元_新台幣(匯率)"]; !ok {
		return nil, fmt.Errorf("匯率欄位改變了")
	}
	var out [][]any
	for _, rec := range rows {
		d, err := time.ParseInLocation("20060102", rec[0], pipeline.Taipei)
		if err != nil {
			continue
		}
		date := d.Format(time.DateOnly)
		usd := num(col(rec, hdr, "美元_新台幣(匯率)"))
		if usd == nil {
			continue
		}
		out = append(out, []any{date, "美元", *usd})
		if v := num(col(rec, hdr, "人民幣_新台幣(匯率)")); v != nil {
			out = append(out, []any{date, "人民幣", round(*v, 4)})
		}
		if v := num(col(rec, hdr, "美元_日幣(匯率)")); v != nil && *v > 0 {
			out = append(out, []any{date, "日圓", round(*usd / *v, 4)})
		}
		if v := num(col(rec, hdr, "歐元_美元(匯率)")); v != nil {
			out = append(out, []any{date, "歐元", round(*usd**v, 4)})
		}
	}
	return out, nil
}

// ParseTAIEX：民國日期「1151102」的收盤指數。
func ParseTAIEX(b []byte) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	var out [][]any
	for _, rec := range rows {
		s := col(rec, hdr, "日期")
		if len(s) != 7 {
			continue
		}
		y, err1 := strconv.Atoi(s[:3])
		m, err2 := strconv.Atoi(s[3:5])
		dd, err3 := strconv.Atoi(s[5:])
		v := num(col(rec, hdr, "收盤指數"))
		if err1 != nil || err2 != nil || err3 != nil || v == nil {
			continue
		}
		out = append(out, []any{time.Date(y+1911, time.Month(m), dd, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly), "加權指數", *v})
	}
	return out, nil
}

func (p *MarketPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	b, err := get(ctx, env, p.FXURL)
	if err != nil {
		return res, err
	}
	data, err := ParseFX(b)
	if err != nil {
		return res, err
	}
	b, err = get(ctx, env, p.TAIEXURL)
	if err != nil {
		return res, err
	}
	idx, err := ParseTAIEX(b)
	if err != nil {
		return res, err
	}
	data = append(data, idx...)
	res.RowsFetched = len(data)
	if len(idx) == 0 || len(data) < 5 {
		return res, fmt.Errorf("匯率或指數是空的（指數 %d 筆）", len(idx))
	}
	res.RowsInserted, err = upsert(ctx, env, `INSERT INTO data.market_daily (date, series, value) VALUES`,
		`ON CONFLICT (date, series) DO UPDATE SET value = EXCLUDED.value WHERE data.market_daily.value IS DISTINCT FROM EXCLUDED.value`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 進出口貿易（財政部，每月） ----------

const (
	DefaultTradeURL   = "https://web02.mof.gov.tw/njswww/webMain.aspx?sys=220&ym=9000&kind=21&type=4&funid=i8101&cycle=41&outmode=12&compmode=00&outkind=1&fld0=1&codlst0=11001001&utf=1"
	DefaultExportsURL = "https://service.mof.gov.tw/public/data/statistic/trade/u2010ex.csv"
	DefaultImportsURL = "https://service.mof.gov.tw/public/data/statistic/trade/u2010im.csv"
)

type TradePipeline struct{ TotalURL, ExportsURL, ImportsURL string }

func (p *TradePipeline) Dataset() pipeline.Dataset {
	return ds("trade", "進出口貿易值（總額與主要國家）", "財政部統計處", "https://data.gov.tw/dataset/8378", 7*day, 66*day)
}

// ParseTradeTotal：「90年 1月」的出口、進口總值（百萬美元）。
func ParseTradeTotal(b []byte, since int) ([][]any, error) {
	_, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	var out [][]any
	for _, rec := range rows {
		y, m, ok := rocYM(rec[0])
		if !ok || m == 0 || y < since || len(rec) < 4 {
			continue
		}
		ex, im := num(rec[2]), num(rec[3])
		if ex == nil || im == nil {
			continue
		}
		out = append(out, []any{time.Date(y, time.Month(m), 1, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly), *ex, *im})
	}
	return out, nil
}

var tradeMonthRe = regexp.MustCompile(`^(\d{4})年(\d{1,2})月$`)

// ParseTradeCountry 讀 Big5 的國別檔，flow 是「出口」或「進口」，金額為千美元。
func ParseTradeCountry(body []byte, flow string, since int) ([][]any, error) {
	b, err := traditionalchinese.Big5.NewDecoder().Bytes(body)
	if err != nil {
		return nil, err
	}
	r := csvReader(b)
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	names := make([]string, len(head))
	for i, h := range head {
		names[i] = strings.TrimSuffix(strings.TrimSpace(h), "(千元)")
	}
	all, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	var out [][]any
	for _, rec := range all {
		m := tradeMonthRe.FindStringSubmatch(strings.TrimSpace(rec[0]))
		if m == nil {
			continue
		}
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		if y < since {
			continue
		}
		month := time.Date(y, time.Month(mo), 1, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly)
		for i := 1; i < len(rec) && i < len(names); i++ {
			if v := num(rec[i]); v != nil && names[i] != "" {
				out = append(out, []any{month, names[i], flow, *v})
			}
		}
	}
	return out, nil
}

func (p *TradePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	now := env.Now().In(pipeline.Taipei).Year()
	b, err := get(ctx, env, p.TotalURL)
	if err != nil {
		return res, err
	}
	total, err := ParseTradeTotal(b, now-10)
	if err != nil {
		return res, err
	}
	var country [][]any
	for flow, u := range map[string]string{"出口": p.ExportsURL, "進口": p.ImportsURL} {
		b, err := get(ctx, env, u)
		if err != nil {
			return res, err
		}
		rows, err := ParseTradeCountry(b, flow, now-3)
		if err != nil {
			return res, err
		}
		country = append(country, rows...)
	}
	res.RowsFetched = len(total) + len(country)
	if len(total) < 24 || len(country) < 1000 {
		return res, fmt.Errorf("貿易資料太少：總額 %d 筆、國別 %d 筆", len(total), len(country))
	}
	n, err := replaceAll(ctx, env, "data.trade_month", `INSERT INTO data.trade_month (month, exports, imports) VALUES`, total)
	if err != nil {
		return res, err
	}
	m, err := replaceAll(ctx, env, "data.trade_country", `INSERT INTO data.trade_country (month, country, flow, value) VALUES`, country)
	res.RowsInserted = n + m
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 工業生產指數與外銷訂單（經濟部統計處，每月） ----------

const (
	DefaultIPIURL    = "https://service.moea.gov.tw/EE520/opendata/d.csv"
	DefaultOrdersURL = "https://service.moea.gov.tw/EE520/opendata/b.csv"
)

type IndustryPipeline struct{ IPIURL, OrdersURL string }

func (p *IndustryPipeline) Dataset() pipeline.Dataset {
	return ds("industry_stat", "工業生產指數與外銷訂單", "經濟部統計處", "https://data.gov.tw/dataset/6607", 7*day, 81*day)
}

// rocMonth：「11509」→ 2025-09-01。
func rocMonth(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if len(s) != 5 {
		return "", false
	}
	y, err1 := strconv.Atoi(s[:3])
	m, err2 := strconv.Atoi(s[3:])
	if err1 != nil || err2 != nil || m < 1 || m > 12 {
		return "", false
	}
	return time.Date(y+1911, time.Month(m), 1, 0, 0, 0, 0, pipeline.Taipei).Format(time.DateOnly), true
}

func ParseIPI(b []byte, since string) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	seen := map[[2]string]bool{}
	var out [][]any
	for _, rec := range rows {
		if col(rec, hdr, "統計項目") != "生產指數" {
			continue
		}
		month, ok := rocMonth(col(rec, hdr, "資料期(民國年)"))
		ind := col(rec, hdr, "行業別")
		v := num(col(rec, hdr, "統計值(指數)"))
		k := [2]string{month, ind}
		if !ok || month < since || v == nil || ind == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, []any{month, ind, *v})
	}
	return out, nil
}

func ParseOrders(b []byte) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	var out [][]any
	for _, rec := range rows {
		month, ok := rocMonth(col(rec, hdr, "資料期(民國年)"))
		v := num(col(rec, hdr, "統計值(美元)"))
		if ok && v != nil && col(rec, hdr, "統計項目") == "外銷訂單金額" {
			out = append(out, []any{month, *v})
		}
	}
	return out, nil
}

func (p *IndustryPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	since := fmt.Sprintf("%d-01-01", env.Now().In(pipeline.Taipei).Year()-10)
	b, err := get(ctx, env, p.IPIURL)
	if err != nil {
		return res, err
	}
	ipi, err := ParseIPI(b, since)
	if err != nil {
		return res, err
	}
	b, err = get(ctx, env, p.OrdersURL)
	if err != nil {
		return res, err
	}
	orders, err := ParseOrders(b)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(ipi) + len(orders)
	if len(ipi) < 1000 || len(orders) < 24 {
		return res, fmt.Errorf("工業資料太少：生產指數 %d 筆、外銷訂單 %d 筆", len(ipi), len(orders))
	}
	n, err := replaceAll(ctx, env, "data.industry_index", `INSERT INTO data.industry_index (month, industry, value) VALUES`, ipi)
	if err != nil {
		return res, err
	}
	m, err := replaceAll(ctx, env, "data.export_orders", `INSERT INTO data.export_orders (month, usd_million) VALUES`, orders)
	res.RowsInserted = n + m
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 來台旅客（觀光署，每年按國籍） ----------

const DefaultVisitorURL = "https://stat.taiwan.net.tw/data/opendata/11"

type VisitorPipeline struct{ URL string }

func (p *VisitorPipeline) Dataset() pipeline.Dataset {
	return ds("visitor_arrival", "來台旅客人次（按國籍，每年）", "交通部觀光署", "https://data.gov.tw/dataset/45537", 30*day, 523*day)
}

var asciiRe = regexp.MustCompile(`\s*[A-Za-z][A-Za-z .,'&()-]*$`)

// ParseVisitors：寬表（各年一欄），國名只留中文最後一段，例如「東南亞地區 越南 Vietnam」→ 越南。
func ParseVisitors(b []byte) ([][]any, error) {
	r := csvReader(b)
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	all, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	var out [][]any
	for _, rec := range all {
		if len(rec) < 3 {
			continue
		}
		name := strings.TrimSpace(asciiRe.ReplaceAllString(rec[1], ""))
		if f := strings.Fields(name); len(f) > 0 {
			name = f[len(f)-1]
		}
		region := strings.TrimSpace(rec[0])
		for i := 2; i < len(rec) && i < len(head); i++ {
			y, err := strconv.Atoi(strings.TrimSpace(head[i]))
			v := num(rec[i])
			if err != nil || v == nil {
				continue
			}
			out = append(out, []any{y, region, name, *v})
		}
	}
	return out, nil
}

func (p *VisitorPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	data, err := ParseVisitors(b)
	if err != nil {
		return res, err
	}
	// 同一地區同名（例如兩個「其他地區」）加總
	sum := map[[3]string]float64{}
	var order [][3]string
	for _, r := range data {
		k := [3]string{strconv.Itoa(r[0].(int)), r[1].(string), r[2].(string)}
		if _, ok := sum[k]; !ok {
			order = append(order, k)
		}
		sum[k] += r[3].(float64)
	}
	var rows [][]any
	for _, k := range order {
		y, _ := strconv.Atoi(k[0])
		rows = append(rows, []any{y, k[1], k[2], sum[k]})
	}
	res.RowsFetched = len(rows)
	if len(rows) < 200 {
		return res, fmt.Errorf("來台旅客只有 %d 筆", len(rows))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.visitor_year", `INSERT INTO data.visitor_year (year, region, country, visitors) VALUES`, rows)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 農產品生產量值（農業部，每年） ----------

const DefaultCropURL = "https://data.moa.gov.tw/Service/OpenData/TransService.aspx?UnitId=ABTXmIWuosiO&FOTT=CSV&IsTransData=1"

type CropPipeline struct{ URL string }

func (p *CropPipeline) Dataset() pipeline.Dataset {
	return ds("crop_output", "農產品生產量值（每年）", "農業部", "https://data.gov.tw/dataset/94999", 30*day, 523*day)
}

func ParseCrops(b []byte) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	if _, ok := hdr["crop_name"]; !ok {
		return nil, fmt.Errorf("農產品欄位改變了")
	}
	seen := map[[2]string]bool{}
	var out [][]any
	for _, rec := range rows {
		y, err := strconv.Atoi(col(rec, hdr, "year"))
		name := col(rec, hdr, "crop_name")
		k := [2]string{col(rec, hdr, "year"), name}
		if err != nil || name == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, []any{y + 1911, name, num(col(rec, hdr, "output")), num(col(rec, hdr, "output_value"))})
	}
	return out, nil
}

func (p *CropPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	data, err := ParseCrops(b)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 200 {
		return res, fmt.Errorf("農產品只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.crop_output", `INSERT INTO data.crop_output (year, crop, output, value) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}
