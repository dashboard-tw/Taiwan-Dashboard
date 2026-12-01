// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/traditionalchinese"

	"dashboard.tw/backend/internal/pipeline"
)

// ---------- 選舉結果（中選會選舉資料庫） ----------

const DefaultElectionURL = "https://data.cec.gov.tw/%E9%81%B8%E8%88%89%E8%B3%87%E6%96%99%E5%BA%AB/votedata.zip"

type Election struct {
	ID, Kind, Name string
	Year           int
	Dirs           []string // voteData 底下的資料夾
}

var Elections = []Election{
	{"2012-president", "president", "第 13 任總統", 2012, []string{"20120114-總統及立委/總統"}},
	{"2016-president", "president", "第 14 任總統", 2016, []string{"2016總統立委/總統"}},
	{"2020-president", "president", "第 15 任總統", 2020, []string{"2020總統立委/總統"}},
	{"2024-president", "president", "第 16 任總統", 2024, []string{"2024總統立委/總統"}},
	{"2012-party", "party", "2012 立委不分區政黨票", 2012, []string{"20120114-總統及立委/不分區政黨"}},
	{"2016-party", "party", "2016 立委不分區政黨票", 2016, []string{"2016總統立委/不分區政黨"}},
	{"2020-party", "party", "2020 立委不分區政黨票", 2020, []string{"2020總統立委/不分區政黨"}},
	{"2024-party", "party", "2024 立委不分區政黨票", 2024, []string{"2024總統立委/不分區政黨"}},
	{"2014-mayor", "mayor", "2014 直轄市長與縣市長", 2014, []string{"2014-103年地方公職人員選舉/直轄市市長", "2014-103年地方公職人員選舉/縣市市長"}},
	{"2018-mayor", "mayor", "2018 直轄市長與縣市長", 2018, []string{"2018-107年地方公職人員選舉/直轄市市長", "2018-107年地方公職人員選舉/縣市市長"}},
	{"2022-mayor", "mayor", "2022 直轄市長與縣市長", 2022, []string{"2022-111年地方公職人員選舉/C1/city", "2022-111年地方公職人員選舉/C1/prv"}},
}

// 改制前的縣併到現在的直轄市
var oldCountyName = map[string]string{"臺北縣": "新北市", "桃園縣": "桃園市", "臺中縣": "臺中市", "臺南縣": "臺南市", "高雄縣": "高雄市"}

// 投開票所代碼是 0 或空白的是彙總列
func isSummaryBox(s string) bool {
	return strings.Trim(s, "0") == ""
}

type ElectionPipeline struct{ URL string }

func (p *ElectionPipeline) Dataset() pipeline.Dataset {
	// 選舉結果開完票就不變，標成不定期更新
	return pipeline.Dataset{ID: "election", Name: "選舉結果（總統、立委、縣市長、縣市議員）", SourceAgency: "中央選舉委員會",
		SourceURL: "https://data.gov.tw/dataset/13119", StaleAfter: 400 * day}
}

func (p *ElectionPipeline) RunTimeout() time.Duration { return 15 * time.Minute }

type candKey struct {
	area string // 縣市代碼；總統與政黨票是 00000
	no   string
}

type cand struct {
	name, party string
}

// readZipCSV 讀資料夾裡的 elbase.csv 這類檔案，有些年份檔名是 elbase_P1.csv。
func readZipCSV(files map[string]*zip.File, dir, kind string) ([][]string, error) {
	name := path.Join(dir, kind+".csv")
	f, ok := files[name]
	if !ok {
		for k, v := range files {
			if strings.HasPrefix(k, path.Join(dir, kind)+"_") && strings.HasSuffix(k, ".csv") && path.Dir(k) == dir {
				f, ok = v, true
				break
			}
		}
	}
	if !ok {
		return nil, fmt.Errorf("找不到 %s", name)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(io.LimitReader(rc, 200<<20))
	rc.Close()
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(b) { // 舊的檔案是 Big5
		if b, err = traditionalchinese.Big5.NewDecoder().Bytes(b); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	r := csvReader(b)
	r.TrimLeadingSpace = true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	for _, rec := range rows {
		for i := range rec {
			rec[i] = strings.TrimPrefix(strings.TrimSpace(rec[i]), "'") // 2012 年的檔案欄位前有單引號
		}
	}
	return rows, nil
}

func pct(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return math.Round(a/b*10000) / 100
}

// indexZip 以「資料夾/檔名」索引選舉資料庫 zip 裡 voteData 底下的檔案。
func indexZip(body []byte) (map[string]*zip.File, error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, fmt.Errorf("選舉資料庫不是 zip：%w", err)
	}
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		name := f.Name
		if f.NonUTF8 && !utf8.ValidString(name) { // 檔名是 Big5
			if b, err := traditionalchinese.Big5.NewDecoder().String(name); err == nil {
				name = b
			}
		}
		if i := strings.Index(name, "/voteData/"); i >= 0 {
			files[name[i+len("/voteData/"):]] = f
		}
	}
	return files, nil
}

