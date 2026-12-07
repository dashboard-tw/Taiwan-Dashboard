// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import text from '../../public/.well-known/security.txt?raw'

describe('security.txt', () => {
  it('lists a contact', () => {
    expect(text).toMatch(/^Contact: mailto:support@dashboard\.tw$/m)
  })

  it('expires within a year and not in the next 30 days', () => {
    const m = /^Expires: (.+)$/m.exec(text)
    expect(m).not.toBeNull()
    const left = new Date(m![1]!).getTime() - Date.now()
    const day = 86400000
    expect(left).toBeGreaterThan(30 * day)
    expect(left).toBeLessThan(366 * day)
  })
})
