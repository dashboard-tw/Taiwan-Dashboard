// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import Supercluster, { type AnyProps, type ClusterFeature, type PointFeature } from 'supercluster'
import type { GeoJSONSource, Map as MapLibreMap } from 'maplibre-gl'

export interface PointProps {
  id: string
  c: string
}

type Feature = ClusterFeature<AnyProps> | PointFeature<PointProps>
type Pos = [number, number]

export const CLUSTER_MAX_ZOOM = 14
const DURATION = 380

export function featureKey(f: Feature): string {
  const p = f.properties as AnyProps
  return p.cluster ? `c${p.cluster_id}` : String(p.id)
}

function pos(f: Feature): Pos {
  return f.geometry.coordinates as Pos
}

// 從一組群集往下展開，找出每個子項目原本屬於哪個群集的位置
export function descendantOrigins(
  index: Supercluster<PointProps>,
  parents: Feature[],
  wanted: Set<string>,
  limit = 6000,
): Map<string, Pos> {
  const out = new Map<string, Pos>()
  const queue: [number, Pos][] = []
  for (const f of parents) {
    const p = f.properties as AnyProps
    if (p.cluster) queue.push([p.cluster_id as number, pos(f)])
    else if (wanted.has(featureKey(f))) out.set(featureKey(f), pos(f))
  }
  let ops = 0
  while (queue.length && ops < limit) {
    const [id, at] = queue.shift()!
    let children: Feature[]
    try {
      children = index.getChildren(id) as Feature[]
    } catch {
      continue
    }
    for (const c of children) {
      ops++
      const k = featureKey(c)
      if (wanted.has(k)) out.set(k, at)
      else if ((c.properties as AnyProps).cluster)
        queue.push([(c.properties as AnyProps).cluster_id as number, at])
    }
  }
  return out
}

function ease(t: number) {
  return 1 - Math.pow(1 - t, 3)
}

function lerp(a: Pos, b: Pos, t: number): Pos {
  return [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t]
}

function moved(features: Feature[], from: Map<string, Pos>, to: Map<string, Pos>, t: number) {
  return features.map((f) => {
    const k = featureKey(f)
    const a = from.get(k) ?? pos(f)
    const b = to.get(k) ?? pos(f)
    return { ...f, geometry: { type: 'Point' as const, coordinates: lerp(a, b, t) } }
  })
}

// 一個分類的點位。縮放時群集會分裂成子群集，或收回成一個
export class PlaceCluster {
  readonly index: Supercluster<PointProps>
  private map: MapLibreMap
  private source: string
  private animate: boolean
  private current: Feature[] = []
  private zoom = -1
  private frame = 0
  private animating = false

  constructor(
    map: MapLibreMap,
    source: string,
    points: PointFeature<PointProps>[],
    animate: boolean,
  ) {
    this.map = map
    this.source = source
    this.animate = animate
    this.index = new Supercluster<PointProps>({ radius: 46, maxZoom: CLUSTER_MAX_ZOOM })
    this.index.load(points)
  }

  private bbox(): GeoJSON.BBox {
    const b = this.map.getBounds()
    const w = b.getEast() - b.getWest()
    const h = b.getNorth() - b.getSouth()
    return [
      Math.max(-180, b.getWest() - w / 2),
      Math.max(-85, b.getSouth() - h / 2),
      Math.min(180, b.getEast() + w / 2),
      Math.min(85, b.getNorth() + h / 2),
    ]
  }

  private draw(features: Feature[]) {
    const src = this.map.getSource(this.source) as GeoJSONSource | undefined
    src?.setData({ type: 'FeatureCollection', features: features as GeoJSON.Feature[] })
  }

  expansionZoom(clusterId: number) {
    return Math.min(this.index.getClusterExpansionZoom(clusterId), CLUSTER_MAX_ZOOM + 1)
  }

