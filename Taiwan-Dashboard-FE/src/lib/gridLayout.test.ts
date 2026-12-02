// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { arrange, spans } from './gridLayout'

const wide = (s: string) => s.startsWith('W')

function gaps(items: string[], cols: number): number {
  let col = 0
  let holes = 0
  for (const s of items) {
    if (wide(s)) {
      if (col) holes += cols - col
      col = 0
    } else col = (col + 1) % cols
  }
  return holes
}

describe('arrange', () => {
  it('moves wide cards to row boundaries', () => {
    const items = ['a', 'b', 'c', 'd', 'e', 'W1', 'f', 'g', 'W2']
    for (const cols of [2, 3, 4]) {
      const out = arrange(items, cols, wide)
      expect(out.sort()).toEqual([...items].sort())
      expect(gaps(arrange(items, cols, wide), cols)).toBe(0)
    }
  })
  it('keeps the order when nothing needs to move', () => {
    expect(arrange(['a', 'b', 'W', 'c'], 2, wide)).toEqual(['a', 'b', 'W', 'c'])
  })
  it('keeps the last partial row at the end', () => {
    expect(arrange(['a', 'b', 'c', 'W'], 2, wide)).toEqual(['a', 'b', 'W', 'c'])
  })
})

describe('spans', () => {
  it('stretches a partial last row', () => {
    const m = spans(['a', 'b', 'c', 'd', 'e', 'f'], 4, wide)
    expect([m.get('e'), m.get('f')]).toEqual([2, 2])
  })
  it('pairs a lone last card with the one before it', () => {
    const m = spans(['a', 'b', 'c', 'd', 'e'], 4, wide)
    expect([m.get('a'), m.get('d'), m.get('e')]).toEqual([2, 2, 2])
  })
  it('leaves full rows alone', () => {
    expect(spans(['a', 'b', 'W', 'c', 'd'], 2, wide).size).toBe(0)
  })
})

describe('lone last card after a wide card', () => {
  it('pulls one card down so the last row is shared', () => {
    const items = arrange(['a', 'b', 'c', 'd', 'W', 'e'], 4, wide)
    expect(items).toEqual(['a', 'b', 'c', 'W', 'd', 'e'])
    const m = spans(items, 4, wide)
    expect([m.get('a'), m.get('d'), m.get('e')]).toEqual([2, 2, 2])
  })
})
