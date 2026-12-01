// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import {
  countPairs,
  linearFit,
  niceScale,
  pearson,
  spearman,
  stepDecimals,
  strength,
} from './correlation'

describe('pearson', () => {
  it('is 1 for a perfect line and -1 for a falling one', () => {
    const xs = [1, 2, 3, 4, 5, 6]
    expect(
      pearson(
        xs,
        xs.map((x) => 2 * x + 3),
      ),
    ).toBeCloseTo(1)
    expect(
      pearson(
        xs,
        xs.map((x) => -x),
      ),
    ).toBeCloseTo(-1)
  })

  it('matches a known value', () => {
    expect(pearson([1, 2, 3, 4, 5], [2, 4, 5, 4, 5])).toBeCloseTo(0.7746, 4)
  })

  it('only uses counties with both values', () => {
    const xs = [1, 2, null, 3, 4, 5, 6]
    const ys = [2, 4, 100, 6, 8, 10, undefined]
    expect(countPairs(xs, ys)).toBe(5)
    expect(pearson(xs, ys)).toBeCloseTo(1)
  })

  it('returns null with fewer than 5 points or no spread', () => {
    expect(pearson([1, 2, 3, 4], [1, 2, 3, 4])).toBeNull()
    expect(pearson([1, 2, 3, 4, null], [1, 2, 3, 4, 5])).toBeNull()
    expect(pearson([1, 1, 1, 1, 1], [1, 2, 3, 4, 5])).toBeNull()
  })
})

describe('spearman', () => {
  it('is 1 for any rising relation', () => {
    const xs = [1, 2, 3, 4, 5, 6]
    expect(
      spearman(
        xs,
        xs.map((x) => x ** 3),
      ),
    ).toBeCloseTo(1)
  })

  it('handles ties with average ranks', () => {
    expect(spearman([1, 2, 2, 3, 4], [1, 2, 3, 4, 5])).toBeCloseTo(0.9747, 4)
  })

  it('returns null with fewer than 5 points', () => {
    expect(spearman([1, 2, 3], [3, 2, 1])).toBeNull()
  })
})

describe('linearFit', () => {
  it('finds slope and intercept', () => {
    const fit = linearFit([1, 2, 3, 4, 5], [5, 7, 9, 11, 13])
    expect(fit?.slope).toBeCloseTo(2)
    expect(fit?.intercept).toBeCloseTo(3)
  })

  it('returns null with fewer than 5 points', () => {
    expect(linearFit([1, 2, 3, 4], [1, 2, 3, 4])).toBeNull()
  })
})

describe('strength', () => {
  it.each([
    [0.1, '幾乎沒有關聯', '幾乎沒有關聯'],
    [-0.19, '幾乎沒有關聯', '幾乎沒有關聯'],
    [0.3, '弱', '弱正相關'],
    [-0.5, '中等', '中等負相關'],
    [0.7, '強', '強正相關'],
    [-0.95, '強', '強負相關'],
  ])('describes %f', (r, level, label) => {
    const s = strength(r)
    expect(s.level).toBe(level)
    expect(s.label).toBe(label)
  })

  it('says which way the relation goes', () => {
    expect(strength(0.5).direction).toBe('一個高、另一個也高')
    expect(strength(-0.5).direction).toBe('一個高、另一個反而低')
    expect(strength(0.05).direction).toBe('')
  })
})

describe('niceScale', () => {
  it('rounds the range to friendly steps', () => {
    const s = niceScale(3.2, 47.9, 5)
    expect(s.step).toBe(10)
    expect(s.ticks).toEqual([0, 10, 20, 30, 40, 50])
  })

  it('works for small decimals and a single value', () => {
    expect(niceScale(0.12, 0.31, 4).ticks).toEqual([0.1, 0.15, 0.2, 0.25, 0.3, 0.35])
    expect(niceScale(5, 5).ticks.length).toBeGreaterThan(1)
  })

  it('picks decimals from the step', () => {
    expect(stepDecimals(10)).toBe(0)
    expect(stepDecimals(1)).toBe(0)
    expect(stepDecimals(0.5)).toBe(1)
    expect(stepDecimals(0.05)).toBe(2)
  })
})
