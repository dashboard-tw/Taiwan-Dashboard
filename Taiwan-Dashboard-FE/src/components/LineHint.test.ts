// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { beforeEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import LineHint from './LineHint.vue'

describe('LineHint', () => {
  beforeEach(() => localStorage.clear())

  it('links to the LINE page', () => {
    const w = mount(LineHint)
    expect(w.find('a').attributes('href')).toBe('https://line.dashboard.tw/')
  })

  it('stays hidden after closing', async () => {
    const w = mount(LineHint)
    await w.find('button').trigger('click')
    expect(w.find('.line-hint').exists()).toBe(false)
    expect(mount(LineHint).find('.line-hint').exists()).toBe(false)
  })
})
