// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package nhi 抓健保署資料開放平台（info.nhi.gov.tw）的資料集。
// 平台的 dump API 一次回傳整個資料資源的 zip（內含一個 CSV）。
package nhi

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultBase = "https://info.nhi.gov.tw/api/iode0010/v1"

const srcPage = "https://info.nhi.gov.tw/IODE0000/IODE0000S06"

// EachCSV 逐列讀 CSV，第一列是表頭。
func EachCSV(b []byte, fn func(rec []string) error) error {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	r.ReuseRecord = true
	if _, err := r.Read(); err != nil {
		return fmt.Errorf("read header: %w", err)
	}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		for i := range rec {
			rec[i] = strings.TrimSpace(rec[i])
		}
		if err := fn(rec); err != nil {
			return err
		}
	}
}

func unzipCSV(body []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, fmt.Errorf("健保署回傳的不是 zip：%w", err)
	}
	for _, f := range zr.File {
		if !strings.HasSuffix(strings.ToLower(f.Name), ".csv") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(io.LimitReader(rc, 300<<20))
	}
	return nil, errors.New("zip 裡沒有 CSV")
}

func dump(ctx context.Context, env pipeline.Env, base, rid string) ([]byte, error) {
	url := base + "/dump/datastore/" + rid
	body, err := env.Fetch.Get(ctx, url, url)
	if err != nil {
		return nil, err
	}
	return unzipCSV(body)
}

func knownCounties(ctx context.Context, env pipeline.Env) (map[string]bool, error) {
	rows, err := env.DB.QueryContext(ctx, `SELECT code FROM ref.county`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out[c] = true
	}
	return out, rows.Err()
}

func countyOf(known map[string]bool, s string) any {
	if len(s) >= 5 && known[s[:5]] {
		return s[:5]
	}
	return nil
}

func num(s string) *float64 {
	v, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
	if err != nil {
		return nil
	}
	return &v
}

func round4(v float64) float64 { return float64(int64(v*10000+0.5)) / 10000 }

var cnQuarter = map[string]string{"一": "1", "二": "2", "三": "3", "四": "4"}
var quarterRe = regexp.MustCompile(`^(\d{4})(?:Q([1-4])|年第([一二三四])季)$`)

// Quarter 把「2016Q1」或「2009年第一季」轉成 2016Q1。
func Quarter(s string) string {
	m := quarterRe.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	if m[2] != "" {
		return m[1] + "Q" + m[2]
	}
	return m[1] + "Q" + cnQuarter[m[3]]
}

func quarterEnd(q string) time.Time {
	y, _ := strconv.Atoi(q[:4])
	n := int(q[5] - '0')
	return time.Date(y, time.Month(n*3), 1, 0, 0, 0, 0, pipeline.Taipei).AddDate(0, 1, -1)
}

