// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export interface TimePoint {
  x: number
  y: number | null
}

const GAP_FACTOR = 3
const MAX_STEP = 24 * 3600 * 1000

export function breakGaps<T extends TimePoint>(data: T[]): (T | TimePoint)[] {
  if (data.length < 4) return data
  const steps = data
    .slice(1)
    .map((p, i) => p.x - data[i]!.x)
    .filter((d) => d > 0)
    .sort((a, b) => a - b)
  const step = steps[Math.floor(steps.length / 2)]
  if (!step || step >= MAX_STEP) return data
  const out: (T | TimePoint)[] = [data[0]!]
  for (let i = 1; i < data.length; i++) {
    const prev = data[i - 1]!
    if (data[i]!.x - prev.x > step * GAP_FACTOR) out.push({ x: prev.x + step, y: null })
    out.push(data[i]!)
  }
  return out
}
