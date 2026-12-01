// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export type Value = number | null | undefined

export const MIN_POINTS = 5

function pairs(xs: Value[], ys: Value[]): [number[], number[]] {
  const a: number[] = []
  const b: number[] = []
  const n = Math.min(xs.length, ys.length)
  for (let i = 0; i < n; i++) {
    const x = xs[i]
    const y = ys[i]
    if (
      typeof x === 'number' &&
      typeof y === 'number' &&
      Number.isFinite(x) &&
      Number.isFinite(y)
    ) {
      a.push(x)
      b.push(y)
    }
  }
  return [a, b]
}

function mean(v: number[]) {
  let s = 0
  for (const x of v) s += x
  return s / v.length
}

function pearsonOf(a: number[], b: number[]): number | null {
  if (a.length < MIN_POINTS) return null
  const ma = mean(a)
  const mb = mean(b)
  let sab = 0
  let saa = 0
  let sbb = 0
  for (let i = 0; i < a.length; i++) {
    const da = a[i]! - ma
    const db = b[i]! - mb
    sab += da * db
    saa += da * da
    sbb += db * db
  }
  if (saa === 0 || sbb === 0) return null
  return Math.max(-1, Math.min(1, sab / Math.sqrt(saa * sbb)))
}

function ranks(v: number[]): number[] {
  const order = v.map((x, i) => [x, i] as const).sort((p, q) => p[0] - q[0])
  const out = new Array<number>(v.length)
  let i = 0
  while (i < order.length) {
    let j = i
    while (j + 1 < order.length && order[j + 1]![0] === order[i]![0]) j++
    const r = (i + j) / 2 + 1
    for (let k = i; k <= j; k++) out[order[k]![1]] = r
    i = j + 1
  }
  return out
}

export function countPairs(xs: Value[], ys: Value[]): number {
  return pairs(xs, ys)[0].length
}

export function pearson(xs: Value[], ys: Value[]): number | null {
  const [a, b] = pairs(xs, ys)
  return pearsonOf(a, b)
}

export function spearman(xs: Value[], ys: Value[]): number | null {
  const [a, b] = pairs(xs, ys)
  if (a.length < MIN_POINTS) return null
  return pearsonOf(ranks(a), ranks(b))
}

export function linearFit(xs: Value[], ys: Value[]): { slope: number; intercept: number } | null {
  const [a, b] = pairs(xs, ys)
  if (a.length < MIN_POINTS) return null
  const ma = mean(a)
  const mb = mean(b)
  let sab = 0
  let saa = 0
  for (let i = 0; i < a.length; i++) {
    sab += (a[i]! - ma) * (b[i]! - mb)
    saa += (a[i]! - ma) ** 2
  }
  if (saa === 0) return null
  const slope = sab / saa
  return { slope, intercept: mb - slope * ma }
}

export type Level = '幾乎沒有關聯' | '弱' | '中等' | '強'

export interface Strength {
  level: Level
  positive: boolean
  label: string
  direction: string
  text: string
}

export function strength(r: number): Strength {
  const abs = Math.abs(r)
  const positive = r >= 0
  if (abs < 0.2) {
    return {
      level: '幾乎沒有關聯',
      positive,
      label: '幾乎沒有關聯',
      direction: '',
      text: '幾乎沒有關聯',
    }
  }
  const level: Level = abs < 0.4 ? '弱' : abs < 0.7 ? '中等' : '強'
  const label = `${level}${positive ? '正' : '負'}相關`
  const direction = positive ? '一個高、另一個也高' : '一個高、另一個反而低'
  return { level, positive, label, direction, text: `${label}，${direction}` }
}

export interface Scale {
  min: number
  max: number
  step: number
  ticks: number[]
}

export function niceScale(min: number, max: number, count = 5): Scale {
  if (!Number.isFinite(min) || !Number.isFinite(max))
    return { min: 0, max: 1, step: 1, ticks: [0, 1] }
  if (min === max) {
    const pad = Math.abs(min) * 0.1 || 1
    min -= pad
    max += pad
  }
  const raw = (max - min) / Math.max(1, count)
  const mag = 10 ** Math.floor(Math.log10(raw))
  const norm = raw / mag
  const step = (norm < 1.5 ? 1 : norm < 3 ? 2 : norm < 7 ? 5 : 10) * mag
  const lo = Math.floor(min / step) * step
  const hi = Math.ceil(max / step) * step
  const ticks: number[] = []
  for (let t = lo; t <= hi + step / 2; t += step) ticks.push(Number(t.toPrecision(12)))
  return { min: lo, max: hi, step, ticks }
}

export function stepDecimals(step: number): number {
  if (!(step > 0)) return 0
  return Math.max(0, Math.min(6, -Math.floor(Math.log10(step) + 1e-9)))
}
