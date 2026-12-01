// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { i18n } from '../../i18n'
import SiteFooter from './SiteFooter.vue'
import badgePng from '../../../public/badges/accessibility-aa.png?inline'

// 無障礙標章的連結與尺寸由核發規定，不能任意更改
const BADGE_URL = 'https://accessibility.moda.gov.tw/Applications/Detail?category=20261122185312'

function footer() {
  return mount(SiteFooter, {
    global: { plugins: [i18n], stubs: { RouterLink: { template: '<a><slot /></a>' } } },
  })
}

describe('SiteFooter', () => {
  it('keeps the AA accessibility badge as issued', () => {
    const img = footer().find('img[src="/badges/accessibility-aa.png"]')
    expect(img.exists()).toBe(true)
    expect(img.attributes('width')).toBe('88')
    expect(img.attributes('height')).toBe('31')
    expect(img.attributes('alt')).toBe('通過AA無障礙網頁檢測')
    expect(img.element.closest('a')?.getAttribute('href')).toBe(BADGE_URL)
  })

  it('ships the badge image', () => {
    const bin = atob(badgePng.split(',')[1] ?? '')
    const u32 = (at: number) =>
      ((bin.charCodeAt(at) << 24) |
        (bin.charCodeAt(at + 1) << 16) |
        (bin.charCodeAt(at + 2) << 8) |
        bin.charCodeAt(at + 3)) >>>
      0
    expect(bin.slice(1, 4)).toBe('PNG')
    expect(Math.abs(u32(16) / u32(20) - 88 / 31)).toBeLessThan(0.05)
  })

  it('says the site is not part of any government agency', () => {
    expect(footer().text()).toContain('不隸屬於任何政府機關')
  })
})
