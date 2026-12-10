// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { badgeSnippet, partnerGroups, supporterSnippet, type PartnerKind } from './partners'

describe('partnerGroups', () => {
  it('keeps kind order and drops empty kinds', () => {
    const list: { name: string; group: PartnerKind }[] = [
      { name: 'B', group: 'tech' },
      { name: 'A', group: 'data' },
      { name: 'C', group: 'tech' },
    ]
    const groups = partnerGroups(list)
    expect(groups.map((g) => g.label)).toEqual(['提供資料', '技術合作'])
    expect(groups[1].items.map((p) => p.name)).toEqual(['B', 'C'])
  })

  it('returns nothing for an empty list', () => {
    expect(partnerGroups([])).toEqual([])
  })
})

describe('partner badges', () => {
  it('builds both snippets with the fixed size', () => {
    const popup = badgeSnippet('ABCDEFGHJKMN', 'data', true, 'A')
    expect(popup).toContain('https://dashboard.tw/partners/badge/ABCDEFGHJKMN')
    expect(popup).toContain('window.open')
    expect(popup).toContain('width="180" height="28"')
    expect(popup).toContain('這是臺灣儀表板的合作夥伴：A&#10;合作類別：資料協力')
    expect(badgeSnippet('ABCDEFGHJKMN', 'data', false)).toContain('target="_blank"')
  })

  it('links the open supporter badge to the home page without a code', () => {
    const html = supporterSnippet(false)
    expect(html).toContain('href="https://dashboard.tw/"')
    expect(html).not.toContain('/partners/badge/')
    expect(html).toContain('width="141" height="28"')
    expect(supporterSnippet(true)).toContain('](https://dashboard.tw/)')
  })
})
