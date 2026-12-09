// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import type { LngLat, Map as MapLibreMap } from 'maplibre-gl'

export interface FlowStyle {
  max: number
  view: { west: number; south: number; east: number; north: number } | null
  bands: number[]
  step: number
  light: boolean
}

export const WIND_STYLE: FlowStyle = {
  max: 50,
  view: { west: 112, south: 16, east: 132, north: 31 },
  bands: [3, 8, 14, 20],
  step: 0.09,
  light: false,
}

export const CURRENT_STYLE: FlowStyle = {
  max: 2,
  view: null,
  bands: [0.1, 0.3, 0.6, 1],
  step: 3,
  light: true,
}

export interface WindGrid {
  w: number
  h: number
  west: number
  south: number
  east: number
  north: number
  u: Float32Array
  v: Float32Array
  valid: Uint8Array
}

export async function loadWindGrid(
  url: string,
  bounds: { west: number; south: number; east: number; north: number },
  max: number,
): Promise<WindGrid> {
  const img = new Image()
  img.src = url
  await img.decode()
  const canvas = document.createElement('canvas')
  canvas.width = img.naturalWidth
  canvas.height = img.naturalHeight
  const ctx = canvas.getContext('2d', { willReadFrequently: true })!
  ctx.drawImage(img, 0, 0)
  const px = ctx.getImageData(0, 0, canvas.width, canvas.height).data
  const n = canvas.width * canvas.height
  const g: WindGrid = {
    w: canvas.width,
    h: canvas.height,
    ...bounds,
    u: new Float32Array(n),
    v: new Float32Array(n),
    valid: new Uint8Array(n),
  }
  for (let i = 0; i < n; i++) {
    if (px[i * 4 + 3]! < 128) continue
    g.u[i] = (px[i * 4]! / 254) * 2 * max - max
    g.v[i] = (px[i * 4 + 1]! / 254) * 2 * max - max
    g.valid[i] = 1
  }
  return g
}

export function sampleWind(g: WindGrid, lon: number, lat: number): [number, number] | null {
  lon = g.west + ((((lon - g.west) % 360) + 360) % 360)
  const fx = ((lon - g.west) / (g.east - g.west)) * (g.w - 1)
  const fy = ((g.north - lat) / (g.north - g.south)) * (g.h - 1)
  if (!(fx >= 0 && fy >= 0 && fx <= g.w - 1 && fy <= g.h - 1)) return null
  const x0 = Math.min(Math.floor(fx), g.w - 2)
  const y0 = Math.min(Math.floor(fy), g.h - 2)
  const dx = fx - x0
  const dy = fy - y0
  const i00 = y0 * g.w + x0
  const i10 = i00 + 1
  const i01 = i00 + g.w
  const i11 = i01 + 1
  if (!g.valid[i00] || !g.valid[i10] || !g.valid[i01] || !g.valid[i11]) return null
  const lerp = (a: Float32Array) =>
    (a[i00]! * (1 - dx) + a[i10]! * dx) * (1 - dy) + (a[i01]! * (1 - dx) + a[i11]! * dx) * dy
  return [lerp(g.u), lerp(g.v)]
}

export interface Tint {
  w: number
  h: number
  west: number
  east: number
  top: number
  bottom: number
  px: Uint8ClampedArray
}

const mercY = (lat: number) => Math.log(Math.tan(Math.PI / 4 + (lat * Math.PI) / 360))

export async function loadTint(
  url: string,
  bounds: { west: number; south: number; east: number; north: number },
): Promise<Tint> {
  const img = new Image()
  img.crossOrigin = 'anonymous'
  img.src = url
  await img.decode()
  const canvas = document.createElement('canvas')
  canvas.width = img.naturalWidth
  canvas.height = img.naturalHeight
  const ctx = canvas.getContext('2d', { willReadFrequently: true })!
  ctx.drawImage(img, 0, 0)
  return {
    w: canvas.width,
    h: canvas.height,
    west: bounds.west,
    east: bounds.east,
    top: mercY(bounds.north),
    bottom: mercY(bounds.south),
    px: ctx.getImageData(0, 0, canvas.width, canvas.height).data,
  }
}

function sampleTint(t: Tint, lon: number, lat: number): number {
  lon = t.west + ((((lon - t.west) % 360) + 360) % 360)
  const x = Math.floor(((lon - t.west) / (t.east - t.west)) * t.w)
  const y = Math.floor(((t.top - mercY(lat)) / (t.top - t.bottom)) * t.h)
  if (x < 0 || y < 0 || x >= t.w || y >= t.h) return -1
  return (y * t.w + x) * 4
}

interface Particle {
  lng: number
  lat: number
  age: number
}

const MAX_AGE = 90

