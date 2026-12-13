// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { COUNTRIES, GROUPS, ISS, ORBITS, TAIWAN_OWNER, type Meta } from './satellites'

export type ColorBy = 'orbit' | 'country' | 'group'

export const TAIWAN_COLOR = '#facc15'
export const ISS_COLOR = '#ffffff'
export const SPEEDS = [1, 10, 60, 300]
export const RANGE_MIN = 3 * 1440

export const PICKS = [
  { norad: ISS, label: '國際太空站', note: '有人駐守的太空站', icon: 'rocket_launch' },
  { norad: 48274, label: '天宮太空站', note: '中國的太空站', icon: 'rocket_launch' },
  { norad: 20580, label: '哈伯太空望遠鏡', note: '1990 年升空', icon: 'flare' },
  { norad: 42920, label: '福衛五號', note: '臺灣自製的光學遙測衛星', icon: 'satellite_alt' },
  { norad: 58017, label: '獵風者', note: '臺灣的氣象衛星', icon: 'satellite_alt' },
  { norad: 44349, label: '福衛七號', note: '六顆一組的氣象衛星', icon: 'satellite_alt' },
]

export interface Filters {
  orbits: boolean[]
  countries: boolean[]
  groups: boolean[]
  onlyTaiwan: boolean
  onlyOverhead: boolean
}

export function allFilters(): Filters {
  return {
    orbits: ORBITS.map(() => true),
    countries: COUNTRIES.map(() => true),
    groups: GROUPS.map(() => true),
    onlyTaiwan: false,
    onlyOverhead: false,
  }
}

const NAV = new Set([4, 5, 6, 7])

export const PRESETS = [
  { id: 'all', label: '全部' },
  { id: 'starlink', label: '星鏈' },
  { id: 'nav', label: '導航衛星' },
  { id: 'station', label: '太空站' },
  { id: 'geo', label: '同步軌道' },
  { id: 'taiwan', label: '臺灣的衛星' },
] as const

export type PresetId = (typeof PRESETS)[number]['id']

export function presetFilters(id: PresetId): Filters {
  const f = allFilters()
  if (id === 'starlink') f.groups = GROUPS.map((g) => g.id === 0)
  if (id === 'nav') f.groups = GROUPS.map((g) => NAV.has(g.id))
  if (id === 'station') f.groups = GROUPS.map((g) => g.id === 9)
  if (id === 'geo') f.orbits = ORBITS.map((o) => o.id === 2)
  if (id === 'taiwan') f.onlyTaiwan = true
  return f
}

export function isDefault(f: Filters) {
  return (
    !f.onlyTaiwan &&
    !f.onlyOverhead &&
    f.orbits.every(Boolean) &&
    f.countries.every(Boolean) &&
    f.groups.every(Boolean)
  )
}

function hex(c: string): [number, number, number] {
  const n = parseInt(c.slice(1), 16)
  return [(n >> 16) / 255, ((n >> 8) & 255) / 255, (n & 255) / 255]
}

export function colorOf(m: Meta, i: number, by: ColorBy): string {
  if (m.norad[i] === ISS) return ISS_COLOR
  if (by === 'country') return COUNTRIES[m.country[i]!]!.color
  if (by === 'group') return GROUPS[m.group[i]!]!.color
  if (m.owners[i] === TAIWAN_OWNER) return TAIWAN_COLOR
  return ORBITS[m.orbit[i]!]!.color
}

export function buildColors(m: Meta, by: ColorBy): Float32Array {
  const n = m.norad.length
  const out = new Float32Array(n * 3)
  const orbit = ORBITS.map((o) => hex(o.color))
  const country = COUNTRIES.map((c) => hex(c.color))
  const group = GROUPS.map((g) => hex(g.color))
  const tw = hex(TAIWAN_COLOR)
  const iss = hex(ISS_COLOR)
  for (let i = 0; i < n; i++) {
    let c =
      by === 'country'
        ? country[m.country[i]!]!
        : by === 'group'
          ? group[m.group[i]!]!
          : orbit[m.orbit[i]!]!
    if (by === 'orbit' && m.owners[i] === TAIWAN_OWNER) c = tw
    if (m.norad[i] === ISS) c = iss
    out[i * 3] = c[0]
    out[i * 3 + 1] = c[1]
    out[i * 3 + 2] = c[2]
  }
  return out
}

export function buildMask(m: Meta, f: Filters, overhead: Set<number> | null) {
  const n = m.norad.length
  const mask = new Uint8Array(n)
  let count = 0
  for (let i = 0; i < n; i++) {
    let ok: boolean
    if (f.onlyOverhead && !overhead?.has(i)) ok = false
    else if (f.onlyTaiwan) ok = m.owners[i] === TAIWAN_OWNER
    else ok = !!f.orbits[m.orbit[i]!] && !!f.countries[m.country[i]!] && !!f.groups[m.group[i]!]
    if (ok) {
      mask[i] = 255
      count++
    }
  }
  return { mask, count }
}

export function tally(m: Meta) {
  const orbit = ORBITS.map(() => 0)
  const country = COUNTRIES.map(() => 0)
  const group = GROUPS.map(() => 0)
  let taiwan = 0
  for (let i = 0; i < m.norad.length; i++) {
    orbit[m.orbit[i]!]!++
    country[m.country[i]!]!++
    group[m.group[i]!]!++
    if (m.owners[i] === TAIWAN_OWNER) taiwan++
  }
  return { orbit, country, group, taiwan }
}

const DIRS = ['北', '東北', '東', '東南', '南', '西南', '西', '西北']

export function compass(az: number) {
  return DIRS[Math.round((((az % 360) + 360) % 360) / 45) % 8]!
}

export const num = (v: number, d = 0) =>
  v.toLocaleString('zh-TW', { maximumFractionDigits: d, minimumFractionDigits: d })

export const fmt = (t: number, opts: Intl.DateTimeFormatOptions) =>
  new Date(t).toLocaleString('zh-TW', { timeZone: 'Asia/Taipei', hour12: false, ...opts })
