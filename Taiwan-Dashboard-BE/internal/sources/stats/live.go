// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"image"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/image/draw"

	"dashboard.tw/backend/internal/pipeline"
)

// ---------- 選舉日即時開票（中選會），只在投票日起三天內抓 ----------

const (
	DefaultLiveCandURL  = "https://info.cec.gov.tw/vote2026/static/json/cand/C1/"
	DefaultLivePhotoURL = "https://info.cec.gov.tw/vote2026/static"
	DefaultLiveDay      = "2026-11-28"
)

// 開票網站要到投票當天才公布，依序試這些位置
var DefaultLiveCountURLs = []string{
	"https://vote.cec.gov.tw/2026-local/zh-TW/", // 2026 起的計票網站，候選人得票數在 TC/ 底下，開票後才產生
	"https://vote2026.cec.gov.tw/zh-TW/",
	"https://info.cec.gov.tw/vote2026/zh-TW/",
}

type ElectionLivePipeline struct {
	EventID, Name     string // 2026-local、2026 地方公職人員選舉
	CandURL, PhotoURL string
	CountURLs         []string
	Day               string // 投票日 YYYY-MM-DD
	ShowUntil         string // 選舉專區顯示到哪一天 YYYY-MM-DD，空白就是投票日隔天
	Dir               string // 候選人照片存放目錄（IMAGE_DIR）
}

func (p *ElectionLivePipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{ID: "election_live", Name: "選舉日即時開票（縣市長）", SourceAgency: "中央選舉委員會",
		SourceURL: "https://vote.cec.gov.tw/2026-local/zh-TW/indexP.html", UpdateFreq: time.Minute, StaleAfter: 400 * day}
}

type liveCand struct {
	No     int    `json:"candNo"`
	Name   string `json:"name"`
	Party  string `json:"party"`
	Img    string `json:"img"`
	Victor bool   `json:"victor"`
}

// ParseLiveCands 讀中選會候選人 JSON（{"C1":[...]}）。
func ParseLiveCands(b []byte) ([]liveCand, error) {
	var doc map[string][]liveCand
	if err := json.Unmarshal(pipeline.StripBOM(b), &doc); err != nil {
		return nil, fmt.Errorf("decode candidates: %w", err)
	}
	var out []liveCand
	for _, list := range doc {
		out = append(out, list...)
	}
	return out, nil
}

type LiveCount struct {
	No      int
	Votes   float64
	Pct     float64
	Elected bool
}

