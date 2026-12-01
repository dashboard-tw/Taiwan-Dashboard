// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"

	"golang.org/x/text/encoding/traditionalchinese"

	"dashboard.tw/backend/internal/pipeline"
)

// ---------- 死因統計（衛福部，138 分類，按縣市） ----------

const DefaultDeathURL = "https://www.mohw.gov.tw/dl-83420-8ac74f07-080f-4b94-8453-ce2a8ee99f8b.html"

// 死因檔的縣市代碼（現行縣市）
var deathCounty = map[string]string{
	"01": "臺北市", "03": "臺中市", "05": "臺南市", "07": "高雄市", "11": "基隆市", "12": "新竹市", "22": "嘉義市",
	"31": "新北市", "32": "桃園市", "33": "新竹縣", "34": "宜蘭縣", "35": "苗栗縣", "37": "彰化縣", "38": "南投縣",
	"39": "雲林縣", "40": "嘉義縣", "43": "屏東縣", "44": "澎湖縣", "45": "花蓮縣", "46": "臺東縣", "90": "金門縣", "91": "連江縣",
}

type DeathPipeline struct{ URL string }

func (p *DeathPipeline) Dataset() pipeline.Dataset {
	return ds("death_cause", "死因統計（按縣市、138 分類）", "衛生福利部統計處", "https://data.gov.tw/dataset/46077", 30*day, 523*day)
}

var deathFileRe = regexp.MustCompile(`^opendata(\d+)\.csv$`)

// ParseDeath 加總最近 years 個年度各縣市各死因的死亡數。
func ParseDeath(body []byte, c *pipeline.Counties, years int) ([][]any, error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, fmt.Errorf("死因統計不是 zip：%w", err)
	}
	type file struct {
		year int
		f    *zip.File
	}
	var files []file
	for _, f := range zr.File {
		if m := deathFileRe.FindStringSubmatch(f.Name); m != nil {
			y, _ := strconv.Atoi(m[1])
			files = append(files, file{y, f})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].year > files[j].year })
	if len(files) > years {
		files = files[:years]
	}
	codes := map[string]string{}
	for k, name := range deathCounty {
		if code, ok := c.Code(name); ok {
			codes[k] = code
		}
	}
	var out [][]any
	for _, fl := range files {
		rc, err := fl.f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(rc, 50<<20))
		rc.Close()
		if err != nil {
			return nil, err
		}
		hdr, rows, err := ReadCSV(b)
		if err != nil {
			return nil, err
		}
		sum := map[[2]string]float64{}
		for _, rec := range rows {
			county, ok := codes[col(rec, hdr, "county")]
			if !ok {
				continue
			}
			cause, err := strconv.Atoi(col(rec, hdr, "cause"))
			if err != nil || causeNames[cause] == "" {
				continue
			}
			sum[[2]string{county, causeNames[cause]}] += numOr0(col(rec, hdr, "N"))
		}
		for k, v := range sum {
			out = append(out, []any{fl.year + 1911, k[0], k[1], v})
		}
	}
	return out, nil
}

func (p *DeathPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	c, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	data, err := ParseDeath(b, c, 5)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 1000 {
		return res, fmt.Errorf("死因統計只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.death_cause", `INSERT INTO data.death_cause (year, county_code, cause, deaths) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}

// ---------- 癌症發生（國健署，縣市、性別、癌別） ----------

const DefaultCancerURL = "https://www.hpa.gov.tw/Pages/ashx/GetFile.ashx?lang=c&type=1&sid=9e08758933474930a69e2946e17d63ea"

type CancerPipeline struct{ URL string }

func (p *CancerPipeline) Dataset() pipeline.Dataset {
	return ds("cancer_incidence", "癌症發生統計（縣市、性別、癌別）", "衛生福利部國民健康署", "https://data.gov.tw/dataset/6399", 30*day, 823*day)
}

// ParseCancer 讀 Big5 的癌症發生檔，只留最近 years 個年度。
func ParseCancer(body []byte, c *pipeline.Counties, years int) ([][]any, error) {
	b, err := traditionalchinese.Big5.NewDecoder().Bytes(body)
	if err != nil {
		return nil, fmt.Errorf("decode big5: %w", err)
	}
	_, rows, err := ReadCSV(b)
	if err != nil {
		return nil, err
	}
	latest := 0
	for _, rec := range rows {
		if y, err := strconv.Atoi(rec[0]); err == nil && y > latest {
			latest = y
		}
	}
	var out [][]any
	seen := map[[4]string]bool{}
	for _, rec := range rows {
		if len(rec) < 6 {
			continue
		}
		y, err := strconv.Atoi(rec[0])
		if err != nil || y <= latest-years {
			continue
		}
		area := ""
		if rec[2] == "全國" {
			area = "TW"
		} else if code, ok := c.Code(rec[2]); ok {
			area = code
		}
		k := [4]string{rec[0], area, rec[1], rec[3]}
		if area == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, []any{y, area, rec[1], rec[3], num(rec[4]), numOr0(rec[5])})
	}
	return out, nil
}

func (p *CancerPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	c, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	b, err := get(ctx, env, p.URL)
	if err != nil {
		return res, err
	}
	data, err := ParseCancer(b, c, 10)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(data)
	if len(data) < 1000 {
		return res, fmt.Errorf("癌症發生只有 %d 筆", len(data))
	}
	res.RowsInserted, err = replaceAll(ctx, env, "data.cancer_incidence",
		`INSERT INTO data.cancer_incidence (year, area, sex, cancer, asr, cases) VALUES`, data)
	res.ObserveTime(env.Now())
	return res, err
}
