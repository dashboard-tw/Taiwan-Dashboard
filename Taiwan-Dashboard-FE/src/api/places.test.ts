// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { distanceText } from './places'
import { PLACE_STYLE } from '../lib/placeStyle'

describe('distanceText', () => {
  it('rounds short distances to 10 meters', () => {
    expect(distanceText(3)).toBe('10 公尺')
    expect(distanceText(246)).toBe('250 公尺')
  })
  it('uses kilometers from 1000 meters', () => {
    expect(distanceText(1234)).toBe('1.2 公里')
    expect(distanceText(23456)).toBe('23 公里')
  })
})

describe('PLACE_STYLE', () => {
  it('gives every category a distinct color', () => {
    const colors = Object.values(PLACE_STYLE).map((s) => s.color)
    expect(new Set(colors).size).toBe(colors.length)
  })
})