var (
	trRe  = regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`)
	tdRe  = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	thRe  = regexp.MustCompile(`(?s)<th[^>]*>(.*?)</th>`)
	tagRe = regexp.MustCompile(`<[^>]+>`)
	// 2022 年是「已送/應送: 711/711」，2026 年是「已送投票所數/總投票所數: 0/1790」
	progressRe = regexp.MustCompile(`已送[^:：/]*/[^:：]*?[:：]\s*([\d,]+)\s*/\s*([\d,]+)`)
)

func cellText(s string) string {
	return strings.TrimSpace(html.UnescapeString(tagRe.ReplaceAllString(s, "")))
}

// ParseLiveCount 讀中選會開票網頁的候選人得票表。欄位依表頭名稱找：號次、得票數、得票率，
// 有「註記」欄時 ◎ 表示當選（2026 年的網頁沒有這欄，當選改看候選人 JSON 的 victor）。
func ParseLiveCount(b []byte) (counts []LiveCount, sent, total int, err error) {
	s := string(b)
	if m := progressRe.FindStringSubmatch(s); m != nil {
		sent, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
		total, _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
	}
	col := map[string]int{"註記": -1, "號次": -1, "得票數": -1, "得票率": -1}
	for i, th := range thRe.FindAllStringSubmatch(s, -1) {
		h := cellText(th[1])
		for k := range col {
			if strings.HasPrefix(h, k) && col[k] < 0 {
				col[k] = i
			}
		}
	}
	if col["號次"] < 0 || col["得票數"] < 0 { // 沒有表頭時用 2022 年的欄位順序
		col = map[string]int{"註記": 0, "號次": 1, "得票數": 4, "得票率": 5}
	}
	for _, tr := range trRe.FindAllStringSubmatch(s, -1) {
		var raw, cells []string
		for _, td := range tdRe.FindAllStringSubmatch(tr[1], -1) {
			raw = append(raw, td[1])
			cells = append(cells, cellText(td[1]))
		}
		at := func(k string) string {
			if i := col[k]; i >= 0 && i < len(cells) {
				return cells[i]
			}
			return ""
		}
		no, err1 := strconv.Atoi(at("號次"))
		votes := num(at("得票數"))
		if err1 != nil || votes == nil {
			continue
		}
		c := LiveCount{No: no, Votes: *votes}
		if i := col["註記"]; i >= 0 && i < len(raw) {
			c.Elected = strings.Contains(raw[i], "◎") || strings.Contains(raw[i], "當選")
		}
		if pct := num(strings.TrimSuffix(at("得票率"), "%")); pct != nil {
			c.Pct = *pct
		}
		counts = append(counts, c)
	}
	if len(counts) == 0 {
		return nil, 0, 0, fmt.Errorf("開票網頁沒有候選人得票表")
	}
	return counts, sent, total, nil
}

// shrinkJPEG 把照片等比例縮到寬度 w，原圖約 400 KB，頭像只需要小圖。
func shrinkJPEG(b []byte, w int) ([]byte, error) {
	if err := pipeline.CheckImageSize(b, pipeline.MaxImagePixels); err != nil {
		return nil, err
	}
	src, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	sb := src.Bounds()
	if sb.Dx() <= w {
		return b, nil
	}
	h := sb.Dy() * w / sb.Dx()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, sb, draw.Over, nil)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

var photoNameRe = regexp.MustCompile(`^/json/portrait/cand/[A-Z0-9]+/\d{5}/\d+\.jpg$`)

func (p *ElectionLivePipeline) photo(ctx context.Context, env pipeline.Env, county string, c liveCand) string {
	if p.Dir == "" || !photoNameRe.MatchString(c.Img) {
		return ""
	}
	name := fmt.Sprintf("%s-%d.jpg", county, c.No)
	path := filepath.Join(p.Dir, "candidate", name)
	if _, err := os.Stat(path); err != nil {
		b, err := get(ctx, env, p.PhotoURL+c.Img)
		if err != nil || len(b) < 500 {
			return ""
		}
		if b, err = shrinkJPEG(b, 160); err != nil {
			return ""
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return ""
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			return ""
		}
	}
	return "/api/v1/images/candidate/" + name
}

func (p *ElectionLivePipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	day, err := time.ParseInLocation(time.DateOnly, p.Day, pipeline.Taipei)
	if err != nil {
		return res, err
	}
	now := env.Now()
	// 專區從投票日 0 時顯示到隔天結束
	if _, err := env.DB.ExecContext(ctx, `INSERT INTO data.election_event (event_id, name, vote_date, starts_at, ends_at)
		VALUES ($1, $2, $3, $4, $5) ON CONFLICT (event_id) DO UPDATE SET name = EXCLUDED.name, vote_date = EXCLUDED.vote_date,
		starts_at = EXCLUDED.starts_at, ends_at = EXCLUDED.ends_at`,
		p.EventID, p.Name, p.Day, day, p.endsAt(day)); err != nil {
		return res, err
	}
	if now.Before(day) || now.After(day.AddDate(0, 0, 3)) {
		res.ObserveTime(now)
		return res, nil // 不在選舉期間，不打中選會
	}
	rows, err := env.DB.QueryContext(ctx, `SELECT code FROM ref.county ORDER BY code`)
	if err != nil {
		return res, err
	}
	var codes []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			rows.Close()
			return res, err
		}
		codes = append(codes, c)
	}
	rows.Close()
	counted := !now.Before(day.Add(16 * time.Hour)) // 16:00 投票截止才開票
	base := ""
	var cands, progress [][]any
	for _, code := range codes {
		b, err := get(ctx, env, p.CandURL+code+".json")
		if err != nil {
			res.Warnf("%s 候選人：%v", code, err)
			continue
		}
		list, err := ParseLiveCands(b)
		if err != nil {
			return res, err
		}
		counts := map[int]LiveCount{}
		if counted {
			try := p.CountURLs
			if base != "" {
				try = []string{base}
			}
			for _, u := range try {
				page, err := get(ctx, env, u+"TC/"+code+"000000000000.html")
				if err != nil {
					continue
				}
				cs, sent, total, err := ParseLiveCount(page)
				if err != nil {
					res.Warnf("%s 開票：%v", code, err)
					continue
				}
				base = u
				for _, c := range cs {
					counts[c.No] = c
				}
				progress = append(progress, []any{code, sent, total})
				break
			}
		}
		for _, c := range list {
			var votes, pct any
			elected := c.Victor
			if k, ok := counts[c.No]; ok {
				votes, pct, elected = k.Votes, k.Pct, k.Elected || c.Victor
			}
			party := c.Party
			if party == "無" || party == "無黨籍" || party == "" {
				party = "無黨籍及未經政黨推薦" // 跟計票網頁與歷屆選舉資料庫同一種寫法
			}
			cands = append(cands, []any{code, c.No, c.Name, party, p.photo(ctx, env, code, c), votes, pct, elected})
		}
	}
	res.RowsFetched = len(cands)
	if len(cands) == 0 {
		return res, fmt.Errorf("拿不到候選人名單")
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.election_live`); err != nil {
		return res, err
	}
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.election_live (county_code, cand_no, name, party, photo, votes, pct, elected) VALUES`, cands, "")
	if err != nil {
		return res, err
	}
	if len(progress) > 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM data.election_live_progress`); err != nil {
			return res, err
		}
		m, err := pipeline.InsertRows(ctx, tx, `INSERT INTO data.election_live_progress (county_code, sent, total) VALUES`, progress, "")
		if err != nil {
			return res, err
		}
		n += m
	}
	// 開完票（各縣市都已送完，或已過投票日隔天）就併入歷屆選舉結果
	done := len(progress) > 0 && now.After(day.Add(16*time.Hour))
	for _, pr := range progress {
		if pr[1].(int) < pr[2].(int) {
			done = false
		}
	}
	if done || now.After(day.AddDate(0, 0, 1)) && len(progress) > 0 {
		m, err := p.archive(ctx, tx, day)
		if err != nil {
			return res, fmt.Errorf("archive: %w", err)
		}
		n += m
	}
	res.RowsInserted = n
	res.ObserveTime(now)
	return res, tx.Commit()
}

