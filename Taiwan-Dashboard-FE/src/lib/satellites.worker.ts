// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import {
  degreesLat,
  degreesLong,
  ecfToLookAngles,
  eciToEcf,
  eciToGeodetic,
  gstime,
  jday,
  json2satrec,
  propagate,
  sunPos,
  type EciVec3,
  type GeodeticLocation,
  type Kilometer,
  type OMMJsonObject,
  type SatRec,
} from './sgp4'
import { MIN_ELEVATION, OBSERVER, countryOf, groupOf, orbitClass } from './satelliteCore'
import type { SatelliteFeed } from './satellites'

const DEG = Math.PI / 180
const EARTH_RADIUS = 6378.137
const AU = 149597870.7

let recs: (SatRec | null)[] = []
let norad = new Int32Array(0)
let names: string[] = []
let owners: string[] = []
let orbit = new Uint8Array(0)
let group = new Uint8Array(0)
let country = new Uint8Array(0)
let launch: string[] = []
let site: string[] = []
let mm = new Float32Array(0)
let ecc = new Float32Array(0)
let inc = new Float32Array(0)
const index = new Map<number, number>()

const observer: GeodeticLocation = {
  latitude: OBSERVER.lat * DEG,
  longitude: OBSERVER.lon * DEG,
  height: OBSERVER.heightKm,
}

function init(feed: SatelliteFeed): number {
  const f = Object.fromEntries(feed.fields.map((k, i) => [k, i]))
  const n = feed.rows.length
  recs = new Array(n)
  norad = new Int32Array(n)
  names = new Array(n)
  owners = new Array(n)
  orbit = new Uint8Array(n)
  group = new Uint8Array(n)
  country = new Uint8Array(n)
  launch = new Array(n)
  site = new Array(n)
  mm = new Float32Array(n)
  ecc = new Float32Array(n)
  inc = new Float32Array(n)
  index.clear()
  feed.rows.forEach((r, i) => {
    const num = (k: string) => Number(r[f[k]!])
    const id = num('norad_id')
    const name = String(r[f.name!])
    norad[i] = id
    names[i] = name
    owners[i] = String(r[f.owner!] ?? '')
    orbit[i] = orbitClass(num('mean_motion'), num('eccentricity'))
    group[i] = groupOf(name)
    country[i] = countryOf(owners[i]!)
    launch[i] = String(r[f.launch_date!] ?? '')
    site[i] = String(r[f.launch_site!] ?? '')
    mm[i] = num('mean_motion')
    ecc[i] = num('eccentricity')
    inc[i] = num('inclination')
    index.set(id, i)
    const omm = {
      OBJECT_NAME: name,
      OBJECT_ID: '',
      EPOCH: String(r[f.epoch!]),
      MEAN_MOTION: num('mean_motion'),
      ECCENTRICITY: num('eccentricity'),
      INCLINATION: num('inclination'),
      RA_OF_ASC_NODE: num('raan'),
      ARG_OF_PERICENTER: num('arg_perigee'),
      MEAN_ANOMALY: num('mean_anomaly'),
      EPHEMERIS_TYPE: 0,
      CLASSIFICATION_TYPE: 'U',
      NORAD_CAT_ID: id,
      ELEMENT_SET_NO: 999,
      REV_AT_EPOCH: 0,
      BSTAR: num('bstar'),
      MEAN_MOTION_DOT: num('mean_motion_dot'),
      MEAN_MOTION_DDOT: num('mean_motion_ddot'),
    } as unknown as OMMJsonObject
    try {
      recs[i] = json2satrec(omm)
    } catch {
      recs[i] = null
    }
  })
  return n
}

function eci(i: number, date: Date): EciVec3<Kilometer> | null {
  const rec = recs[i]
  if (!rec) return null
  const pv = propagate(rec, date)
  const p = pv?.position
  if (!p || !Number.isFinite(p.x)) return null
  return p
}

function geo(p: EciVec3<Kilometer>, gmst: number): [number, number, number] {
  const g = eciToGeodetic(p, gmst as never)
  return [degreesLong(g.longitude), degreesLat(g.latitude), g.height]
}

function elevation(p: EciVec3<Kilometer>, gmst: number): number {
  return ecfToLookAngles(observer, eciToEcf(p, gmst as never) as never).elevation / DEG
}

