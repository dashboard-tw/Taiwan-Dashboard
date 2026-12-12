// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import DataAccessView from './DataAccessView.vue'

const getComponent = vi.fn((slug: string) =>
  Promise.resolve({ slug, name: '各縣市目前停水', dataset_ids: ['water_outage', 'gone'] }),
)

vi.mock('../api/client', () => ({ getComponent: (s: string) => getComponent(s) }))
vi.mock('../api/catalog', () => ({
  getCatalog: () =>
    Promise.resolve({ datasets: [{ id: 'water_outage', name: '台灣自來水停水資訊' }] }),
}))

async function view(from?: string) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:p(.*)*', component: { template: '<div />' } }],
  })
  await router.push(from === undefined ? '/data-access' : { path: '/data-access', query: { from } })
  const w = mount(DataAccessView, { global: { plugins: [router], stubs: { SiteHeader: true } } })
  await flushPromises()
  return w
}

describe('DataAccessView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    getComponent.mockClear()
  })

  it('links the chart and its open datasets', async () => {
    const w = await view('/api/v1/components/water-outage-by-county/data')
    expect(w.findAll('h1')).toHaveLength(1)
    expect(w.find('.path code').text()).toBe('/api/v1/components/water-outage-by-county/data')
    expect(w.text()).toContain('各縣市目前停水')
    const hrefs = w.findAll('a').map((a) => a.attributes('href'))
    expect(hrefs).toContain('/components/water-outage-by-county')
    expect(hrefs).toContain('/developers/datasets/water_outage')
    expect(hrefs).not.toContain('/developers/datasets/gone')
    expect(hrefs).toContain('/login?redirect=/me/api/keys')
  })

  it('ignores anything that is not an API path', async () => {
    const w = await view('https://evil.example/<b>')
    expect(w.text()).not.toContain('evil')
    expect(getComponent).not.toHaveBeenCalled()
    expect(w.findAll('a').map((a) => a.attributes('href'))).toContain('/developers')
  })

  it('shows only the path for other endpoints', async () => {
    const w = await view('/api/v1/dashboards/weather')
    expect(w.find('.path code').text()).toBe('/api/v1/dashboards/weather')
    expect(getComponent).not.toHaveBeenCalled()
    expect(w.findAll('.cols li')).toHaveLength(0)
  })
})
