// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { arrange, layout } from './gridLayout'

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

const map = (s: string) => s.startsWith('m')

describe('layout', () => {
  it('stretches only non-map cards in a partial last row', () => {
    const { order, span } = layout(['a', 'b', 'c', 'd', 'm1', 'e'], 4, wide, map)
    expect(order.slice(3)).toEqual(['m1', 'd', 'e'])
    expect(span.get('m1')).toBeUndefined()
    expect([span.get('d'), span.get('e')]).toEqual([2, 2])
  })
  it('swaps a map out of the last row', () => {
    const { order, span } = layout(['a', 'm1', 'm2', 'b', 'm3'], 4, wide, map)
    expect(order[4]).toBe('b')
    expect(span.get('b')).toBe(4)
    expect([...span.keys()].some(map)).toBe(false)
  })
  it('brings a non-map card across a wide card', () => {
    const { order, span } = layout(['m1', 'a', 'm2', 'm3', 'W', 'm4'], 4, wide, map)
    expect(order).toEqual(['m1', 'm4', 'm2', 'm3', 'W', 'a'])
    expect(span.get('a')).toBe(4)
  })
  it('leaves a row of only maps alone', () => {
    const { span } = layout(['m1', 'm2', 'm3', 'm4', 'm5'], 4, wide, map)
    expect(span.size).toBe(0)
  })
  it('uses fewer columns when only maps would be left over', () => {
    expect(layout(['m1', 'm2', 'm3', 'm4', 'W'], 3, wide, map).cols).toBe(2)
    expect(layout(['m1', 'm2', 'm3', 'm4'], 4, wide, map).cols).toBe(4)
  })
  it('never spans a map card', () => {
    const items = ['m1', 'a', 'W', 'm2', 'm3', 'b', 'm4', 'c']
    for (const cols of [2, 3, 4]) {
      const { span } = layout(items, cols, wide, map)
      expect([...span.keys()].some(map)).toBe(false)
    }
  })
})
