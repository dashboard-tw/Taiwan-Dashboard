// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package enforcement 抓警政署警政統計查詢網的取締酒駕與交通違規舉發件數（按機關別分，每月）。
package enforcement

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// 機關別：總計、新北市、臺北市、桃園市、臺中市、臺南市、高雄市（新舊合併）與 16 個縣市，不含改制前、署所屬機關、國道
const Codes = "110110100100100111111111111111100"

// {funid}、{from}、{to} 會被換掉，from、to 是民國年月
const DefaultURL = "https://ba.npa.gov.tw/statis/webMain.aspx?sys=220&funid={funid}&yynm=1&ymf={from}&ymt={to}" +
	"&cycle=41&outkind=3&outmode=3&outmode2=3&fldlst=1&codlst0=" + Codes + "&compmode=0&plus=0"

type Item struct {
	FunID string
	Name  string
}

var DefaultItems = []Item{
	{"q06030101", "酒後駕車"},
	{"q06020201", "超速"},
	{"q06020301", "危險駕車"},
	{"q06020401", "違規停車"},
	{"q06020501", "不依規定轉彎"},
	{"q06020601", "闖紅燈"},
	{"q06020701", "未繫安全帶"},
	{"q06020801", "未戴安全帽"},
	{"q06020901", "其他"},
}

const nationalName = "機關別總計(全選)"

type Row struct {
	Month    time.Time
	Agency   string // 機關別總計(全選) 是全國
	Cases    int
	National bool
}

var monthRe = regexp.MustCompile(`^(\d+)年\s*(\d+)月$`)

// Parse keeps the monthly rows; period totals like 115年 (1~10月) are skipped.
func Parse(body []byte) ([]Row, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 3 || strings.TrimSpace(header[0]) != "統計期" || strings.TrimSpace(header[1]) != "機關別" {
		return nil, errors.New("警政統計的欄位格式改變了")
	}
	width := len(header)
	var out []Row
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) != width {
			continue
		}
		m := monthRe.FindStringSubmatch(strings.TrimSpace(rec[0]))
		if m == nil {
			continue
		}
		if width == 4 && !strings.HasPrefix(strings.TrimSpace(rec[2]), "總計") {
			continue
		}
		roc, _ := strconv.Atoi(m[1])
		mon, _ := strconv.Atoi(m[2])
		if mon < 1 || mon > 12 {
			continue
		}
		v := strings.TrimSpace(rec[width-1])
		if v == "－" {
			v = "0"
		}
		n, err := pipeline.ParseNumber(v)
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", rec[0], rec[1], err)
		}
		cases := 0
		if n != nil {
			cases = int(math.Round(*n))
		}
		agency := strings.TrimSpace(rec[1])
		out = append(out, Row{
			Month:    time.Date(roc+1911, time.Month(mon), 1, 0, 0, 0, 0, pipeline.Taipei),
			Agency:   agency,
			Cases:    cases,
			National: agency == nationalName,
		})
	}
	return out, nil
}

type Pipeline struct {
	URL   string
	Items []Item
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "traffic_enforcement",
		Name:         "各縣市每月取締酒駕與交通違規舉發件數",
		SourceAgency: "內政部警政署",
		SourceURL:    "https://ba.npa.gov.tw/statis/webMain.aspx?k=defjsp",
		UpdateFreq:   30 * 24 * time.Hour,
		StaleAfter:   106 * 24 * time.Hour,
	}
}

func roc(t time.Time) string {
	return fmt.Sprintf("%d%02d", t.Year()-1911, int(t.Month()))
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	items := p.Items
	if len(items) == 0 {
		items = DefaultItems
	}
	now := env.Now().In(pipeline.Taipei)
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, pipeline.Taipei).AddDate(-2, -2, 0)
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	var countyData, nationalData [][]any
	var latest time.Time
	unknown := map[string]bool{}
	for _, it := range items {
		url := strings.NewReplacer("{funid}", it.FunID, "{from}", roc(from), "{to}", roc(now)).Replace(p.URL)
		body, err := env.Fetch.Get(ctx, url, url)
		if err != nil {
			return res, fmt.Errorf("%s: %w", it.Name, err)
		}
		rows, err := Parse(body)
		if err != nil {
			return res, fmt.Errorf("%s: %w", it.Name, err)
		}
		if len(rows) == 0 {
			return res, fmt.Errorf("%s的舉發件數是空的", it.Name)
		}
		res.RowsFetched += len(rows)
		seen := map[string]bool{}
		for _, r := range rows {
			month := r.Month.Format(time.DateOnly)
			if r.National {
				nationalData = append(nationalData, []any{month, it.Name, r.Cases})
				if r.Month.After(latest) {
					latest = r.Month
				}
				continue
			}
			code, ok := counties.Code(r.Agency)
			if !ok {
				if !unknown[r.Agency] {
					unknown[r.Agency] = true
					res.Warnf("機關「%s」對不到縣市代碼", r.Agency)
				}
				continue
			}
			key := month + code
			if seen[key] {
				res.Warnf("%s %s %s 重複出現", it.Name, month, r.Agency)
				continue
			}
			seen[key] = true
			countyData = append(countyData, []any{month, code, it.Name, r.Cases})
		}
	}
	if len(nationalData) == 0 {
		return res, errors.New("沒有全國總計")
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.traffic_enforcement_month (month, county_code, item, cases) VALUES`, countyData,
		`ON CONFLICT (month, county_code, item) DO UPDATE SET cases = EXCLUDED.cases
		WHERE data.traffic_enforcement_month.cases IS DISTINCT FROM EXCLUDED.cases`)
	if err != nil {
		return res, fmt.Errorf("upsert county: %w", err)
	}
	res.RowsInserted += n
	n, err = pipeline.InsertRows(ctx, tx, `INSERT INTO data.traffic_enforcement_national (month, item, cases) VALUES`, nationalData,
		`ON CONFLICT (month, item) DO UPDATE SET cases = EXCLUDED.cases
		WHERE data.traffic_enforcement_national.cases IS DISTINCT FROM EXCLUDED.cases`)
	if err != nil {
		return res, fmt.Errorf("upsert national: %w", err)
	}
	res.RowsInserted += n
	res.ObserveTime(latest.AddDate(0, 1, -1))
	return res, tx.Commit()
}
