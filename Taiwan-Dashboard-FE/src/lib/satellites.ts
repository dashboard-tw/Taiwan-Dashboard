// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { API_BASE } from '../api/client'

export interface SatelliteFeed {
  fields: string[]
  updated_at: string | null
  rows: (string | number)[][]
}

export {
  OBSERVER,
  ISS,
  MIN_ELEVATION,
  ORBITS,
  GROUPS,
  COUNTRIES,
  TAIWAN_OWNER,
  orbitClass,
  groupOf,
} from './satelliteCore'

const NAMES: [RegExp, (m: RegExpMatchArray) => string][] = [
  [/^FORMOSAT 7-(\d)$/, (m) => `福衛七號 ${m[1]}`],
  [/^FORMOSAT-5$/, () => '福衛五號'],
  [/^FORMOSAT-7R \(TRITON\)$/, () => '獵風者'],
  [/^FORMOSAT-8A$/, () => '福衛八號 A'],
  [/^ISS \(ZARYA\)$/, () => '國際太空站'],
  [/^CSS \(TIANHE\)$/, () => '天宮太空站'],
  [/^HST$/, () => '哈伯太空望遠鏡'],
  [/^HIMAWARI-(\d+)$/, (m) => `向日葵 ${m[1]} 號`],
]

export function displayName(name: string): string {
  for (const [re, f] of NAMES) {
    const m = name.match(re)
    if (m) return f(m)
  }
  return name
}

let feed: Promise<SatelliteFeed> | null = null

export function loadSatellites(): Promise<SatelliteFeed> {
  feed ??= fetch(`${API_BASE}/satellites`, { headers: { Accept: 'application/json' } }).then(
    async (r) => {
      if (!r.ok) throw new Error(`HTTP ${r.status}`)
      return (await r.json()) as SatelliteFeed
    },
  )
  feed.catch(() => (feed = null))
  return feed
}

export interface SkySat {
  norad: number
  name: string
  lon: number
  lat: number
  elevation: number
  owner: string
  group: number
  track: [number, number][]
}

export interface Pass {
  start: number
  end: number
  peak: number
  maxElevation: number
  visible: boolean
}

type Pending = { resolve: (v: never) => void; reject: (e: unknown) => void }

let worker: Worker | null = null
let ready: Promise<number> | null = null
let seq = 0
const pending = new Map<number, Pending>()

function call<T>(msg: Record<string, unknown>, transfer: Transferable[] = []): Promise<T> {
  const id = ++seq
  return new Promise<T>((resolve, reject) => {
    pending.set(id, { resolve: resolve as (v: never) => void, reject })
    worker!.postMessage({ ...msg, id }, transfer)
  })
}

// startEngine 在背景執行緒建好所有衛星的軌道模型，回傳衛星數量
export function startEngine(): Promise<number> {
  ready ??= loadSatellites().then((f) => {
    worker = new Worker(new URL('./satellites.worker.ts', import.meta.url), { type: 'module' })
    worker.onmessage = (e: MessageEvent<{ id: number; ok: boolean; value: unknown }>) => {
      const p = pending.get(e.data.id)
      if (!p) return
      pending.delete(e.data.id)
      if (e.data.ok) p.resolve(e.data.value as never)
      else p.reject(e.data.value)
    }
    return call<number>({ type: 'init', feed: f })
  })
  ready.catch(() => (ready = null))
  return ready
}

export interface Meta {
  norad: Int32Array
  names: string[]
  owners: string[]
  orbit: Uint8Array
  group: Uint8Array
  country: Uint8Array
  launch: string[]
  site: string[]
  mm: Float32Array
  ecc: Float32Array
  inc: Float32Array
}

export async function overhead(time: number): Promise<Int32Array> {
  await startEngine()
  return call<Int32Array>({ type: 'overhead', time })
}

