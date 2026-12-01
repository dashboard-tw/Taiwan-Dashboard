// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// ---------- 全國性公民投票（中選會開放資料） ----------

const DefaultReferendumURL = "https://data.cec.gov.tw/%E5%85%A8%E5%9C%8B%E6%80%A7%E5%85%AC%E6%B0%91%E6%8A%95%E7%A5%A8%E8%A8%88%E7%A5%A8%E7%B5%90%E6%9E%9C/"

// 開放資料沒有案由，用中性的簡短說明；沒列到的案子顯示「第 N 案」
var referendumCases = map[int]struct {
	year  int
	title string
}{
	7:  {2018, "逐年降低火力發電廠發電量"},
	8:  {2018, "停止新建、擴建燃煤發電廠"},
	9:  {2018, "維持禁止日本福島周邊地區食品進口"},
	10: {2018, "民法婚姻限定一男一女"},
	11: {2018, "國中小不實施同志教育"},
	12: {2018, "以民法以外形式保障同性共同生活"},
	13: {2018, "以「台灣」名義參加國際運動賽事"},
	14: {2018, "以民法婚姻章保障同性婚姻"},
	15: {2018, "國民教育實施性別平等教育"},
	16: {2018, "廢除非核家園期限條文"},
	17: {2021, "重啟核四"},
	18: {2021, "禁止含萊克多巴胺豬肉進口"},
	19: {2021, "公投與大選同日舉行"},
	20: {2021, "三接遷離大潭藻礁海岸"},
	21: {2025, "核三廠延役"},
}

type ReferendumPipeline struct{ URL string }

func (p *ReferendumPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "referendum", Name: "全國性公民投票結果", SourceAgency: "中央選舉委員會",
		SourceURL: "https://data.gov.tw/dataset/95883", StaleAfter: 400 * day}
}

var (
	caseFileRe = regexp.MustCompile(`Case_(\d+)_result\.csv`)
	caseNoRe   = regexp.MustCompile(`(\d+)`)
)

// referendumCaseNo 把「公投第７案」轉成 7。
func referendumCaseNo(s string) int {
	s = strings.Map(func(r rune) rune {
		if r >= '０' && r <= '９' {
			return r - '０' + '0'
		}
		return r
	}, s)
	m := caseNoRe.FindString(s)
	n, _ := strconv.Atoi(m)
	return n
}

func caseInfo(no, fallbackYear int) (int, string) {
	if c, ok := referendumCases[no]; ok {
		return c.year, c.title
	}
	return fallbackYear, fmt.Sprintf("第 %d 案", no)
}

// ParseReferendum 讀全國計票結果 referendum_result.csv。
func ParseReferendum(b []byte, fallbackYear int) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	var out [][]any
	for _, r := range rows {
		no := referendumCaseNo(col(r, hdr, "公投案編號"))
		if no == 0 {
			continue
		}
		year, title := caseInfo(no, fallbackYear)
		agree, valid := numOr0(col(r, hdr, "同意票")), numOr0(col(r, hdr, "有效票數"))
		out = append(out, []any{no, year, title, numOr0(col(r, hdr, "投票權人數")), agree, numOr0(col(r, hdr, "不同意票")),
			valid, numOr0(col(r, hdr, "投票人數")), numOr0(col(r, hdr, "投票率%")), pct(agree, valid), col(r, hdr, "投票結果") == "通過"})
	}
	if len(out) == 0 {
		return nil, errors.New("沒有公投結果")
	}
	return out, nil
}

// ParseReferendumCounty 讀各案的 Case_N_result.csv，只取縣市彙總列（行政區空白）。
func ParseReferendumCounty(b []byte, counties *pipeline.Counties) ([][]any, error) {
	hdr, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	var out [][]any
	for _, r := range rows {
		if col(r, hdr, "行政區") != "" || col(r, hdr, "村里") != "" || col(r, hdr, "投開票所") != "" {
			continue
		}
		c, ok := counties.Code(col(r, hdr, "縣市"))
		if !ok {
			continue
		}
		no := referendumCaseNo(col(r, hdr, "公投案編號"))
		elec, agree := numOr0(col(r, hdr, "投票權人數")), numOr0(col(r, hdr, "同意票數"))
		valid, total := numOr0(col(r, hdr, "有效票數")), numOr0(col(r, hdr, "投票人數"))
		out = append(out, []any{no, c, elec, agree, numOr0(col(r, hdr, "不同意票數")), valid, total, pct(total, elec), pct(agree, valid)})
	}
	return out, nil
}

func (p *ReferendumPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	nat, err := get(ctx, env, p.URL+"referendum_result.csv")
	if err != nil {
		return res, err
	}
	cases, err := ParseReferendum(nat, env.Now().Year())
	if err != nil {
		return res, err
	}
	// 各案縣市結果的檔名從目錄頁找，之後新增的案子會自動抓到
	dir, err := get(ctx, env, "https://data.cec.gov.tw/?dir="+url.QueryEscape("全國性公民投票計票結果"))
	if err != nil {
		return res, err
	}
	known := map[int]bool{}
	for _, c := range cases {
		known[c[0].(int)] = true
	}
	var nos []int
	seen := map[int]bool{}
	for _, m := range caseFileRe.FindAllStringSubmatch(string(dir), -1) {
		n, _ := strconv.Atoi(m[1])
		if known[n] && !seen[n] {
			seen[n] = true
			nos = append(nos, n)
		}
	}
	sort.Ints(nos)
	var county [][]any
	var done []int
	for _, n := range nos {
		// 中選會的 CDN 偶爾對沒快取的檔案回重新導向迴圈，隔幾秒再試通常就好
		var b []byte
		for try := 0; try < 3; try++ {
			if try > 0 {
				select {
				case <-ctx.Done():
					return res, ctx.Err()
				case <-time.After(3 * time.Second):
				}
			}
			if b, err = get(ctx, env, fmt.Sprintf("%sCase_%d_result.csv", p.URL, n)); err == nil {
				break
			}
		}
		if err != nil {
			res.Warnf("第 %d 案縣市結果：%v", n, err)
			continue
		}
		rows, err := ParseReferendumCounty(b, counties)
		if err != nil {
			res.Warnf("第 %d 案縣市結果：%v", n, err)
			continue
		}
		county = append(county, rows...)
		done = append(done, n)
	}
	res.RowsFetched = len(cases) + len(county)
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	// 抓不到的案子保留上次的縣市結果
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.referendum (case_no, year, title, electorate, agree, disagree,
		valid_votes, total_votes, turnout_pct, agree_pct, passed) VALUES`, cases, `ON CONFLICT (case_no) DO UPDATE SET
		year = EXCLUDED.year, title = EXCLUDED.title, electorate = EXCLUDED.electorate, agree = EXCLUDED.agree,
		disagree = EXCLUDED.disagree, valid_votes = EXCLUDED.valid_votes, total_votes = EXCLUDED.total_votes,
		turnout_pct = EXCLUDED.turnout_pct, agree_pct = EXCLUDED.agree_pct, passed = EXCLUDED.passed`)
	if err != nil {
		return res, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.referendum_county WHERE case_no = ANY($1)`, done); err != nil {
		return res, err
	}
	m, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.referendum_county (case_no, county_code, electorate, agree,
		disagree, valid_votes, total_votes, turnout_pct, agree_pct) VALUES`, county, "")
	if err != nil {
		return res, err
	}
	res.RowsInserted = n + m
	res.ObserveTime(env.Now())
	return res, tx.Commit()
}