// frame 回傳每顆衛星的場景座標，地球半徑是 1。算不出來的放在地心
function frame(time: number): Float32Array {
  const date = new Date(time)
  const gmst = gstime(date)
  const out = new Float32Array(recs.length * 3)
  const k = 1 / 6371
  for (let i = 0; i < recs.length; i++) {
    const p = eci(i, date)
    if (!p) continue
    const f = eciToEcf(p, gmst as never)
    out[i * 3] = f.x * k
    out[i * 3 + 1] = f.z * k
    out[i * 3 + 2] = -f.y * k
  }
  return out
}

// groundTrack 回傳星下點軌跡的場景座標，前段是過去，後段是未來
function groundTrack(id: number, time: number) {
  const i = index.get(id)
  const rec = i === undefined ? null : recs[i]
  if (i === undefined || !rec) return { pts: new Float32Array(0), split: 0 }
  const period = ((2 * Math.PI) / rec.no) * 60_000
  const span = Math.min(period * 1.5, 24 * 3600_000)
  const step = Math.max(10_000, span / 600)
  const out: number[] = []
  let split = 0
  for (let t = time - span / 3; t <= time + (span * 2) / 3; t += step) {
    if (split === 0 && t >= time) split = out.length / 3
    const d = new Date(t)
    const p = eci(i, d)
    if (!p) continue
    const f = eciToEcf(p, gstime(d) as never)
    const len = Math.hypot(f.x, f.y, f.z) / 1.003
    out.push(f.x / len, f.z / len, -f.y / len)
  }
  return { pts: new Float32Array(out), split }
}

// state 回傳選取衛星此刻的位置、速度和從臺灣看的方向
function state(id: number, time: number) {
  const i = index.get(id)
  const rec = i === undefined ? null : recs[i]
  if (i === undefined || !rec) return null
  const date = new Date(time)
  const pv = propagate(rec, date)
  const p = pv?.position
  const v = pv?.velocity
  if (!p || !v || !Number.isFinite(p.x)) return null
  const gmst = gstime(date)
  const [lon, lat, alt] = geo(p, gmst)
  const look = ecfToLookAngles(observer, eciToEcf(p, gmst as never) as never)
  const s = sunPos(jday(date)).rsun
  return {
    lon,
    lat,
    alt,
    speed: Math.hypot(v.x, v.y, v.z),
    elevation: look.elevation / DEG,
    azimuth: look.azimuth / DEG,
    range: look.rangeSat,
    sunlit: sunlit(p, { x: s.x * AU, y: s.y * AU, z: s.z * AU }),
  }
}

// overheadList 回傳此刻在臺灣上空的衛星，仰角高的在前面
function overheadList(time: number) {
  const date = new Date(time)
  const gmst = gstime(date)
  const out: { i: number; el: number; az: number }[] = []
  for (let i = 0; i < recs.length; i++) {
    const p = eci(i, date)
    if (!p) continue
    const look = ecfToLookAngles(observer, eciToEcf(p, gmst as never) as never)
    const el = look.elevation / DEG
    if (el >= MIN_ELEVATION) out.push({ i, el: Math.round(el), az: Math.round(look.azimuth / DEG) })
  }
  return out.sort((a, b) => b.el - a.el)
}

// ring 回傳一整圈軌道，轉到這個時刻的地球固定座標
function ring(id: number, time: number): Float32Array {
  const i = index.get(id)
  const rec = i === undefined ? null : recs[i]
  if (i === undefined || !rec) return new Float32Array(0)
  const period = ((2 * Math.PI) / rec.no) * 60_000
  const steps = 360
  const gmst = gstime(new Date(time))
  const c = Math.cos(gmst)
  const s = Math.sin(gmst)
  const out: number[] = []
  for (let k = 0; k <= steps; k++) {
    const p = eci(i, new Date(time + (period * k) / steps))
    if (!p) continue
    out.push(p.x * c + p.y * s, -p.x * s + p.y * c, p.z)
  }
  return new Float32Array(out)
}

// overhead 回傳此刻在臺灣上空的衛星索引
function overhead(time: number): Int32Array {
  const date = new Date(time)
  const gmst = gstime(date)
  const out: number[] = []
  for (let i = 0; i < recs.length; i++) {
    const p = eci(i, date)
    if (p && elevation(p, gmst) >= MIN_ELEVATION) out.push(i)
  }
  return new Int32Array(out)
}

function track(i: number, time: number, minutes: number, stepSec: number): [number, number][] {
  const pts: [number, number][] = []
  for (let t = 0; t <= minutes * 60; t += stepSec) {
    const d = new Date(time + t * 1000)
    const p = eci(i, d)
    if (!p) break
    const [lon, lat] = geo(p, gstime(d))
    pts.push([round(lon), round(lat)])
  }
  return pts
}