const OWNERS: Record<string, string> = {
  US: '美國',
  PRC: '中國',
  CIS: '俄羅斯',
  UK: '英國',
  FR: '法國',
  GER: '德國',
  IT: '義大利',
  ESA: '歐洲太空總署',
  EUME: '歐洲氣象衛星組織',
  EUTE: '歐洲通訊衛星組織',
  JPN: '日本',
  IND: '印度',
  SKOR: '南韓',
  CA: '加拿大',
  AUS: '澳洲',
  ROC: '臺灣',
  ISS: '國際合作',
  SES: 'SES 公司',
  ITSO: '國際通訊衛星組織',
  LUXE: '盧森堡',
  SPN: '西班牙',
  ISRA: '以色列',
  BRAZ: '巴西',
  ARGN: '阿根廷',
  UAE: '阿聯',
  TURK: '土耳其',
  SING: '新加坡',
  THAI: '泰國',
  INDO: '印尼',
  NZ: '紐西蘭',
  FIN: '芬蘭',
  NOR: '挪威',
  SWED: '瑞典',
  NETH: '荷蘭',
}

export function ownerName(code: string): string {
  return OWNERS[code] ?? (code || '未知')
}

const SITES: Record<string, string> = {
  AFETR: '美國卡納維爾角',
  AFWTR: '美國范登堡',
  JSC: '中國酒泉',
  TAISC: '中國太原',
  XICLF: '中國西昌',
  WSC: '中國文昌',
  YSLA: '中國黃海海上發射',
  DLS: '中國東海海上發射',
  FRGUI: '法屬圭亞那庫魯',
  TYMSC: '哈薩克拜科努爾',
  VOSTO: '俄羅斯東方',
  PLMSC: '俄羅斯普列謝茨克',
  SRILR: '印度斯里赫里戈達',
  RLLB: '紐西蘭馬希亞半島',
  TANSC: '日本種子島',
  KSCUT: '日本內之浦',
  STARB: '美國星際基地',
  NSC: '韓國羅老',
  WLPIS: '美國沃洛普斯島',
  SEAL: '海上發射',
  ERAS: '美國空中發射',
  KODAK: '美國阿拉斯加科迪亞克',
}

export function siteName(code: string): string {
  return SITES[code] ?? (code || '未知')
}

// orbitShape 用平均運動和離心率算近地點、遠地點、週期
export function orbitShape(meanMotion: number, eccentricity: number) {
  const n = (meanMotion * 2 * Math.PI) / 86400
  const a = Math.cbrt(398600.4418 / (n * n))
  return {
    perigee: a * (1 - eccentricity) - 6378.137,
    apogee: a * (1 + eccentricity) - 6378.137,
    period: 1440 / meanMotion,
  }
}

export async function engineMeta(): Promise<Meta> {
  await startEngine()
  return call<Meta>({ type: 'meta' })
}

export async function frame(time: number): Promise<Float32Array> {
  await startEngine()
  return call<Float32Array>({ type: 'frame', time })
}

export async function groundTrack(
  norad: number,
  time: number,
): Promise<{ pts: Float32Array; split: number }> {
  await startEngine()
  return call({ type: 'track', norad, time })
}

export interface SatState {
  lon: number
  lat: number
  alt: number
  speed: number
  elevation: number
  azimuth: number
  range: number
  sunlit: boolean
}

export async function satState(norad: number, time: number): Promise<SatState | null> {
  await startEngine()
  return call({ type: 'state', norad, time })
}

export async function overheadList(time: number): Promise<{ i: number; el: number; az: number }[]> {
  await startEngine()
  return call({ type: 'overheadList', time })
}

export async function orbitRing(norad: number, time: number): Promise<Float32Array> {
  await startEngine()
  return call<Float32Array>({ type: 'ring', norad, time })
}

export async function sky(time: number, trackMinutes = 10): Promise<SkySat[]> {
  await startEngine()
  return call<SkySat[]>({ type: 'sky', time, trackMinutes })
}

export async function passes(norad: number, time: number, hours: number): Promise<Pass[]> {
  await startEngine()
  return call<Pass[]>({ type: 'passes', norad, time, hours })
}

// splitDateline 把跨過換日線的路徑拆成多段，地圖上才不會畫出橫跨全球的線
export function splitDateline(points: [number, number][]): [number, number][][] {
  const out: [number, number][][] = []
  let cur: [number, number][] = []
  for (const p of points) {
    const prev = cur[cur.length - 1]
    if (prev && Math.abs(p[0] - prev[0]) > 180) {
      out.push(cur)
      cur = []
    }
    cur.push(p)
  }
  if (cur.length > 1) out.push(cur)
  return out.filter((s) => s.length > 1)
}