func replaceAll(ctx context.Context, env pipeline.Env, table, head string, data [][]any) (int, error) {
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM `+table); err != nil {
		return 0, err
	}
	n, err := pipeline.InsertRows(ctx, tx, head, data, "")
	if err != nil {
		return 0, fmt.Errorf("insert %s: %w", table, err)
	}
	return n, tx.Commit()
}

// ---------- 醫療品質指標（每季、每家院所） ----------

type Indicator struct {
	Key   string
	RID   string
	Scale float64 // 來源是比率時 ×100；0 表示依全國值判斷（小於 1 視為比率）
}

var Indicators = []Indicator{
	{"triage1_8h", "A21003000I-E3001E-001", 100},
	{"triage2_8h", "A21003000I-E3001D-001", 100},
	{"triage3_8h", "A21003000I-E3001C-001", 100},
	{"hospice", "A21030000I-E3001L-001", 100},
	{"antibiotic", "A21030000I-E33005-001", 0},
	{"checkup_40_64", "A21030000I-E3300L-001", 100},
	{"checkup_65", "A21030000I-E3300M-001", 100},
	{"checkup_u3", "A21030000I-E3300N-001", 100},
	{"checkup_3_6", "A21030000I-E3300O-001", 100},
}

type IndicatorRow struct {
	Quarter, HospID, HospName, County string
	Value, National                   *float64
}

// ParseIndicator 讀指標 CSV：第一欄季別，第三欄縣市，第四、五欄院所，倒數第三欄院所值，最後一欄全國值。
func ParseIndicator(b []byte, scale float64, fn func(IndicatorRow)) error {
	return EachCSV(b, func(rec []string) error {
		if len(rec) < 8 {
			return nil
		}
		q := Quarter(rec[0])
		if q == "" || rec[3] == "" {
			return nil
		}
		r := IndicatorRow{Quarter: q, County: rec[2], HospID: rec[3], HospName: rec[4]}
		scale := scale
		if scale == 0 {
			// 抗生素使用率早期是百分比，近年改成比率
			scale = 1
			if n := num(rec[len(rec)-1]); n != nil && *n < 1 {
				scale = 100
			}
		}
		if v := num(rec[len(rec)-3]); v != nil {
			x := round4(*v * scale)
			r.Value = &x
		}
		if v := num(rec[len(rec)-1]); v != nil {
			x := round4(*v * scale)
			r.National = &x
		}
		fn(r)
		return nil
	})
}

type IndicatorPipeline struct{ Base string }

func (p *IndicatorPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "nhi_indicator", Name: "健保醫療品質指標（急診轉入病房、安寧、抗生素、健檢普及率）",
		SourceAgency: "衛生福利部中央健康保險署", SourceURL: srcPage,
		UpdateFreq: 91 * 24 * time.Hour, StaleAfter: 293 * 24 * time.Hour}
}

func (p *IndicatorPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	known, err := knownCounties(ctx, env)
	if err != nil {
		return res, err
	}
	// 院所明細只留最近兩年，全國值留全部
	cutoff := fmt.Sprintf("%dQ1", env.Now().In(pipeline.Taipei).Year()-1)
	var rows, nat [][]any
	latest := ""
	for _, ind := range Indicators {
		b, err := dump(ctx, env, p.Base, ind.RID)
		if err != nil {
			return res, fmt.Errorf("%s: %w", ind.Key, err)
		}
		seenN := map[string]bool{}
		seen := map[[2]string]bool{}
		err = ParseIndicator(b, ind.Scale, func(r IndicatorRow) {
			res.RowsFetched++
			if r.National != nil && !seenN[r.Quarter] {
				seenN[r.Quarter] = true
				nat = append(nat, []any{ind.Key, r.Quarter, *r.National})
			}
			if r.Quarter < cutoff || seen[[2]string{r.Quarter, r.HospID}] {
				return
			}
			seen[[2]string{r.Quarter, r.HospID}] = true
			rows = append(rows, []any{ind.Key, r.Quarter, r.HospID, r.HospName, countyOf(known, r.County), r.Value})
			if r.Quarter > latest {
				latest = r.Quarter
			}
		})
		if err != nil {
			return res, fmt.Errorf("%s: %w", ind.Key, err)
		}
	}
	if len(rows) == 0 {
		return res, errors.New("健保指標是空的")
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.nhi_indicator WHERE quarter < $1`, cutoff); err != nil {
		return res, err
	}
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.nhi_indicator (indicator, quarter, hosp_id, hosp_name, county_code, value_pct) VALUES`, rows,
		`ON CONFLICT (indicator, quarter, hosp_id) DO UPDATE SET hosp_name = EXCLUDED.hosp_name, county_code = EXCLUDED.county_code, value_pct = EXCLUDED.value_pct
		WHERE (data.nhi_indicator.hosp_name, data.nhi_indicator.county_code, data.nhi_indicator.value_pct)
		      IS DISTINCT FROM (EXCLUDED.hosp_name, EXCLUDED.county_code, EXCLUDED.value_pct)`)
	if err != nil {
		return res, fmt.Errorf("upsert nhi indicator: %w", err)
	}
	m, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.nhi_indicator_national (indicator, quarter, national_pct) VALUES`, nat,
		`ON CONFLICT (indicator, quarter) DO UPDATE SET national_pct = EXCLUDED.national_pct
		WHERE data.nhi_indicator_national.national_pct IS DISTINCT FROM EXCLUDED.national_pct`)
	if err != nil {
		return res, fmt.Errorf("upsert nhi national: %w", err)
	}
	res.RowsInserted = n + m
	res.ObserveTime(quarterEnd(latest))
	return res, tx.Commit()
}