type townKey struct{ county, town, no string }

// ParseElections 從選舉資料庫算出各選舉的全國、各縣市與各鄉鎮市區得票，以及投票率。
func ParseElections(files map[string]*zip.File, list []Election, counties *pipeline.Counties) (meta, results, turnout, towns [][]any, err error) {
	for _, e := range list {
		// 各屆的縣市代碼編法不同，用地名檔的縣市名稱對應
		codes := map[string]string{}
		county := func(prv, city string) string { return codes[prv+","+city] }
		party := map[string]string{}
		cands := map[candKey]cand{}
		votes := map[candKey]float64{}  // 縣市 × 候選人
		prof := map[string][4]float64{} // 縣市：選舉人、投票數、有效票、無效票
		townName := map[string]string{} // 省市,縣市,鄉鎮代碼 → 鄉鎮市區名
		townVotes := map[townKey]float64{}
		for _, dir := range e.Dirs {
			base, err := readZipCSV(files, dir, "elbase")
			if err != nil {
				return nil, nil, nil, nil, fmt.Errorf("%s: %w", e.ID, err)
			}
			for _, r := range base {
				if len(r) >= 6 && r[3] != "000" && r[4] == "0000" {
					townName[r[0]+","+r[1]+","+r[3]] = r[5]
				}
				if len(r) < 6 || r[3] != "000" || r[4] != "0000" {
					continue
				}
				name := r[5]
				if n, ok := oldCountyName[name]; ok {
					name = n
				}
				if c, ok := counties.Code(name); ok {
					codes[r[0]+","+r[1]] = c
				}
			}
			pt, err := readZipCSV(files, dir, "elpaty")
			if err != nil {
				return nil, nil, nil, nil, fmt.Errorf("%s: %w", e.ID, err)
			}
			for _, r := range pt {
				if len(r) >= 2 {
					party[r[0]] = r[1]
				}
			}
			cs, err := readZipCSV(files, dir, "elcand")
			if err != nil {
				return nil, nil, nil, nil, fmt.Errorf("%s: %w", e.ID, err)
			}
			for _, r := range cs {
				if len(r) < 9 {
					continue
				}
				area := "00000"
				if e.Kind == "mayor" {
					area = county(r[0], r[1])
				}
				k := candKey{area, r[5]}
				if len(r) > 15 && r[15] == "Y" { // 副手
					continue
				}
				cands[k] = cand{name: r[6], party: r[7]}
			}
			ts, err := readZipCSV(files, dir, "elctks")
			if err != nil {
				return nil, nil, nil, nil, fmt.Errorf("%s: %w", e.ID, err)
			}
			for _, r := range ts {
				// 只加總投開票所層級，彙總列會重複計算
				if len(r) < 8 || isSummaryBox(r[5]) {
					continue
				}
				c := county(r[0], r[1])
				if c == "" {
					continue
				}
				v := numOr0(r[7])
				votes[candKey{c, r[6]}] += v
				if t := townName[r[0]+","+r[1]+","+r[3]]; t != "" {
					townVotes[townKey{c, t, r[6]}] += v
				}
			}
			ps, err := readZipCSV(files, dir, "elprof")
			if err != nil {
				return nil, nil, nil, nil, fmt.Errorf("%s: %w", e.ID, err)
			}
			for _, r := range ps {
				if len(r) < 10 || isSummaryBox(r[5]) {
					continue
				}
				c := county(r[0], r[1])
				if c == "" {
					continue
				}
				v := prof[c]
				v[0] += numOr0(r[9])
				v[1] += numOr0(r[8])
				v[2] += numOr0(r[6])
				v[3] += numOr0(r[7])
				prof[c] = v
			}
		}
		if len(votes) == 0 {
			return nil, nil, nil, nil, fmt.Errorf("%s 沒有得票資料", e.ID)
		}
		meta = append(meta, []any{e.ID, e.Year, e.Kind, e.Name})
		// 各縣市
		valid := map[string]float64{}
		for k, v := range votes {
			valid[k.area] += v
		}
		// 當選：總統看全國最高票，縣市長看各縣市最高票；政黨票不標
		national := map[string]float64{}
		for k, v := range votes {
			national[k.no] += v
		}
		top := map[string]string{}
		best := map[string]float64{}
		for k, v := range votes {
			if v > best[k.area] {
				best[k.area], top[k.area] = v, k.no
			}
		}
		natTop, natBest := "", 0.0
		for no, v := range national {
			if v > natBest {
				natTop, natBest = no, v
			}
		}
		for k, v := range votes {
			ck := candKey{"00000", k.no}
			if e.Kind == "mayor" {
				ck = candKey{k.area, k.no}
			}
			c, ok := cands[ck]
			if !ok {
				continue
			}
			elected := (e.Kind == "mayor" && top[k.area] == k.no) || (e.Kind == "president" && natTop == k.no)
			results = append(results, []any{e.ID, k.area, k.no, c.name, party[c.party], v, pct(v, valid[k.area]), elected})
		}
		if e.Kind != "mayor" {
			var total float64
			for _, v := range national {
				total += v
			}
			for no, v := range national {
				c := cands[candKey{"00000", no}]
				results = append(results, []any{e.ID, "TW", no, c.name, party[c.party], v, pct(v, total), e.Kind == "president" && natTop == no})
			}
		}
		var tw [4]float64
		for c, v := range prof {
			turnout = append(turnout, []any{e.ID, c, v[0], v[1], v[2], pct(v[1], v[0])})
			for i := range tw {
				tw[i] += v[i]
			}
		}
		turnout = append(turnout, []any{e.ID, "TW", tw[0], tw[1], tw[2], pct(tw[1], tw[0])})
		townTotal := map[[2]string]float64{}
		for k, v := range townVotes {
			townTotal[[2]string{k.county, k.town}] += v
		}
		for k, v := range townVotes {
			towns = append(towns, []any{e.ID, k.county, k.town, k.no, v, pct(v, townTotal[[2]string{k.county, k.town}])})
		}
	}
	return meta, results, turnout, towns, nil
}

