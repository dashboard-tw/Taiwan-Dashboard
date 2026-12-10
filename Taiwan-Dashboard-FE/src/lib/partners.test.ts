// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { partnerGroups, type Partner } from './partners'

describe('partnerGroups', () => {
  it('keeps kind order and drops empty kinds', () => {
    const list: Partner[] = [
      { name: 'B', kind: 'tech', desc: 'b' },
      { name: 'A', kind: 'data', desc: 'a' },
      { name: 'C', kind: 'tech', desc: 'c' },
    ]
    const groups = partnerGroups(list)
    expect(groups.map((g) => g.label)).toEqual(['提供資料', '技術合作'])
    expect(groups[1].items.map((p) => p.name)).toEqual(['B', 'C'])
  })

  it('returns nothing for an empty list', () => {
    expect(partnerGroups([])).toEqual([])
  })
})
