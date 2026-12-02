// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { formatFreq, formatPeriod } from './format'

const now = new Date('2026-12-02T08:00:00+08:00')
const day = 86400

describe('formatPeriod', () => {
  it('shows the year for yearly data', () => {
    expect(formatPeriod('2025-12-31T00:00:00+08:00', 365 * day, now)).toBe('2025 年')
  })
  it('shows the month for monthly data', () => {
    expect(formatPeriod('2026-10-31T00:00:00+08:00', 30 * day, now)).toBe('2026 年 10 月')
    expect(formatPeriod('2025-02-01T00:00:00+08:00', 30 * day, now)).toBe('2025 年 2 月')
  })
  it('keeps the date otherwise', () => {
    expect(formatPeriod('2026-10-15T00:00:00+08:00', 30 * day, now)).toBe('10/15')
    expect(formatPeriod('2026-12-02T06:30:00+08:00', 3600, now)).toBe('06:30')
    expect(formatPeriod('2025-06-30T00:00:00+08:00', 365 * day, now)).toBe('2025/6/30')
  })
})

describe('formatFreq', () => {
  it('names quarters and half years', () => {
    expect(formatFreq(15 * day)).toBe('每半個月更新')
    expect(formatFreq(60 * day)).toBe('每兩個月更新')
    expect(formatFreq(91 * day)).toBe('每季更新')
    expect(formatFreq(182 * day)).toBe('每半年更新')
    expect(formatFreq(730 * day)).toBe('約兩年更新')
    expect(formatFreq(365 * day)).toBe('每年更新')
    expect(formatFreq(10 * day)).toBe('每10天更新')
  })
})
