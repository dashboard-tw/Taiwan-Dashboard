// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package animal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultPopulationURL = "https://data.moa.gov.tw/Service/OpenData/TransService.aspx?UnitId=ccezNvv4oYbO&IsTransData=1"

const populationMinYear = 2013

type PetPopulation struct {
	Year                                    int
	County                                  string
	HouseholdDogs, HouseholdCats, StrayDogs *int64
}

func ParsePopulation(body []byte) ([]PetPopulation, error) {
	var rows []struct {
		Year   json.Number `json:"rpt_year"`
		County string      `json:"rpt_county"`
		Dogs   json.Number `json:"calcu_dog_count"`
		Cats   json.Number `json:"calcu_cat_count"`
		Stray  json.Number `json:"stray_dog_count"`
	}
	if err := json.Unmarshal(pipeline.StripBOM(body), &rows); err != nil {
		return nil, fmt.Errorf("decode pet population: %w", err)
	}
	count := func(n json.Number) *int64 {
		v, err := pipeline.ParseNumber(string(n))
		if err != nil || v == nil || *v <= 0 {
			return nil
		}
		i := int64(*v)
		return &i
	}
	var out []PetPopulation
	for _, r := range rows {
		y, err := pipeline.ParseNumber(string(r.Year))
		if err != nil || y == nil || *y < 1 {
			continue
		}
		p := PetPopulation{Year: int(*y) + 1911, County: strings.TrimSpace(r.County),
			HouseholdDogs: count(r.Dogs), HouseholdCats: count(r.Cats), StrayDogs: count(r.Stray)}
		if p.County == "桃園縣" {
			p.County = "桃園市"
		}
		if p.Year < populationMinYear || p.County == "" ||
			(p.HouseholdDogs == nil && p.HouseholdCats == nil && p.StrayDogs == nil) {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

type PopulationPipeline struct {
	URL string
}

func (p *PopulationPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "pet_population",
		Name:         "年度犬貓統計表",
		SourceAgency: "農業部",
		SourceURL:    "https://data.gov.tw/dataset/41771",
		UpdateFreq:   2 * 365 * 24 * time.Hour,
		StaleAfter:   3 * 365 * 24 * time.Hour,
	}
}

func (p *PopulationPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	list, err := ParsePopulation(body)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	if len(list) == 0 {
		return res, errors.New("犬貓估計數是空的")
	}
	counties, err := pipeline.LoadCounties(ctx, env.DB)
	if err != nil {
		return res, err
	}
	type key struct {
		year   int
		county string
	}
	seen := map[key]bool{}
	var rows [][]any
	latest := 0
	unknown := 0
	for _, r := range list {
		code, ok := counties.Code(r.County)
		if !ok {
			unknown++
			continue
		}
		k := key{r.Year, code}
		if seen[k] {
			continue
		}
		seen[k] = true
		if r.Year > latest {
			latest = r.Year
		}
		rows = append(rows, []any{r.Year, code, r.HouseholdDogs, r.HouseholdCats, r.StrayDogs})
	}
	if unknown > 0 {
		res.Warnf("%d 列對不到縣市", unknown)
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM data.pet_population`); err != nil {
		return res, err
	}
	if res.RowsInserted, err = pipeline.InsertRows(ctx, tx, `INSERT INTO data.pet_population (year, county_code,
		household_dogs, household_cats, stray_dogs) VALUES`, rows, ""); err != nil {
		return res, fmt.Errorf("insert pet population: %w", err)
	}
	if latest > 0 {
		res.ObserveTime(time.Date(latest, 12, 31, 0, 0, 0, 0, pipeline.Taipei))
	}
	return res, tx.Commit()
}
