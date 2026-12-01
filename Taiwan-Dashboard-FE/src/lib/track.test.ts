// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { afterEach, describe, expect, it } from 'vitest'
import { allowAnalytics, track } from './track'

const w = window as Window & { dataLayer?: unknown[] }

afterEach(() => {
  delete w.dataLayer
})

describe('track', () => {
  it('pushes the event to the dataLayer', () => {
    w.dataLayer = []
    track('chart_download', { component: 'aqi-by-county', format: 'CSV' })
    expect(w.dataLayer).toEqual([
      { event: 'chart_download', component: 'aqi-by-county', format: 'CSV' },
    ])
  })

  it('does nothing when GTM is not loaded', () => {
    expect(() => track('share')).not.toThrow()
  })

  it('turns GA off on the admin and alert test pages', () => {
    const flag = () => (window as unknown as Record<string, unknown>)['ga-disable-G-YRND6B0FRQ']
    allowAnalytics('/admin/users')
    expect(flag()).toBe(true)
    allowAnalytics('/test')
    expect(flag()).toBe(true)
    allowAnalytics('/testing')
    expect(flag()).toBe(false)
    allowAnalytics('/weather')
    expect(flag()).toBe(false)
  })
})
