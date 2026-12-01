// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export type Better = 'high' | 'low'

const BETTER: Record<string, Better> = {
  'income-by-county': 'high',
  'unemp-by-county': 'low',
  'crime-rate': 'low',
  'accident-a1-rate': 'low',
  'dv-by-county': 'low',
  'child-protection-by-county': 'low',
  'medical-per-10k': 'high',
  'cancer-rate-by-county': 'low',
  'death-rate-by-county': 'low',
  'er-crowding-by-county': 'low',
  'antibiotic-by-county': 'low',
  'ili-by-county': 'low',
  'toilet-accessible': 'high',
  'class-size': 'low',
  'pm25-by-county': 'low',
  'aqi-by-county': 'low',
  'aqi-over100-by-county': 'low',
  'waste-per-capita': 'low',
  'river-quality-by-county': 'low',
  'reservoir-by-county': 'high',
  'recycling-per-capita': 'high',
  'bus-stop-by-county': 'high',
  'tb-rate-by-county': 'low',
  'labor-violation-by-county': 'low',
  'pollution-complaint-rate': 'low',
  'kindergarten-public-share': 'high',
  'telecom-5g-per-capita': 'high',
}

export function betterOf(slug: string): Better | undefined {
  return BETTER[slug]
}

export function betterLabel(slug: string): string {
  const b = BETTER[slug]
  return b === 'high' ? '越高越好' : b === 'low' ? '越低越好' : ''
}

export type Verdict = 'good' | 'bad' | null

export function verdict(slug: string, rank: number, total: number): Verdict {
  const b = BETTER[slug]
  if (!b || total < 6) return null
  const third = Math.ceil(total / 3)
  const top = rank <= third
  const bottom = rank > total - third
  if (!top && !bottom) return null
  if (b === 'high') return top ? 'good' : 'bad'
  return top ? 'bad' : 'good'
}
