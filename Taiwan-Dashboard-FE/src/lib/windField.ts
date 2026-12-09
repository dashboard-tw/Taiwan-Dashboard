// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import type { LngLat, Map as MapLibreMap } from 'maplibre-gl'

export const WIND_MAX = 50

export const WIND_VIEW = { west: 112, south: 16, east: 132, north: 31 }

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
    g.u[i] = (px[i * 4]! / 254) * 2 * WIND_MAX - WIND_MAX
    g.v[i] = (px[i * 4 + 1]! / 254) * 2 * WIND_MAX - WIND_MAX
    g.valid[i] = 1
  }
  return g
}

export function sampleWind(g: WindGrid, lon: number, lat: number): [number, number] | null {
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

interface Particle {
  lng: number
  lat: number
  age: number
}

const BANDS = [3, 8, 14, 20]
const MAX_AGE = 90
const STEP = 0.09

export class WindAnimation {
  private map: MapLibreMap
  private canvas: HTMLCanvasElement
  private ctx: CanvasRenderingContext2D
  private buf = document.createElement('canvas')
  private anchor: [LngLat, LngLat] | null = null
  private grid: WindGrid | null = null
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

  setGrid(g: WindGrid | null) {
    this.grid = g
    this.reset()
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
      this.step(0.93)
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
    const box = WIND_VIEW
    const paths = BANDS.map(() => new Path2D())
    for (let i = 0; i < this.particles.length; i++) {
      let p = this.particles[i]!
      if (p.age++ > MAX_AGE) p = this.particles[i] = this.spawn()
      const inside =
        p.lng >= box.west && p.lng <= box.east && p.lat >= box.south && p.lat <= box.north
      const wind = inside ? sampleWind(g, p.lng, p.lat) : null
      const pt = this.map.project([p.lng, p.lat])
      if (!wind || pt.x < 0 || pt.y < 0 || pt.x > w || pt.y > h) {
        this.particles[i] = this.spawn(Math.random() * MAX_AGE)
        continue
      }
      const [u, v] = wind
      const speed = Math.hypot(u, v)
      const nx = pt.x + u * STEP
      const ny = pt.y - v * STEP
      let band = 0
      while (band < BANDS.length - 1 && speed >= BANDS[band + 1]!) band++
      paths[band]!.moveTo(pt.x, pt.y)
      paths[band]!.lineTo(nx, ny)
      const next = this.map.unproject([nx, ny])
      p.lng = next.lng
      p.lat = next.lat
    }
    ctx.lineWidth = 1.2
    ctx.lineCap = 'round'
    paths.forEach((path, i) => {
      ctx.strokeStyle = this.color(i)
      ctx.stroke(path)
    })
  }

  private color(band: number): string {
    const alpha = [0.45, 0.65, 0.8, 0.95][band]!
    return this.dark ? `rgba(240, 246, 252, ${alpha})` : `rgba(23, 52, 89, ${alpha})`
  }
}
