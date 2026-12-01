// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package labor 抓勞動部公布的違反勞動法令事業單位名單。
package labor

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

type Source struct {
	Law string
	URL string
}

// data.gov.tw 109896、109897、155978
var DefaultSources = []Source{
	{"勞動基準法", "https://apiservice.mol.gov.tw/OdService/download/A17000000J-030225-svj"},
	{"性別平等工作法", "https://apiservice.mol.gov.tw/OdService/download/A17000000J-030226-sop"},
	{"職業安全衛生法", "https://apiservice.mol.gov.tw/OdService/download/A17000000J-030466-h0a"},
}

// 保留最近三年的公布紀錄
const keepMonths = 36

type Violation struct {
	Authority   string
	Published   time.Time
	Decided     *time.Time
	DocNo       string
	Unit        string // 空字串：個人雇主
	Articles    []string
	LawArticles string
	Content     string
	Fine        *float64
	Location    string
}

var (
	hanName    = regexp.MustCompile(`^\p{Han}{2,4}$`)
	trailParen = regexp.MustCompile(`\(+([^()]*)\)+$`)
	branchTail = regexp.MustCompile(`(廠|處|所|店|部|中心|館|站|場|行|院|區|門市)$`)
	bizSuffix  = regexp.MustCompile(`(行|店|社|院|局|所|館|宮|廟|坊|園|號|司|廠|會|室|堂|處|部|屋|家|舖|鋪|苑|軒|樓|莊|場|站|吧)$`)
)

// CleanUnitName 去掉負責人姓名，只留事業單位名稱。整個欄位只有人名時回傳空字串。
func CleanUnitName(s string) string {
	r := strings.NewReplacer("\r", "", "\n", "", "\t", "", "[", "", "]", "", "【", "", "】", "", "（", "(", "）", ")", "　", " ")
	n := strings.Join(strings.Fields(r.Replace(s)), " ")
	structured := false
	if i := strings.Index(n, "即"); i > 0 && hanName.MatchString(n[:i]) {
		n = n[i+len("即"):]
		structured = true
	}
	for {
		m := trailParen.FindStringSubmatchIndex(n)
		if m == nil || m[0] == 0 || strings.HasSuffix(strings.TrimSpace(n[m[2]:m[3]]), "型") {
			break
		}
		n = strings.TrimSpace(n[:m[0]])
		structured = true
	}
	if strings.HasSuffix(n, ")") && strings.Count(n, "(") < strings.Count(n, ")") {
		n = strings.TrimSuffix(n, ")")
		structured = true
	}
	if i := strings.LastIndex(n, "("); i > 0 && strings.Count(n, "(") > strings.Count(n, ")") {
		n = n[:i]
		structured = true
	}
	if i := strings.LastIndex(n, "公司"); i > 0 {
		if tail := strings.TrimSpace(n[i+len("公司"):]); tail != "" && !branchTail.MatchString(tail) {
			n = n[:i+len("公司")]
			structured = true
		}
	}
	n = strings.TrimSpace(n)
	if !structured && hanName.MatchString(n) && !bizSuffix.MatchString(n) {
		return ""
	}
	return n
}

var (
	articleRe  = regexp.MustCompile(`(\p{Han}*?)第?\s*0*(\d+)\s*(?:-\s*(\d+)|之\s*(\d+))?\s*條(?:\s*之\s*(\d+))?`)
	lawNameEnd = regexp.MustCompile(`(法|條例|規則|標準|辦法|準則|細則)$`)
	lawAlias   = map[string]string{
		"勞基法":     "勞動基準法",
		"性平法":     "性別平等工作法",
		"性工法":     "性別平等工作法",
		"性別工作平等法": "性別平等工作法",
		"職安法":     "職業安全衛生法",
	}
)

func lawName(s string) string {
	if a, ok := lawAlias[s]; ok {
		return a
	}
	if h := len(s) / 2; h > 0 && len(s)%2 == 0 && s[:h] == s[h:] {
		return lawName(s[:h])
	}
	return s
}

// Articles 把「違法法規法條」整理成條為單位的清單。「A暨B」只取前面較具體的 A。
func Articles(raw, defaultLaw string) []string {
	var out []string
	seen := map[string]bool{}
	law := defaultLaw
	for _, clause := range strings.FieldsFunc(raw, func(r rune) bool { return r == ';' || r == '；' || r == '\n' }) {
		clause, _, _ = strings.Cut(clause, "暨")
		for _, m := range articleRe.FindAllStringSubmatch(clause, -1) {
			if p := lawName(m[1]); lawNameEnd.MatchString(p) {
				law = p
			}
			a := law + "第" + m[2] + "條"
			if sub := m[3] + m[4] + m[5]; sub != "" {
				a += "之" + sub
			}
			if !seen[a] {
				seen[a] = true
				out = append(out, a)
			}
		}
	}
	return out
}