  update() {
    const z = Math.max(0, Math.min(CLUSTER_MAX_ZOOM + 1, Math.floor(this.map.getZoom())))
    const next = this.index.getClusters(this.bbox(), z) as Feature[]
    const prev = this.current
    const prevZoom = this.zoom
    this.current = next
    this.zoom = z
    if (z === prevZoom && this.animating) return
    cancelAnimationFrame(this.frame)
    this.animating = false
    if (!this.animate || prevZoom < 0 || z === prevZoom || !prev.length) {
      this.draw(next)
      return
    }
    let render: (t: number) => Feature[]
    if (z > prevZoom) {
      const nextKeys = new Set(next.map(featureKey))
      const from = descendantOrigins(this.index, prev, nextKeys)
      render = (t) => moved(next, from, new Map(), t)
    } else {
      const prevKeys = new Set(prev.map(featureKey))
      const to = descendantOrigins(this.index, next, prevKeys)
      render = (t) => moved(prev, new Map(), to, t)
    }
    const start = performance.now()
    this.animating = true
    const step = (now: number) => {
      const t = Math.min(1, (now - start) / DURATION)
      if (t < 1) {
        this.draw(render(ease(t)))
        this.frame = requestAnimationFrame(step)
      } else {
        this.animating = false
        this.draw(this.current)
      }
    }
    this.frame = requestAnimationFrame(step)
  }

  countInView() {
    const b = this.map.getBounds()
    const z = Math.max(0, Math.min(CLUSTER_MAX_ZOOM + 1, Math.floor(this.map.getZoom())))
    let n = 0
    for (const f of this.index.getClusters(
      [b.getWest(), b.getSouth(), b.getEast(), b.getNorth()],
      z,
    ) as Feature[])
      n += ((f.properties as AnyProps).point_count as number | undefined) ?? 1
    return n
  }

  stop() {
    cancelAnimationFrame(this.frame)
    this.animating = false
  }
}

const RATIO = 2

function canvas(size: number) {
  const c = document.createElement('canvas')
  c.width = c.height = size * RATIO
  const ctx = c.getContext('2d')!
  ctx.scale(RATIO, RATIO)
  return { c, ctx }
}

function bubbleSize(label: string) {
  const n = label.endsWith('k') ? 1000 : Number(label)
  if (n >= 500) return 46
  if (n >= 100) return 40
  if (n >= 20) return 34
  return 28
}

// 群集泡泡：外圈淡色光暈，中間是數量
export function clusterImage(color: string, label: string) {
  const size = bubbleSize(label)
  const { c, ctx } = canvas(size)
  const r = size / 2
  ctx.fillStyle = color
  ctx.globalAlpha = 0.22
  ctx.beginPath()
  ctx.arc(r, r, r, 0, Math.PI * 2)
  ctx.fill()
  ctx.globalAlpha = 1
  ctx.beginPath()
  ctx.arc(r, r, r - 5, 0, Math.PI * 2)
  ctx.fill()
  ctx.strokeStyle = '#ffffff'
  ctx.lineWidth = 2
  ctx.stroke()
  ctx.fillStyle = '#ffffff'
  ctx.font = `700 ${size >= 40 ? 13 : 12}px "Noto Sans TC", system-ui, sans-serif`
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  ctx.fillText(label, r, r + 0.5)
  return { width: c.width, height: c.height, data: ctx.getImageData(0, 0, c.width, c.height).data }
}

// 單一地點：分類色的圓，中間是分類圖示
export function pointImage(color: string, icon: string) {
  const size = 28
  const { c, ctx } = canvas(size)
  const r = size / 2
  ctx.fillStyle = color
  ctx.beginPath()
  ctx.arc(r, r, r - 1.5, 0, Math.PI * 2)
  ctx.fill()
  ctx.strokeStyle = '#ffffff'
  ctx.lineWidth = 2
  ctx.stroke()
  ctx.fillStyle = '#ffffff'
  ctx.font = '17px "Material Icons Round"'
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  ctx.fillText(icon, r, r + 0.5)
  return { width: c.width, height: c.height, data: ctx.getImageData(0, 0, c.width, c.height).data }
}

export const IMAGE_RATIO = RATIO