const round = (v: number) => Math.round(v * 1000) / 1000

function sky(time: number, trackMinutes: number) {
  const date = new Date(time)
  const gmst = gstime(date)
  const out = []
  for (let i = 0; i < recs.length; i++) {
    const p = eci(i, date)
    if (!p) continue
    const el = elevation(p, gmst)
    if (el < MIN_ELEVATION) continue
    const [lon, lat] = geo(p, gmst)
    out.push({
      norad: norad[i],
      name: names[i],
      lon: round(lon),
      lat: round(lat),
      elevation: Math.round(el),
      owner: owners[i],
      group: group[i],
      track: track(i, time, trackMinutes, 30),
    })
  }
  return out
}

// sunlit 用圓柱陰影判斷衛星是否照得到太陽
function sunlit(p: EciVec3<Kilometer>, sun: EciVec3<number>): boolean {
  const len = Math.hypot(sun.x, sun.y, sun.z)
  const ux = sun.x / len
  const uy = sun.y / len
  const uz = sun.z / len
  const dot = p.x * ux + p.y * uy + p.z * uz
  if (dot > 0) return true
  const px = p.x - dot * ux
  const py = p.y - dot * uy
  const pz = p.z - dot * uz
  return Math.hypot(px, py, pz) > EARTH_RADIUS
}

function sunElevation(date: Date): { el: number; sun: EciVec3<number> } {
  const s = sunPos(jday(date)).rsun
  const sun = { x: s.x * AU, y: s.y * AU, z: s.z * AU }
  const look = ecfToLookAngles(observer, eciToEcf(sun as never, gstime(date)) as never)
  return { el: look.elevation / DEG, sun }
}

function passes(id: number, time: number, hours: number) {
  const i = index.get(id)
  if (i === undefined) return []
  const out: {
    start: number
    end: number
    peak: number
    maxElevation: number
    visible: boolean
  }[] = []
  let cur: (typeof out)[number] | null = null
  const step = 20_000
  for (let t = time; t <= time + hours * 3600_000; t += step) {
    const d = new Date(t)
    const p = eci(i, d)
    if (!p) break
    const el = elevation(p, gstime(d))
    if (el >= 0) {
      if (!cur) cur = { start: t, end: t, peak: t, maxElevation: el, visible: false }
      cur.end = t
      if (el > cur.maxElevation) {
        cur.maxElevation = el
        cur.peak = t
      }
      if (el >= MIN_ELEVATION && !cur.visible) {
        const s = sunElevation(d)
        if (s.el < -6 && sunlit(p, s.sun)) cur.visible = true
      }
    } else if (cur) {
      if (cur.maxElevation >= MIN_ELEVATION)
        out.push({ ...cur, maxElevation: Math.round(cur.maxElevation) })
      cur = null
    }
  }
  return out
}

self.onmessage = (e: MessageEvent<Record<string, unknown> & { id: number; type: string }>) => {
  const m = e.data
  try {
    let value: unknown
    const transfer: Transferable[] = []
    switch (m.type) {
      case 'init':
        value = init(m.feed as SatelliteFeed)
        break
      case 'meta':
        value = { norad, names, owners, orbit, group, country, launch, site, mm, ecc, inc }
        break
      case 'frame': {
        const buf = frame(m.time as number)
        transfer.push(buf.buffer)
        value = buf
        break
      }
      case 'track': {
        const t = groundTrack(m.norad as number, m.time as number)
        transfer.push(t.pts.buffer)
        value = t
        break
      }
      case 'state':
        value = state(m.norad as number, m.time as number)
        break
      case 'overheadList':
        value = overheadList(m.time as number)
        break
      case 'ring': {
        const buf = ring(m.norad as number, m.time as number)
        transfer.push(buf.buffer)
        value = buf
        break
      }
      case 'overhead':
        value = overhead(m.time as number)
        break
      case 'sky':
        value = sky(m.time as number, m.trackMinutes as number)
        break
      case 'passes':
        value = passes(m.norad as number, m.time as number, m.hours as number)
        break
      default:
        throw new Error(`unknown message ${m.type}`)
    }
    self.postMessage({ id: m.id, ok: true, value }, { transfer })
  } catch (err) {
    self.postMessage({ id: m.id, ok: false, value: String(err) })
  }
}
