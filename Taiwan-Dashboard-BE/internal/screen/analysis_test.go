// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package screen

import (
	"math"
	"testing"
)

func near(t *testing.T, name string, got *float64, want float64) {
	t.Helper()
	if got == nil || math.Abs(*got-want) > 1e-4 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestCorrelation(t *testing.T) {
	near(t, "pearson", Pearson([]float64{1, 2, 3, 4, 5}, []float64{2, 4, 5, 4, 5}), 0.7746)
	near(t, "perfect", Pearson([]float64{1, 2, 3, 4, 5}, []float64{10, 8, 6, 4, 2}), -1)
	near(t, "spearman", Spearman([]float64{1, 2, 3, 4, 5}, []float64{1, 4, 9, 16, 100}), 1)
	near(t, "spearman ties", Spearman([]float64{1, 2, 2, 3, 4}, []float64{1, 2, 3, 4, 5}), 0.9747)
	slope, intercept := LinearFit([]float64{1, 2, 3, 4, 5}, []float64{3, 5, 7, 9, 11})
	near(t, "slope", slope, 2)
	near(t, "intercept", intercept, 1)
	if Pearson([]float64{1, 2, 3, 4}, []float64{1, 2, 3, 4}) != nil {
		t.Error("fewer than 5 counties must give no result")
	}
	if Pearson([]float64{1, 1, 1, 1, 1}, []float64{1, 2, 3, 4, 5}) != nil {
		t.Error("a flat series must give no result")
	}
}
