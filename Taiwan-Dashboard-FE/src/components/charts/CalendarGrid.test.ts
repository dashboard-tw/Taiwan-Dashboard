// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import CalendarGrid from './CalendarGrid.vue'

const days = (n: number, end = Date.UTC(2026, 10, 30)) =>
  Array.from({ length: n }, (_, i) => ({
    date: new Date(end - (n - 1 - i) * 86_400_000).toISOString().slice(0, 10),
    value: i as number | null,
  }))

const base = { color: '#2563eb', decimals: 1, unit: '%', label: '水庫蓄水率' }

function make(points: { date: string; value: number | null }[], extra = {}) {
  const errors: unknown[] = []
  const w = mount(CalendarGrid, {
    props: { ...base, points, ...extra },
    global: {
      config: {
        errorHandler: (e) => errors.push(e),
        warnHandler: (msg) => errors.push(msg),
      },
    },
  })
  return { w, errors }
}

const shown = (w: ReturnType<typeof mount>) => w.findAll('.cells i:not(.out)')

describe('CalendarGrid', () => {
  it('draws one cell per day and pads whole weeks', () => {
    const { w, errors } = make(days(10))
    expect(shown(w)).toHaveLength(10)
    expect(w.findAll('.cells i').length % 7).toBe(0)
    expect(errors).toEqual([])
  })

  it('keeps at most 53 weeks', () => {
    const { w } = make(days(500))
    expect(w.findAll('.cells i').length).toBeLessThanOrEqual(53 * 7)
    expect(shown(w).length).toBeGreaterThan(360)
  })

  it('merges points on the same day in Taipei time', () => {
    const { w } = make([
      { date: '2026-11-29T16:30:00Z', value: 10 },
      { date: '2026-11-30T03:00:00Z', value: 20 },
      { date: '2026-11-29T03:00:00Z', value: 4 },
    ])
    const cells = shown(w)
    expect(cells).toHaveLength(2)
    expect(cells[1]!.attributes('data-tip')).toBe('2026/11/30（一）：15.0 %')
  })

  it('outlines days without a value', () => {
    const pts = days(5)
    pts[2]!.value = null
    const { w } = make(pts)
    const empty = w.findAll('.cells i.empty')
    expect(empty).toHaveLength(1)
    expect(empty[0]!.attributes('data-tip')).toContain('沒有資料')
  })

  it('summarises the range for screen readers', () => {
    const { w } = make(days(3))
    const label = w.find('[role="img"]').attributes('aria-label')
    expect(label).toBe('水庫蓄水率，2026/11/28到2026/11/30，最高 2.0 %，最低 0.0 %，平均 1.0 %')
    expect(w.find('.plot').attributes('aria-hidden')).toBe('true')
  })

  it('uses level colours when levels are given', () => {
    const { w } = make(days(3), {
      levels: [
        { label: '低', color: 'rgb(255, 0, 0)', max: 1 },
        { label: '高', color: 'rgb(0, 0, 255)', min: 1 },
      ],
    })
    const cells = shown(w)
    expect(cells[0]!.attributes('style')).toContain('rgb(255, 0, 0)')
    expect(cells[2]!.attributes('style')).toContain('rgb(0, 0, 255)')
    expect(w.findAll('.legend .key')).toHaveLength(2)
  })

  it('handles no data and updates without errors', async () => {
    const { w, errors } = make([])
    expect(w.find('[role="img"]').attributes('aria-label')).toBe('水庫蓄水率，沒有資料')
    await w.setProps({ points: days(20) })
    expect(shown(w)).toHaveLength(20)
    await w.setProps({ points: days(21) })
    expect(shown(w)).toHaveLength(21)
    expect(errors).toEqual([])
  })
})
