// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { byProviderOrder } from './providerOrder'

describe('byProviderOrder', () => {
  it('puts Google, Apple, GitHub first and keeps others after', () => {
    expect(byProviderOrder(['gov', 'github', 'apple', 'google'], (x) => x)).toEqual([
      'google',
      'apple',
      'github',
      'gov',
    ])
  })
})
