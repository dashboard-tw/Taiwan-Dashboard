// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { breakGaps } from './gaps'

const min = 60_000
const pts = (xs: number[]) => xs.map((x) => ({ x: x * min, y: 1 }))

describe('breakGaps', () => {
  it('leaves regular series alone', () => {
    const data = pts([0, 15, 30, 45, 60])
    expect(breakGaps(data)).toEqual(data)
  })

  it('inserts a null after a long gap', () => {
    const out = breakGaps(pts([0, 15, 30, 45, 465, 480]))
    expect(out).toHaveLength(7)
    expect(out[4]).toEqual({ x: 60 * min, y: null })
    expect(out[5]!.x).toBe(465 * min)
  })

  it('keeps short irregular steps connected', () => {
    const data = pts([0, 15, 30, 70, 85, 100])
    expect(breakGaps(data)).toEqual(data)
  })

  it('leaves daily series alone', () => {
    const day = 24 * 60
    const data = pts([0, day, 2 * day, 3 * day, 12 * day])
    expect(breakGaps(data)).toEqual(data)
  })

  it('skips very short series', () => {
    const data = pts([0, 15, 500])
    expect(breakGaps(data)).toEqual(data)
  })
})
