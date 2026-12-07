// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import LineButton from './LineButton.vue'

describe('LineButton', () => {
  it('links to the LINE page with a readable name', () => {
    const a = mount(LineButton).get('a')
    expect(a.attributes('href')).toBe('https://line.dashboard.tw/')
    expect(a.text()).toBe('用 LINE 查')
  })
})