// ---------- 分選區的選舉：區域立委、縣市議員 ----------

type SeatDir struct {
	Dir   string
	Label string // 選區名稱前綴，例如「平地原住民」；區域選舉留空
}

type SeatElection struct {
	ID, Kind, Name string
	Year           int
	Dirs           []SeatDir
}

func legislatorDirs(base string) []SeatDir {
	return []SeatDir{{base + "/區域立委", ""}, {base + "/平地立委", "平地原住民"}, {base + "/山地立委", "山地原住民"}}
}

func councilDirs(base string) []SeatDir {
	return []SeatDir{
		{base + "/直轄市區域議員", ""}, {base + "/直轄市平原議員", "平地原住民"}, {base + "/直轄市山原議員", "山地原住民"},
		{base + "/縣市區域議員", ""}, {base + "/縣市平原議員", "平地原住民"}, {base + "/縣市山原議員", "山地原住民"},
	}
}

var SeatElections = []SeatElection{
	{"2012-legislator", "legislator", "第 8 屆立法委員", 2012, legislatorDirs("20120114-總統及立委")},
	{"2016-legislator", "legislator", "第 9 屆立法委員", 2016, legislatorDirs("2016總統立委")},
	{"2020-legislator", "legislator", "第 10 屆立法委員", 2020, legislatorDirs("2020總統立委")},
	{"2024-legislator", "legislator", "第 11 屆立法委員", 2024, legislatorDirs("2024總統立委")},
	{"2014-council", "council", "2014 直轄市議員與縣市議員", 2014, councilDirs("2014-103年地方公職人員選舉")},
	{"2018-council", "council", "2018 直轄市議員與縣市議員", 2018, councilDirs("2018-107年地方公職人員選舉")},
	{"2022-council", "council", "2022 直轄市議員與縣市議員", 2022, []SeatDir{
		{"2022-111年地方公職人員選舉/T1/city", ""}, {"2022-111年地方公職人員選舉/T1/prv", ""},
		{"2022-111年地方公職人員選舉/T2/city", "平地原住民"}, {"2022-111年地方公職人員選舉/T2/prv", "平地原住民"},
		{"2022-111年地方公職人員選舉/T3/city", "山地原住民"}, {"2022-111年地方公職人員選舉/T3/prv", "山地原住民"},
	}},
}

// districtName 把選區代碼轉成「第 3 選區」「平地原住民」這類名稱。
func districtName(label, code string) string {
	n := strings.TrimLeft(code, "0")
	switch {
	case n == "" && label == "":
		return "全縣市"
	case n == "":
		return label
	default:
		return label + "第" + n + "選區"
	}
}