func parseDate(s string) (time.Time, bool) {
	t, err := pipeline.ParseTaipeiTime(s, "20060102", "2006/01/02", "2006-01-02", "2006/1/2")
	return t, err == nil
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// ParseViolations 讀勞動部的違法公布 CSV，公告日期讀不到的列略過並計數。
func ParseViolations(b []byte, law string) ([]Violation, int, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(b)))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	header, err := r.Read()
	if err != nil {
		return nil, 0, fmt.Errorf("read header: %w", err)
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.TrimSpace(h)] = i
	}
	for _, h := range []string{"主管機關", "公告日期", "處分日期", "處分字號", "事業單位名稱或負責人", "違法法規法條", "違反法規內容"} {
		if _, ok := idx[h]; !ok {
			return nil, 0, fmt.Errorf("%s 違法名單少了欄位 %s", law, h)
		}
	}
	fineCol := "罰鍰金額"
	if _, ok := idx[fineCol]; !ok {
		fineCol = ""
	}
	col := func(rec []string, name string) string {
		i, ok := idx[name]
		if !ok || i >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[i])
	}
	var out []Violation
	bad := 0
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, 0, err
		}
		pub, ok := parseDate(col(rec, "公告日期"))
		if !ok {
			bad++
			continue
		}
		v := Violation{
			Authority:   oneLine(col(rec, "主管機關")),
			Published:   pub,
			DocNo:       oneLine(col(rec, "處分字號")),
			Unit:        CleanUnitName(col(rec, "事業單位名稱或負責人")),
			LawArticles: oneLine(col(rec, "違法法規法條")),
			Content:     pipeline.Truncate(oneLine(col(rec, "違反法規內容")), 300),
			Location:    oneLine(col(rec, "職業災害之發生地點")),
		}
		v.Articles = Articles(col(rec, "違法法規法條"), law)
		if d, ok := parseDate(col(rec, "處分日期")); ok {
			v.Decided = &d
		}
		if fineCol != "" {
			if f, err := pipeline.ParseNumber(col(rec, fineCol)); err == nil {
				v.Fine = f
			}
		}
		if v.Authority == "" {
			bad++
			continue
		}
		out = append(out, v)
	}
	return out, bad, nil
}

type Pipeline struct {
	Sources []Source
}

func (p *Pipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "labor_violation",
		Name:         "違反勞動法令事業單位公布名單",
		SourceAgency: "勞動部",
		SourceURL:    "https://announcement.mol.gov.tw/",
		UpdateFreq:   24 * time.Hour,
		StaleAfter:   14 * 24 * time.Hour,
	}
}

func (p *Pipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	now := env.Now().In(pipeline.Taipei)
	since := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, pipeline.Taipei).AddDate(0, -keepMonths, 0)

	type batch struct {
		law  string
		rows [][]any
	}
	var batches []batch
	var latest time.Time
	for _, s := range p.Sources {
		body, err := env.Fetch.Get(ctx, s.URL, s.URL)
		if err != nil {
			res.Warnf("%s 違法名單下載失敗：%v", s.Law, err)
			continue
		}
		list, bad, err := ParseViolations(body, s.Law)
		if err != nil {
			res.Warnf("%s 違法名單讀取失敗：%v", s.Law, err)
			continue
		}
		if bad > 0 {
			res.Warnf("%s 違法名單有 %d 列日期讀不到", s.Law, bad)
		}
		res.RowsFetched += len(list)
		var rows [][]any
		var lawLatest time.Time
		seen := map[string]bool{}
		for _, v := range list {
			if v.Published.Before(since) || v.Published.After(now) {
				continue
			}
			code, ok := counties.Code(v.Authority)
			if !ok && v.Location != "" {
				code, ok = counties.CodeFromAddress(v.Location)
			}
			var decided *string
			if v.Decided != nil {
				d := v.Decided.Format(time.DateOnly)
				decided = &d
			}
			pub := v.Published.Format(time.DateOnly)
			key := strings.Join([]string{pub, v.DocNo, v.Unit, v.LawArticles, v.Content}, "\x00")
			if seen[key] {
				continue
			}
			seen[key] = true
			var county *string
			if ok {
				county = &code
			}
			rows = append(rows, []any{s.Law, v.Authority, county, pub, decided, v.DocNo,
				pipeline.NullIfEmpty(v.Unit), "{" + pgArray(v.Articles) + "}", v.LawArticles, v.Content, v.Fine})
			if v.Published.After(lawLatest) {
				lawLatest = v.Published
			}
		}
		if len(rows) == 0 {
			res.Warnf("%s 違法名單沒有最近三年的資料", s.Law)
			continue
		}
		if now.Sub(lawLatest) > 60*24*time.Hour {
			res.Warnf("%s 違法名單最新公告是 %s", s.Law, lawLatest.Format(time.DateOnly))
		}
		if lawLatest.After(latest) {
			latest = lawLatest
		}
		batches = append(batches, batch{s.Law, rows})
	}
	if len(batches) == 0 {
		return res, errors.New("違反勞動法令名單全部抓不到")
	}

	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	for _, b := range batches {
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.labor_violation WHERE law = $1`, b.law); err != nil {
			return res, err
		}
		n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.labor_violation
			(law, authority, county_code, published_on, decided_on, doc_no, unit_name, articles, law_articles, content, fine) VALUES`, b.rows, "")
		if err != nil {
			return res, fmt.Errorf("insert %s: %w", b.law, err)
		}
		res.RowsInserted += n
	}
	res.ObserveTime(latest)
	return res, tx.Commit()
}

func pgArray(list []string) string {
	q := make([]string, len(list))
	for i, s := range list {
		q[i] = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
	}
	return strings.Join(q, ",")
}
