// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen

import (
	"cmp"
	"context"
	"math"
	"net/http"
	"slices"

	"dashboard.tw/backend/internal/component"
)

// MinPoints 是計算相關係數至少要有的縣市數，和網站的交叉分析頁相同
const MinPoints = 5

type Indicator struct {
	Slug       string             `json:"slug"`
	Name       string             `json:"name"`
	Unit       string             `json:"unit"`
	ObservedAt *string            `json:"observed_at"`
	Sources    []component.Source `json:"sources"`
}

type AnalysisCounty struct {
	Code string   `json:"county_code"`
	Name string   `json:"county_name"`
	X    *float64 `json:"x"`
	Y    *float64 `json:"y"`
}

type Analysis struct {
	X         Indicator        `json:"x"`
	Y         Indicator        `json:"y"`
	N         int              `json:"n"`
	Pearson   *float64         `json:"pearson"`
	Spearman  *float64         `json:"spearman"`
	Slope     *float64         `json:"slope"`
	Intercept *float64         `json:"intercept"`
	Counties  []AnalysisCounty `json:"counties"`
	stale     bool
}

func (a *Analysis) Stale() bool { return a.stale }

func (s *Service) indicator(ctx context.Context, cat *component.Catalog, slug string) (Indicator, map[string]float64, bool, error) {
	comp := cat.Components[slug]
	if comp == nil {
		return Indicator{}, nil, false, &Error{Status: http.StatusNotFound, Code: "component_not_found", Message: "找不到這個元件：" + slug}
	}
	res, err := s.Data(ctx, Request{Slug: slug})
	if err != nil {
		return Indicator{}, nil, false, err
	}
	values, ok := component.ByCountyValues(res.Chart)
	if !ok || res.Meta.DataShape != component.ShapeByCounty {
		return Indicator{}, nil, false, &Error{Status: http.StatusBadRequest, Code: "not_by_county", Message: "這個元件不是各縣市的數值：" + slug}
	}
	ind := Indicator{Slug: slug, Name: comp.Name, Unit: comp.Unit, ObservedAt: res.Meta.ObservedAt, Sources: res.Meta.Sources}
	return ind, values, res.Meta.Stale, nil
}

func (s *Service) Analysis(ctx context.Context, x, y string) (*Analysis, error) {
	if x == y {
		return nil, &Error{Status: http.StatusBadRequest, Code: "same_indicator", Message: "x 和 y 要是不同的元件"}
	}
	cat, stale, err := s.Catalog(ctx)
	if err != nil {
		return nil, err
	}
	xi, xv, xs, err := s.indicator(ctx, cat, x)
	if err != nil {
		return nil, err
	}
	yi, yv, ys, err := s.indicator(ctx, cat, y)
	if err != nil {
		return nil, err
	}
	a := &Analysis{X: xi, Y: yi, Counties: []AnalysisCounty{}, stale: stale || xs || ys}
	var xs2, ys2 []float64
	for _, c := range cat.Counties {
		row := AnalysisCounty{Code: c.Code, Name: c.Name}
		if v, ok := xv[c.Code]; ok {
			row.X = &v
		}
		if v, ok := yv[c.Code]; ok {
			row.Y = &v
		}
		if row.X != nil && row.Y != nil {
			xs2 = append(xs2, *row.X)
			ys2 = append(ys2, *row.Y)
		}
		a.Counties = append(a.Counties, row)
	}
	a.N = len(xs2)
	a.Pearson = Pearson(xs2, ys2)
	a.Spearman = Spearman(xs2, ys2)
	a.Slope, a.Intercept = LinearFit(xs2, ys2)
	return a, nil
}

func mean(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x
	}
	return s / float64(len(v))
}

func Pearson(a, b []float64) *float64 {
	if len(a) < MinPoints || len(a) != len(b) {
		return nil
	}
	ma, mb := mean(a), mean(b)
	var sab, saa, sbb float64
	for i := range a {
		da, db := a[i]-ma, b[i]-mb
		sab += da * db
		saa += da * da
		sbb += db * db
	}
	if saa == 0 || sbb == 0 {
		return nil
	}
	r := math.Max(-1, math.Min(1, sab/math.Sqrt(saa*sbb)))
	return &r
}

func ranks(v []float64) []float64 {
	idx := make([]int, len(v))
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(p, q int) int { return cmp.Compare(v[p], v[q]) })
	out := make([]float64, len(v))
	for i := 0; i < len(idx); {
		j := i
		for j+1 < len(idx) && v[idx[j+1]] == v[idx[i]] {
			j++
		}
		r := float64(i+j)/2 + 1
		for k := i; k <= j; k++ {
			out[idx[k]] = r
		}
		i = j + 1
	}
	return out
}

func Spearman(a, b []float64) *float64 {
	if len(a) < MinPoints || len(a) != len(b) {
		return nil
	}
	return Pearson(ranks(a), ranks(b))
}

func LinearFit(a, b []float64) (slope, intercept *float64) {
	if len(a) < MinPoints || len(a) != len(b) {
		return nil, nil
	}
	ma, mb := mean(a), mean(b)
	var sab, saa float64
	for i := range a {
		sab += (a[i] - ma) * (b[i] - mb)
		saa += (a[i] - ma) * (a[i] - ma)
	}
	if saa == 0 {
		return nil, nil
	}
	s := sab / saa
	c := mb - s*ma
	return &s, &c
}
