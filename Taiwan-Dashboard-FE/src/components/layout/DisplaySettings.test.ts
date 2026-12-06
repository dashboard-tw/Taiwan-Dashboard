// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import { i18n } from '../../i18n'
import { setFontScale } from '../../theme'
import DisplaySettings from './DisplaySettings.vue'

afterEach(() => setFontScale('normal'))

describe('DisplaySettings', () => {
  it('字級選項是有標籤的單選按鈕', async () => {
    const w = mount(DisplaySettings, { global: { plugins: [i18n] }, attachTo: document.body })
    const toggle = w.get('button')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    const legends = w.findAll('legend').map((l) => l.text())
    expect(legends).toEqual(['字級', '深淺色'])
    const radios = w.findAll('input[name="font-scale"]')
    expect(radios).toHaveLength(3)
    for (const r of radios) expect(r.element.closest('label')).not.toBeNull()
    w.unmount()
  })

  it('選特大會放大整站字級並記住', async () => {
    const w = mount(DisplaySettings, { global: { plugins: [i18n] }, attachTo: document.body })
    await w.get('button').trigger('click')
    await w.get('input[value="xlarge"]').setValue(true)
    expect(document.documentElement.dataset.font).toBe('xlarge')
    expect(localStorage.getItem('dashboardtw:font')).toBe('xlarge')
    await w.get('input[value="normal"]').setValue(true)
    expect(document.documentElement.hasAttribute('data-font')).toBe(false)
    expect(localStorage.getItem('dashboardtw:font')).toBeNull()
    w.unmount()
  })

  it('按 Esc 關閉並回到按鈕', async () => {
    const w = mount(DisplaySettings, { global: { plugins: [i18n] }, attachTo: document.body })
    const toggle = w.get('button')
    await toggle.trigger('click')
    await w.get('input[value="large"]').trigger('keydown', { key: 'Escape' })
    expect(w.find('#display-settings').exists()).toBe(false)
    expect(document.activeElement).toBe(toggle.element)
    w.unmount()
  })
})
