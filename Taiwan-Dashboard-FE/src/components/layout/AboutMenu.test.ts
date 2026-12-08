// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { describe, expect, it } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { i18n } from '../../i18n'
import AboutMenu from './AboutMenu.vue'
import { feedbackOpen } from '../../lib/features'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/:any(.*)*', component: { template: '<div />' } }],
})

describe('AboutMenu', () => {
  it('展開後列出關於本站、開放資料 API 與使用說明', async () => {
    const w = mount(AboutMenu, {
      global: { plugins: [i18n, router, createPinia()] },
      attachTo: document.body,
    })
    const toggle = w.get('button')
    expect(toggle.attributes('aria-label')).toBe('關於')
    expect(w.find('#about-menu').exists()).toBe(false)
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    const text = w.get('#about-menu').text()
    for (const label of ['關於本站', '開放資料 API', '使用說明', 'LINE 官方帳號', 'Discord']) {
      expect(text).toContain(label)
    }
    expect(text.includes('意見交流')).toBe(feedbackOpen)
    await w.get('#about-menu a').trigger('keydown', { key: 'Escape' })
    expect(w.find('#about-menu').exists()).toBe(false)
    expect(document.activeElement).toBe(toggle.element)
    w.unmount()
  })
})