// ---------- CT、MRI 設備 ----------

type ImagingPipeline struct{ Base string }

func (p *ImagingPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "imaging_device", Name: "醫院電腦斷層（CT）與磁振造影（MRI）設備",
		SourceAgency: "衛生福利部中央健康保險署", SourceURL: srcPage,
		StaleAfter: 423 * 24 * time.Hour} // 不定期更新
}

// ParseImaging：分區、縣市、院所代碼、名稱、特約類別、廠牌、型號、切數或磁場強度、機齡、備註。
func ParseImaging(b []byte, kind string, known map[string]bool) ([][]any, error) {
	var out [][]any
	err := EachCSV(b, func(rec []string) error {
		if len(rec) < 9 || rec[2] == "" {
			return nil
		}
		var age any
		if v, err := strconv.Atoi(rec[8]); err == nil {
			age = v
		}
		out = append(out, []any{kind, rec[2], rec[3], countyOf(known, rec[1]), rec[5], rec[6], num(rec[7]), age})
		return nil
	})
	return out, err
}

func (p *ImagingPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	known, err := knownCounties(ctx, env)
	if err != nil {
		return res, err
	}
	var data [][]any
	for kind, rid := range map[string]string{"CT": "A21030000I-E3001J-001", "MRI": "A21030000I-E3001K-001"} {
		b, err := dump(ctx, env, p.Base, rid)
		if err != nil {
			return res, err
		}
		rows, err := ParseImaging(b, kind, known)
		if err != nil {
			return res, fmt.Errorf("%s: %w", kind, err)
		}
		data = append(data, rows...)
	}
	res.RowsFetched = len(data)
	if len(data) < 100 {
		return res, fmt.Errorf("CT、MRI 設備只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.imaging_device",
		`INSERT INTO data.imaging_device (kind, hosp_id, hosp_name, county_code, brand, model, spec, age_years) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 自付差額特材收費 ----------

type SelfPayPipeline struct{ Base string }

func (p *SelfPayPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "self_pay_item", Name: "民眾自付差額特材收費情形",
		SourceAgency: "衛生福利部中央健康保險署", SourceURL: srcPage,
		UpdateFreq: 7 * 24 * time.Hour, StaleAfter: 16 * 24 * time.Hour}
}

// ParseSelfPay：縣市、特約類別、院所代碼、名稱、簡稱、品項類別、功能分類、中文名稱、英文名稱、品項代碼、許可證、健保給付點數、院所收費……
func ParseSelfPay(b []byte, known map[string]bool) ([][]any, error) {
	var out [][]any
	seen := map[[2]string]bool{}
	err := EachCSV(b, func(rec []string) error {
		if len(rec) < 13 || rec[2] == "" || rec[9] == "" || seen[[2]string{rec[2], rec[9]}] {
			return nil
		}
		price := num(rec[12])
		if price == nil {
			return nil
		}
		seen[[2]string{rec[2], rec[9]}] = true
		out = append(out, []any{rec[2], rec[3], countyOf(known, rec[0]), rec[5], rec[6], rec[9], rec[7], num(rec[11]), *price})
		return nil
	})
	return out, err
}

func (p *SelfPayPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	known, err := knownCounties(ctx, env)
	if err != nil {
		return res, err
	}
	b, err := dump(ctx, env, p.Base, "A21030000I-E4200F-001")
	if err != nil {
		return res, err
	}
	data, err := ParseSelfPay(b, known)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 1000 {
		return res, fmt.Errorf("自付差額品項只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.self_pay_item",
		`INSERT INTO data.self_pay_item (hosp_id, hosp_name, county_code, category, func_class, item_code, name, nhi_points, price) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 居家醫療整合照護 ----------

type HomeCarePipeline struct{ Base string }

func (p *HomeCarePipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "home_care", Name: "居家醫療整合照護計畫參與院所",
		SourceAgency: "衛生福利部中央健康保險署", SourceURL: srcPage,
		UpdateFreq: 7 * 24 * time.Hour, StaleAfter: 16 * 24 * time.Hour}
}

func (p *HomeCarePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	b, err := dump(ctx, env, p.Base, "A21030000I-D2000H-001")
	if err != nil {
		return res, err
	}
	today := env.Now().In(pipeline.Taipei).Format("20060102")
	var data [][]any
	seen := map[[2]string]bool{}
	// 醫事機構代碼、名稱、主責註記、地址、電話、生效起日、生效迄日、團隊代碼、團隊名稱
	err = EachCSV(b, func(rec []string) error {
		if len(rec) < 9 || rec[0] == "" || rec[7] == "" || rec[6] < today || seen[[2]string{rec[0], rec[7]}] {
			return nil
		}
		seen[[2]string{rec[0], rec[7]}] = true
		var county any
		if c, ok := counties.CodeFromAddress(rec[3]); ok {
			county = c
		}
		data = append(data, []any{rec[0], rec[1], county, rec[7], rec[8], rec[2] == "V"})
		return nil
	})
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 500 {
		return res, fmt.Errorf("居家醫療院所只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.home_care",
		`INSERT INTO data.home_care (hosp_id, hosp_name, county_code, team_code, team_name, lead) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 健保藥品申報量（年檔） ----------

type DrugPipeline struct{ Base string }

func (p *DrugPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "drug_claim", Name: "健保藥品申報量（依藥品分類分組）",
		SourceAgency: "衛生福利部中央健康保險署", SourceURL: srcPage,
		UpdateFreq: 30 * 24 * time.Hour, StaleAfter: 223 * 24 * time.Hour}
}

var spaceRe = regexp.MustCompile(`\s+`)

func drugName(s string) string {
	s = spaceRe.ReplaceAllString(s, " ")
	return strings.ReplaceAll(s, " ， ", "，")
}

// ParseDrug 依分類分組加總醫令量：費用年、藥品代碼、分類分組名稱、起始年月、結束年月、男、女、合計……
func ParseDrug(b []byte) (map[[2]string]float64, map[string]int, error) {
	sum := map[[2]string]float64{}
	months := map[string]int{}
	err := EachCSV(b, func(rec []string) error {
		if len(rec) < 8 || rec[0] == "" || rec[2] == "" {
			return nil
		}
		v := num(rec[7])
		if v == nil {
			return nil
		}
		sum[[2]string{rec[0], drugName(rec[2])}] += *v
		if len(rec[3]) == 5 && len(rec[4]) == 5 {
			s, _ := strconv.Atoi(rec[3][3:])
			e, _ := strconv.Atoi(rec[4][3:])
			if e-s+1 > months[rec[0]] {
				months[rec[0]] = e - s + 1
			}
		}
		return nil
	})
	return sum, months, err
}

func (p *DrugPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	url := p.Base + "/rest/dataset/A21030000I-E41005"
	meta, err := env.Fetch.Get(ctx, url, url)
	if err != nil {
		return res, err
	}
	var d struct {
		Distribution []struct {
			ResourceID string `json:"resourceID"`
		} `json:"distribution"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(meta), &d); err != nil {
		return res, fmt.Errorf("decode drug metadata: %w", err)
	}
	var data [][]any
	for _, r := range d.Distribution {
		b, err := dump(ctx, env, p.Base, r.ResourceID)
		if err != nil {
			// 舊年度的檔案有時下載不到，略過
			res.Warnf("%s: %v", r.ResourceID, err)
			continue
		}
		sum, months, err := ParseDrug(b)
		if err != nil {
			return res, fmt.Errorf("%s: %w", r.ResourceID, err)
		}
		for k, v := range sum {
			y, err := strconv.Atoi(k[0])
			if err != nil {
				continue
			}
			data = append(data, []any{y + 1911, k[1], v, months[k[0]]})
		}
	}
	res.RowsFetched = len(data)
	if len(data) < 1000 {
		return res, fmt.Errorf("藥品申報量只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.drug_claim",
		`INSERT INTO data.drug_claim (year, name, qty, months) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

func (p *IndicatorPipeline) MinGap() pipeline.Gap { return pipeline.NHIGap }
func (p *ImagingPipeline) MinGap() pipeline.Gap   { return pipeline.NHIGap }
func (p *SelfPayPipeline) MinGap() pipeline.Gap   { return pipeline.NHIGap }
func (p *HomeCarePipeline) MinGap() pipeline.Gap  { return pipeline.NHIGap }
func (p *DrugPipeline) MinGap() pipeline.Gap      { return pipeline.NHIGap }