export class WindAnimation {
  private map: MapLibreMap
  private canvas: HTMLCanvasElement
  private ctx: CanvasRenderingContext2D
  private buf = document.createElement('canvas')
  private anchor: [LngLat, LngLat] | null = null
  private grid: WindGrid | null = null
  private style: FlowStyle = WIND_STYLE
  private tint: Tint | null = null
  private prevTint: Tint | null = null
  private tintStart = 0
  private particles: Particle[] = []
  private raf = 0
  private moving = false
  private dark = false
  private reduced = window.matchMedia('(prefers-reduced-motion: reduce)')

  constructor(map: MapLibreMap) {
    this.map = map
    this.canvas = document.createElement('canvas')
    this.canvas.className = 'wind-canvas'
    this.canvas.setAttribute('aria-hidden', 'true')
    Object.assign(this.canvas.style, {
      position: 'absolute',
      inset: '0',
      pointerEvents: 'none',
    })
    const container = map.getContainer()
    container.insertBefore(this.canvas, container.querySelector('.maplibregl-control-container'))
    this.ctx = this.canvas.getContext('2d')!
    map.on('movestart', this.onMoveStart)
    map.on('move', this.onMove)
    map.on('moveend', this.onMoveEnd)
    map.on('resize', this.onResize)
    this.resize()
  }

  setTheme(dark: boolean) {
    this.dark = dark
  }

  setGrid(g: WindGrid | null, style: FlowStyle = WIND_STYLE) {
    this.grid = g
    this.style = style
    this.reset()
  }

  setTint(t: Tint | null) {
    if (t === this.tint) return
    this.prevTint = t && this.tint ? this.tint : null
    this.tintStart = performance.now()
    this.tint = t
    if (this.grid) this.fill()
    this.canvas.style.background = t ? 'rgba(6, 14, 28, 0.72)' : ''
  }

  destroy() {
    cancelAnimationFrame(this.raf)
    this.map.off('movestart', this.onMoveStart)
    this.map.off('move', this.onMove)
    this.map.off('moveend', this.onMoveEnd)
    this.map.off('resize', this.onResize)
    this.canvas.remove()
  }

  private onMoveStart = () => {
    this.moving = true
  }

  private onMove = () => {
    if (this.reduced.matches) this.drawStill()
  }

  private onMoveEnd = () => {
    this.moving = false
    this.fill()
    if (this.reduced.matches) this.drawStill()
  }

  private onResize = () => {
    this.resize()
    this.fill()
  }

  private resize() {
    const r = window.devicePixelRatio || 1
    const { clientWidth: w, clientHeight: h } = this.map.getContainer()
    this.canvas.width = Math.round(w * r)
    this.canvas.height = Math.round(h * r)
    this.canvas.style.width = `${w}px`
    this.canvas.style.height = `${h}px`
    this.ctx.setTransform(r, 0, 0, r, 0, 0)
  }