// archive 把即時開票結果寫進歷屆選舉（election、election_result），之後中選會選舉資料庫補上同屆時會覆蓋。
func (p *ElectionLivePipeline) archive(ctx context.Context, tx *sql.Tx, day time.Time) (int, error) {
	id := fmt.Sprintf("%d-mayor", day.Year())
	if _, err := tx.ExecContext(ctx, `INSERT INTO data.election (election_id, year, kind, name) VALUES ($1, $2, 'mayor', $3)
		ON CONFLICT (election_id) DO NOTHING`, id, day.Year(), fmt.Sprintf("%d 直轄市長與縣市長", day.Year())); err != nil {
		return 0, err
	}
	r, err := tx.ExecContext(ctx, `INSERT INTO data.election_result (election_id, area, cand_no, name, party, votes, pct, elected)
		SELECT $1, county_code, cand_no::text, name, party, votes, pct, elected FROM data.election_live WHERE votes IS NOT NULL
		ON CONFLICT (election_id, area, cand_no) DO UPDATE SET votes = EXCLUDED.votes, pct = EXCLUDED.pct, elected = EXCLUDED.elected`, id)
	if err != nil {
		return 0, err
	}
	n, _ := r.RowsAffected()
	return int(n), nil
}

// endsAt 是選舉專區從側邊欄消失的時間：ShowUntil 那天結束，沒有設定就是投票日隔天結束。
func (p *ElectionLivePipeline) endsAt(day time.Time) time.Time {
	if t, err := time.ParseInLocation(time.DateOnly, p.ShowUntil, pipeline.Taipei); err == nil && !t.Before(day) {
		return t.AddDate(0, 0, 1)
	}
	return day.AddDate(0, 0, 2)
}
