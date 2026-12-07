// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import WaterTanks from './WaterTanks.vue'

beforeEach(() => {
  vi.useFakeTimers()
  vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) =>
    setTimeout(() => cb(performance.now()), 16),
  )
  vi.stubGlobal('cancelAnimationFrame', (id: number) => clearTimeout(id))
})
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

const items = (n: number) =>
  Array.from({ length: n }, (_, i) => ({ label: `水庫${i + 1}`, value: (i * 9) as number | null }))

function make(list: { label: string; value: number | null }[]) {
  const errors: unknown[] = []
  const w = mount(WaterTanks, {
    props: { items: list, decimals: 1, unit: '%', label: '蓄水率' },
    global: {
      config: {
        errorHandler: (e) => errors.push(e),
        warnHandler: (msg) => errors.push(msg),
      },
    },
  })
  return { w, errors }
}

const water = (w: ReturnType<typeof mount>, i: number) =>
  w.findAll('.water')[i]!.attributes('style') ?? ''

describe('WaterTanks', () => {
  it('draws one tank per item, up to eight', () => {
    expect(make(items(3)).w.findAll('li')).toHaveLength(3)
    const { w, errors } = make(items(15))
    expect(w.findAll('li')).toHaveLength(8)
    expect(errors).toEqual([])
  })

  it('reads each tank as plain text', () => {
    const { w } = make([{ label: '石門水庫', value: 85.2 }])
    expect(w.find('li .visually-hidden').text()).toBe('石門水庫 蓄水率 85.2%')
    expect(w.find('.tank').attributes('aria-hidden')).toBe('true')
    expect(w.find('ul').attributes('aria-label')).toBe('蓄水率')
  })

  it('rises from empty and caps the water at full', async () => {
    const { w } = make([{ label: '曾文水庫', value: 120.4 }])
    expect(water(w, 0)).toContain('translateY(100%)')
    vi.advanceTimersByTime(2000)
    await w.vm.$nextTick()
    expect(water(w, 0)).toContain('translateY(0%)')
    vi.advanceTimersByTime(2000)
    await w.vm.$nextTick()
    expect(w.find('.value').text()).toBe('120.4%')
  })

  it('leaves missing values empty', async () => {
    const { w } = make([{ label: '翡翠水庫', value: null }])
    vi.advanceTimersByTime(2000)
    await w.vm.$nextTick()
    expect(water(w, 0)).toContain('translateY(100%)')
    expect(w.find('.tank').classes()).toContain('empty')
    expect(w.find('li .visually-hidden').text()).toBe('翡翠水庫 蓄水率 沒有資料')
    expect(w.find('.value').text()).toBe('—')
  })

  it('moves to the new level when values update', async () => {
    const { w, errors } = make([{ label: '石門水庫', value: 40 }])
    vi.advanceTimersByTime(2000)
    await w.setProps({ items: [{ label: '石門水庫', value: 65 }] })
    expect(water(w, 0)).toContain('translateY(35%)')
    await w.setProps({ items: items(5) })
    expect(w.findAll('li')).toHaveLength(5)
    expect(errors).toEqual([])
  })
})