  private clear() {
    this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height)
  }

  private target() {
    const { clientWidth: w, clientHeight: h } = this.map.getContainer()
    if (this.tint) return Math.min(10000, Math.round((w * h) / 110))
    return Math.min(5000, Math.round((w * h) / 220))
  }

  private fill() {
    const n = this.target()
    if (this.particles.length > n) this.particles.length = n
    while (this.particles.length < n) this.particles.push(this.spawn(Math.random() * MAX_AGE))
  }

  private reset() {
    cancelAnimationFrame(this.raf)
    this.clear()
    this.particles = []
    if (!this.grid) return
    this.fill()
    if (this.reduced.matches) {
      this.drawStill()
      return
    }
    const loop = () => {
      this.follow()
      this.step(this.tint ? 0.96 : 0.93)
      this.raf = requestAnimationFrame(loop)
    }
    this.raf = requestAnimationFrame(loop)
  }

  // 地圖移動時把舊的軌跡跟著平移縮放
  private follow() {
    const m = this.map
    const { clientWidth: w, clientHeight: h } = m.getContainer()
    const a = this.anchor
    this.anchor = [m.unproject([0, 0]), m.unproject([w, h])]
    if (!a || !this.moving) return
    if (m.getBearing() !== 0 || m.getPitch() !== 0) {
      this.clear()
      return
    }
    const pa = m.project(a[0])
    const pb = m.project(a[1])
    const sx = (pb.x - pa.x) / w
    const sy = (pb.y - pa.y) / h
    if (Math.abs(pa.x) < 0.1 && Math.abs(pa.y) < 0.1 && Math.abs(sx - 1) < 1e-4) return
    const c = this.canvas
    if (this.buf.width !== c.width || this.buf.height !== c.height) {
      this.buf.width = c.width
      this.buf.height = c.height
    }
    const b = this.buf.getContext('2d')!
    b.clearRect(0, 0, c.width, c.height)
    b.drawImage(c, 0, 0)
    const r = c.width / w
    this.ctx.save()
    this.ctx.setTransform(1, 0, 0, 1, 0, 0)
    this.ctx.clearRect(0, 0, c.width, c.height)
    this.ctx.drawImage(this.buf, pa.x * r, pa.y * r, sx * c.width, sy * c.height)
    this.ctx.restore()
  }

  private drawStill() {
    this.clear()
    this.particles = []
    this.fill()
    for (let i = 0; i < 40; i++) this.step(0)
  }

  private spawn(age = 0): Particle {
    const { clientWidth: w, clientHeight: h } = this.map.getContainer()
    const ll = this.map.unproject([Math.random() * w, Math.random() * h])
    return { lng: ll.lng, lat: ll.lat, age }
  }

  private step(keep: number) {
    const g = this.grid
    if (!g) return
    const ctx = this.ctx
    if (keep > 0) {
      ctx.globalCompositeOperation = 'destination-in'
      ctx.fillStyle = `rgba(0, 0, 0, ${keep})`
      ctx.fillRect(0, 0, this.canvas.width, this.canvas.height)
      ctx.globalCompositeOperation = 'source-over'
    }
    const { clientWidth: w, clientHeight: h } = this.map.getContainer()
    const { view: box, bands } = this.style
    const paths = bands.map(() => new Path2D())
    const tint = this.tint
    const step = tint
      ? this.style.step * Math.min(3, Math.max(0.6, 2 ** ((this.map.getZoom() - 3) / 2)))
      : this.style.step
    const fadeIn = Math.min(1, (performance.now() - this.tintStart) / 900)
    const prev = fadeIn < 1 ? this.prevTint : null
    const tinted = new Map<string, Path2D>()
    for (let i = 0; i < this.particles.length; i++) {
      let p = this.particles[i]!
      if (p.age++ > MAX_AGE) p = this.particles[i] = this.spawn()
      const inside =
        !box || (p.lng >= box.west && p.lng <= box.east && p.lat >= box.south && p.lat <= box.north)
      const wind = inside ? sampleWind(g, p.lng, p.lat) : null
      const pt = this.map.project([p.lng, p.lat])
      if (!wind || pt.x < 0 || pt.y < 0 || pt.x > w || pt.y > h) {
        this.particles[i] = this.spawn(Math.random() * MAX_AGE)
        continue
      }
      const [u, v] = wind
      const speed = Math.hypot(u, v)
      const nx = pt.x + u * step
      const ny = pt.y - v * step
      let band = 0
      while (band < bands.length - 1 && speed >= bands[band + 1]!) band++
      let path = paths[band]!
      if (tint) {
        const k = sampleTint(tint, p.lng, p.lat)
        const a = k < 0 ? 0 : tint.px[k + 3]!
        if (a < 40) {
          this.particles[i] = this.spawn(Math.random() * MAX_AGE)
          continue
        }
        let r = tint.px[k]!
        let gr = tint.px[k + 1]!
        let bl = tint.px[k + 2]!
        const j = prev ? sampleTint(prev, p.lng, p.lat) : -1
        if (prev && j >= 0 && prev.px[j + 3]! >= 40) {
          r = prev.px[j]! + (r - prev.px[j]!) * fadeIn
          gr = prev.px[j + 1]! + (gr - prev.px[j + 1]!) * fadeIn
          bl = prev.px[j + 2]! + (bl - prev.px[j + 2]!) * fadeIn
        }
        const q = (x: number) => Math.min(255, Math.round(x / 12) * 12)
        const key = `${q(r)},${q(gr)},${q(bl)},${Math.round((a / 255) * (0.5 + band * 0.15) * 10) / 10}`
        path = tinted.get(key) ?? new Path2D()
        tinted.set(key, path)
      }
      path.moveTo(pt.x, pt.y)
      path.lineTo(nx, ny)
      const next = this.map.unproject([nx, ny])
      p.lng = next.lng
      p.lat = next.lat
    }
    ctx.lineWidth = tint ? 1.1 : 1.2
    ctx.lineCap = 'round'
    for (const [key, path] of tinted) {
      ctx.strokeStyle = `rgba(${key})`
      ctx.stroke(path)
    }
    if (tint) return
    paths.forEach((path, i) => {
      ctx.strokeStyle = this.color(i)
      ctx.stroke(path)
    })
  }

  private color(band: number): string {
    const alpha = [0.45, 0.65, 0.8, 0.95][band]!
    return this.dark || this.style.light
      ? `rgba(240, 246, 252, ${alpha})`
      : `rgba(23, 52, 89, ${alpha})`
  }
}