// ParseSeats 從選舉資料庫算出分選區選舉各候選人的得票與當選情形。
func ParseSeats(files map[string]*zip.File, list []SeatElection, counties *pipeline.Counties) (meta, seats [][]any, err error) {
	type seatKey struct{ prv, city, area, no string }
	for _, e := range list {
		n := 0
		for _, d := range e.Dirs {
			codes := map[string]string{}
			base, err := readZipCSV(files, d.Dir, "elbase")
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", e.ID, err)
			}
			for _, r := range base {
				if len(r) < 6 || r[3] != "000" || r[4] != "0000" {
					continue
				}
				name := r[5]
				if v, ok := oldCountyName[name]; ok {
					name = v
				}
				if c, ok := counties.Code(name); ok {
					codes[r[0]+","+r[1]] = c
				}
			}
			party := map[string]string{}
			pt, err := readZipCSV(files, d.Dir, "elpaty")
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", e.ID, err)
			}
			for _, r := range pt {
				if len(r) >= 2 {
					party[r[0]] = r[1]
				}
			}
			cs, err := readZipCSV(files, d.Dir, "elcand")
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", e.ID, err)
			}
			type candInfo struct {
				name, party string
				elected     bool
			}
			cands := map[seatKey]candInfo{}
			for _, r := range cs {
				if len(r) < 15 {
					continue
				}
				cands[seatKey{r[0], r[1], r[2], r[5]}] = candInfo{r[6], party[r[7]], r[14] == "*" || r[14] == "!" || r[14] == "Y"} // ! 是婦女保障名額當選
			}
			ts, err := readZipCSV(files, d.Dir, "elctks")
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", e.ID, err)
			}
			votes := map[seatKey]float64{}
			for _, r := range ts {
				if len(r) < 8 || isSummaryBox(r[5]) {
					continue
				}
				votes[seatKey{r[0], r[1], r[2], r[6]}] += numOr0(r[7])
			}
			total := map[[3]string]float64{}
			for k, v := range votes {
				total[[3]string{k.prv, k.city, k.area}] += v
			}
			for k, c := range cands {
				county := codes[k.prv+","+k.city]
				if county == "" {
					county = "TW" // 原住民立委不分縣市
				}
				v := votes[k]
				seats = append(seats, []any{e.ID, county, districtName(d.Label, k.area), k.no, c.name, c.party, v,
					pct(v, total[[3]string{k.prv, k.city, k.area}]), c.elected})
				n++
			}
		}
		if n == 0 {
			return nil, nil, fmt.Errorf("%s 沒有候選人資料", e.ID)
		}
		meta = append(meta, []any{e.ID, e.Year, e.Kind, e.Name})
	}
	return meta, seats, nil
}

func (p *ElectionPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	// 選舉資料庫約 110 MB，超過共用下載上限
	f := *env.Fetch
	f.MaxBytes = 300 << 20
	body, err := f.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	files, err := indexZip(body)
	if err != nil {
		return res, err
	}
	meta, results, turnout, towns, err := ParseElections(files, Elections, counties)
	if err != nil {
		return res, err
	}
	seatMeta, seats, err := ParseSeats(files, SeatElections, counties)
	if err != nil {
		return res, err
	}
	meta = append(meta, seatMeta...)
	res.RowsFetched = len(results)
	if len(results) < 500 {
		return res, errors.New("選舉結果太少")
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	// 只換掉選舉資料庫有的屆次，選舉專區歸檔的新屆次在中選會補上前保留
	ids := make([]string, 0, len(meta))
	for _, m := range meta {
		ids = append(ids, m[0].(string))
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.election WHERE election_id = ANY($1)`, ids); err != nil {
		return res, err
	}
	n := 0
	for _, q := range []struct {
		head string
		rows [][]any
	}{
		{`INSERT INTO data.election (election_id, year, kind, name) VALUES`, meta},
		{`INSERT INTO data.election_result (election_id, area, cand_no, name, party, votes, pct, elected) VALUES`, results},
		{`INSERT INTO data.election_turnout (election_id, area, electorate, total_votes, valid_votes, turnout_pct) VALUES`, turnout},
		{`INSERT INTO data.election_town (election_id, county_code, town, cand_no, votes, pct) VALUES`, towns},
		{`INSERT INTO data.election_seat (election_id, county_code, district, cand_no, name, party, votes, pct, elected) VALUES`, seats},
	} {
		m, err := pipeline.InsertRows(ctx, tx, q.head, q.rows, "")
		if err != nil {
			return res, err
		}
		n += m
	}
	res.RowsInserted = n
	res.ObserveTime(env.Now()) // 選舉結果不會再變，用抓取時間避免被標成過期
	return res, tx.Commit()
}
