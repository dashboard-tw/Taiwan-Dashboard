// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import AnalysisView from './AnalysisView.vue'

const counties = Array.from({ length: 8 }, (_, i) => ({
  code: `${10000 + i}`,
  name: `測試${i}縣`,
  short_name: `測${i}`,
  name_en: '',
  lon: 0,
  lat: 0,
}))

vi.mock('../api/client', () => ({
  getCounties: () => Promise.resolve(counties),
  peekComponents: () => null,
  getComponents: () =>
    Promise.resolve([
      { slug: 'income-by-county', unit: '萬元', decimals: 1 },
      { slug: 'housing-price-by-county', unit: '萬元/坪', decimals: 1 },
    ]),
  getComponentData: (slug: string) =>
    Promise.resolve({
      meta: { data_shape: 'by_county' },
      data: counties.map((c, i) => ({
        county_code: c.code,
        data:
          slug === 'income-by-county' ? 100 + i * 10 : i === 7 ? null : 20 + i * 3 + (i % 2) * 5,
      })),
    }),
}))

function view(x = 'income-by-county', y = 'housing-price-by-county') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:p(.*)*', component: { template: '<div />' } }],
  })
  return mount(AnalysisView, { props: { x, y }, global: { plugins: [router] } })
}

describe('AnalysisView', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('draws a point per county with both values and shows r', async () => {
    const errors: unknown[] = []
    const spy = vi.spyOn(console, 'error').mockImplementation((e) => errors.push(e))
    const warn = vi.spyOn(console, 'warn').mockImplementation((e) => errors.push(e))
    const w = view()
    await flushPromises()
    await flushPromises()

    expect(w.findAll('h1')).toHaveLength(1)
    expect(w.find('.page-title > h1 + .tools').exists()).toBe(true)
    expect(w.findAll('g.pt')).toHaveLength(7)
    expect(w.find('g.pt').attributes('tabindex')).toBe('0')
    expect(w.find('.fit').attributes('d')).toMatch(/^M/)

    const r = w.find('.r-value').text()
    expect(r).toMatch(/^0\.\d\d$/)
    expect(Number(r)).toBeGreaterThan(0.7)
    expect(Number(r)).toBeLessThan(1)
    expect(w.text()).toContain('強正相關')
    expect(w.text()).toContain('7 個')
    expect(w.text()).toContain('相關不代表因果，可能有其他原因同時影響兩者。')
    expect(w.findAll('tbody tr')).toHaveLength(8)
    expect(w.findAll('select optgroup').length).toBeGreaterThan(5)
    expect(w.findAll('label select')).toHaveLength(2)

    await w.find('g.pt').trigger('focus')
    expect(w.find('.tip').text()).toContain('測試0縣')

    expect(errors).toEqual([])
    spy.mockRestore()
    warn.mockRestore()
  })

  it('says so when the indicator is unknown', async () => {
    const w = view('nope')
    await flushPromises()
    expect(w.text()).toContain('查無此指標')
    expect(w.findAll('h1')).toHaveLength(1)
  })
})
