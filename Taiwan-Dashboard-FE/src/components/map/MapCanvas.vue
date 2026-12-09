<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import * as maplibregl from 'maplibre-gl'
import type { GeoJSONSource, LngLatBoundsLike, Map as MapLibreMap } from 'maplibre-gl'
import { geoBounds } from 'd3-geo'
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, useId, watch } from 'vue'
import {
  API_BASE,
  getComponentData,
  getCountiesGeo,
  layerUrl,
  type CountyCollection,
} from '../../api/client'
import type { ByCountyItem, ComponentInfo, MapLayerInfo, Series } from '../../api/types'
import {
  applyBasemapTheme,
  applyMapSettings,
  basemapStyle,
  MAP_LIMITS,
  TAIWAN,
} from '../../lib/basemap'
import { mapSettings } from '../../lib/mapSettings'
import { formatNumber } from '../../lib/format'
import { rewind } from '../../lib/geo'
import { autoLevels, levelIn, levelsFor, type Level } from '../../lib/levels'
import { resolvedTheme } from '../../theme'
import {
  CURRENT_STYLE,
  loadTint,
  loadWindGrid,
  WIND_STYLE,
  WindAnimation,
  type FlowStyle,
  type Tint,
  type WindGrid,
} from '../../lib/windField'

const frameSliderId = useId()
import { onScheduledRefresh } from '../../composables/useRefreshClock'

export interface ActiveLayer {
  component: ComponentInfo
  layer: MapLayerInfo
}

const props = defineProps<{
  layers: ActiveLayer[]
  county: string | null
  insetBottom?: number
}>()

const emit = defineEmits<{
  select: [info: { title: string; rows: [string, string][] } | null]
  levels: [slug: string, levels: Level[]]
}>()

const el = ref<HTMLDivElement | null>(null)
const map = shallowRef<MapLibreMap | null>(null)
const ready = ref(false)
const counties = shallowRef<CountyCollection | null>(null)
const mobile = window.matchMedia('(max-width: 47.4375em)')

function color(v: string): string {
  if (!v.startsWith('var(')) return v
  return (
    getComputedStyle(document.documentElement).getPropertyValue(v.slice(4, -1)).trim() || '#3b82f6'
  )
}

onMounted(async () => {
  const m = new maplibregl.Map({
    container: el.value!,
    style: basemapStyle(),
    bounds: TAIWAN,
    ...MAP_LIMITS,
    fitBoundsOptions: { padding: 20 },
    maxZoom: 18,
    maxPitch: 70,
    attributionControl: { compact: true },
    locale: {
      'NavigationControl.ZoomIn': '放大',
      'NavigationControl.ZoomOut': '縮小',
      'NavigationControl.ResetBearing': '轉回正北和俯視',
      'GeolocateControl.FindMyLocation': '我的位置',
      'GeolocateControl.LocationNotAvailable': '無法取得位置',
      'AttributionControl.ToggleAttribution': '資料來源',
    },
  })
  m.addControl(new maplibregl.NavigationControl({ visualizePitch: true }), 'top-right')
  m.addControl(new maplibregl.GeolocateControl({ trackUserLocation: false }), 'top-right')
  map.value = m
  if (import.meta.env.DEV) (window as unknown as { __map: MapLibreMap }).__map = m
  m.on('load', () => {
    m.addLayer({
      id: 'buildings-3d',
      type: 'fill-extrusion',
      source: 'omt',
      'source-layer': 'building',
      minzoom: 13,
      paint: {
        'fill-extrusion-color': buildingColor(),
        'fill-extrusion-height': [
          'interpolate',
          ['linear'],
          ['zoom'],
          14,
          0,
          15.5,
          ['coalesce', ['get', 'render_height'], 6],
        ],
        'fill-extrusion-base': [
          'interpolate',
          ['linear'],
          ['zoom'],
          14,
          0,
          15.5,
          ['coalesce', ['get', 'render_min_height'], 0],
        ],
        'fill-extrusion-opacity': 0.9,
      },
    })
    applyMapSettings(m, mapSettings)
    ready.value = true
    if (!userMoved) focus()
  })
  m.on('click', onMapClick)
  m.on('mousemove', onMapHover)
  m.getCanvas().addEventListener('mouseleave', hideHover)
  m.getContainer().addEventListener('keydown', (e) => {
    if (e.key === 'Escape') hideHover()
  })
  resizeObserver = new ResizeObserver(() => {
    m.resize()
    if (!userMoved) focus()
  })
  resizeObserver.observe(el.value!)
  m.on('dragstart', () => (userMoved = true))
  m.on('zoomstart', (e) => {
    if ((e as { originalEvent?: unknown }).originalEvent) userMoved = true
  })
  try {
    counties.value = await getCountiesGeo()
  } catch {}
})

let resizeObserver: ResizeObserver | null = null
let userMoved = false
onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  wind?.destroy()
  map.value?.remove()
})

watch(resolvedTheme, () => {
  wind?.setTheme(resolvedTheme.value === 'dark')
  const m = map.value
  if (!m || !ready.value) return
  applyBasemapTheme(m)
  if (m.getLayer('buildings-3d'))
    m.setPaintProperty('buildings-3d', 'fill-extrusion-color', buildingColor())
  for (const id of [...added]) if (m.getLayer(id)?.type === 'fill') removeLayer(id)
  void sync()
})

watch(
  mapSettings,
  (s) => {
    if (map.value && ready.value) applyMapSettings(map.value, s)
  },
  { deep: true },
)

const added = new Set<string>()
const handlers: Record<string, ActiveLayer> = {}
let popup: maplibregl.Popup | null = null

function layerId(a: ActiveLayer) {
  return `l-${a.component.slug}-${a.layer.id}`
}

async function countyCollection(
  a: ActiveLayer,
  force = false,
): Promise<GeoJSON.FeatureCollection | null> {
  if (!counties.value) return null
  const res = await getComponentData(a.component.slug, 'data', {}, force)
  let values: Map<string, number | null>
  if (res.meta.data_shape === 'by_county') {
    values = new Map((res.data as ByCountyItem[]).map((d) => [d.county_code, d.data]))
  } else if (res.meta.data_shape === 'two_d') {
    const code = new Map(
      counties.value.features.map((f) => [f.properties.short_name, f.properties.code]),
    )
    const points = (res.data as Series[])[0]?.data ?? []
    values = new Map(
      points
        .filter((d) => code.has(d.x))
        .map((d) => [code.get(d.x)!, d.y] as [string, number | null]),
    )
  } else return null
  const levels =
    levelsFor(a.component.slug, a.component.topic, a.component.unit) ??
    autoLevels([...values.values()], a.component.unit)
  if (levels) emit('levels', a.component.slug, levels)
  const empty = color('var(--map-empty)')
  return {
    type: 'FeatureCollection',
    features: counties.value.features.map((f) => {
      const v = values.get(f.properties.code) ?? null
      return {
        type: 'Feature',
        geometry: f.geometry,
        properties: {
          ...f.properties,
          value: v,
          label:
            v === null ? '沒有資料' : `${formatNumber(v, a.component.decimals)}${a.component.unit}`,
          color: v !== null && levels ? color(levelIn(levels, v).color) : empty,
        },
      }
    }),
  }
}

async function addLayer(a: ActiveLayer) {
  const m = map.value!
  const id = layerId(a)
  if (a.layer.source_type === 'county_boundary') {
    const data = await countyCollection(a)
    if (!data || !props.layers.some((x) => layerId(x) === id)) return
    if (m.getSource(id)) (m.getSource(id) as GeoJSONSource).setData(data)
    else m.addSource(id, { type: 'geojson', data })
    if (!m.getLayer(id)) {
      m.addLayer({
        id,
        type: 'fill',
        source: id,
        paint: {
          'fill-color': ['get', 'color'],
          'fill-opacity': countyOpacity(),
          'fill-outline-color': resolvedTheme.value === 'dark' ? '#282a2c' : '#ffffff',
        },
      })
    }
  } else {
    const url = layerUrl(a.component.slug, a.layer.id, props.county)
    const style = (a.layer.style ?? {}) as {
      paint?: Record<string, unknown>
      layout?: Record<string, unknown>
      fit?: boolean
      minzoom?: number
      tiles?: string[]
      attribution?: string
    }
    if (a.layer.layer_type === 'raster' && style.tiles) {
      if (!m.getSource(id))
        m.addSource(id, {
          type: 'raster',
          tiles: style.tiles,
          tileSize: 256,
          attribution: style.attribution,
        })
      if (!m.getLayer(id))
        m.addLayer({
          id,
          type: 'raster',
          source: id,
          paint: style.paint ?? {},
        } as maplibregl.LayerSpecification)
      added.add(id)
      return
    }
    if (a.layer.layer_type === 'raster') {
      await addFrames(id, url, style.paint ?? {}, style.fit === true)
      return
    }
    if (a.layer.layer_type === 'wind') {
      await addWind(id, url, flowStyle(a.layer.style))
      return
    }
    let data: string | GeoJSON.FeatureCollection = url
    const fc = await fetchLayer(url)
    if (!props.layers.some((x) => layerId(x) === id)) return
    if (fc) {
      data = fc
      if (style.fit) {
        const b = fc.features.length ? geoBounds(fc) : null
        if (b && b.flat().every(Number.isFinite)) extents.set(id, b as Extent)
      }
    }
    if (m.getSource(id)) (m.getSource(id) as GeoJSONSource).setData(data)
    else m.addSource(id, { type: 'geojson', data })
    if (extents.has(id) && !userMoved) focus()
    if (!m.getLayer(id)) {
      m.addLayer({
        id,
        type: a.layer.layer_type,
        source: id,
        paint: style.paint ?? {},
        layout: style.layout ?? {},
        ...(style.minzoom ? { minzoom: style.minzoom } : {}),
      } as maplibregl.LayerSpecification)
    }
  }
  if (!handlers[id]) {
    handlers[id] = a
    m.on('mouseenter', id, () => (m.getCanvas().style.cursor = 'pointer'))
    m.on('mouseleave', id, () => (m.getCanvas().style.cursor = ''))
  }
  added.add(id)
}

function removeLayer(id: string) {
  const m = map.value!
  if (m.getLayer(id)) m.removeLayer(id)
  if (m.getSource(id)) m.removeSource(id)
  delete handlers[id]
  added.delete(id)
  const fitted = extents.delete(id)
  if (ranges.delete(id)) updateLimits()
  if (fitted && !userMoved) focus()
  if (frames.value.has(id)) {
    const next = new Map(frames.value)
    next.delete(id)
    frames.value = next
    if (!next.size) stopFrames()
  }
  if (winds.value.has(id)) {
    const next = new Map(winds.value)
    next.delete(id)
    winds.value = next
  }
}

type Corners = [[number, number], [number, number], [number, number], [number, number]]
interface MapFrame {
  time: string
  url: string
  coordinates: Corners
}
const frames = shallowRef(new Map<string, MapFrame[]>())
const frameTimes = computed(() =>
  [...new Set([...frames.value.values()].flat().map((f) => f.time))].sort(),
)
const frameIndex = ref(0)
const framePlaying = ref(false)
let frameTimer: number | undefined

async function addFrames(id: string, url: string, paint: Record<string, unknown>, fit = false) {
  const m = map.value!
  const fc = await fetchLayer(url)
  if (!props.layers.some((x) => layerId(x) === id)) return
  const list = framesOf(fc)
  added.add(id)
  const last = list.at(-1)
  if (!last) return
  const range = framesRange(list)
  if (range && !ranges.has(id)) {
    ranges.set(id, range)
    if (fit) extents.set(id, range)
    updateLimits()
    if (fit && !userMoved) focus()
  }
  if (!m.getSource(id))
    m.addSource(id, { type: 'image', url: last.url, coordinates: last.coordinates })
  if (!m.getLayer(id))
    m.addLayer({
      id,
      type: 'raster',
      source: id,
      paint: { 'raster-fade-duration': 0, ...paint },
    } as maplibregl.LayerSpecification)
  for (const f of list) new Image().src = f.url
  frames.value = new Map(frames.value).set(id, list)
  if (!framePlaying.value) frameIndex.value = frameTimes.value.length - 1
}

const winds = shallowRef(new Map<string, { style: FlowStyle; list: MapFrame[] }>())
const windShown = ref<MapFrame | null>(null)
const windGrids = new Map<string, Promise<WindGrid>>()
let wind: WindAnimation | null = null

function flowStyle(style: unknown): FlowStyle {
  return (style as { flow?: string } | null)?.flow === 'current' ? CURRENT_STYLE : WIND_STYLE
}

async function addWind(id: string, url: string, style: FlowStyle) {
  const fc = await fetchLayer(url)
  if (!props.layers.some((x) => layerId(x) === id)) return
  added.add(id)
  const list = framesOf(fc)
  const range = framesRange(list)
  if (range && !ranges.has(id)) {
    const v = style.view
    ranges.set(
      id,
      v
        ? [
            [Math.max(range[0][0], v.west), Math.max(range[0][1], v.south)],
            [Math.min(range[1][0], v.east), Math.min(range[1][1], v.north)],
          ]
        : range,
    )
    updateLimits()
  }
  winds.value = new Map(winds.value).set(id, { style, list })
}

function framesRange(list: MapFrame[]): Extent | null {
  if (!list.length) return null
  const lng = list.flatMap((f) => f.coordinates.map((c) => c[0]))
  const lat = list.flatMap((f) => f.coordinates.map((c) => c[1]))
  return [
    [Math.min(...lng), Math.min(...lat)],
    [Math.max(...lng), Math.max(...lat)],
  ]
}

function framesOf(fc: GeoJSON.FeatureCollection | null): MapFrame[] {
  return (fc?.features ?? [])
    .map((f) => {
      const p = (f.properties ?? {}) as Record<string, unknown>
      const [west, s, east, n] = [p.west, p.south, p.east, p.north].map(Number) as [
        number,
        number,
        number,
        number,
      ]
      const shift = east > 180 ? 360 : 0
      const [w, e] = [west - shift, east - shift]
      return {
        time: new Date(String(p.time)).toISOString(),
        url: String(p.url),
        coordinates: [
          [w, n],
          [e, n],
          [e, s],
          [w, s],
        ] as Corners,
      }
    })
    .filter(
      (f) => f.url.startsWith(`${API_BASE}/images/`) && f.coordinates.flat().every(Number.isFinite),
    )
    .sort((x, y) => (x.time < y.time ? -1 : 1))
}

async function showWind() {
  const m = map.value
  const entry = [...winds.value.values()][0]
  const list = entry?.list ?? []
  const at = frameTimes.value[frameIndex.value] ?? new Date().toISOString()
  const t = Date.parse(at)
  let best: MapFrame | null = null
  for (const f of list)
    if (!best || Math.abs(Date.parse(f.time) - t) < Math.abs(Date.parse(best.time) - t)) best = f
  if (!m || !best) {
    windShown.value = null
    wind?.setGrid(null)
    return
  }
  if (windShown.value?.url === best.url) return
  windShown.value = best
  const f = best
  let grid = windGrids.get(f.url)
  if (!grid) {
    const [[w, n], [e], , [, s]] = f.coordinates
    grid = loadWindGrid(f.url, { west: w, south: s, east: e, north: n }, entry!.style.max)
    windGrids.set(f.url, grid)
  }
  try {
    const g = await grid
    if (windShown.value?.url !== f.url) return
    if (!wind) {
      wind = new WindAnimation(m)
      wind.setTheme(resolvedTheme.value === 'dark')
    }
    wind.setGrid(g, entry!.style)
    tintUrl = ''
    void showTint()
  } catch {
    windGrids.delete(f.url)
    windShown.value = null
  }
}
watch([winds, frameIndex, frameTimes], () => void showWind())

const windLabel = computed(() => {
  const f = windShown.value
  if (!f) return ''
  const t = new Date(f.time).toLocaleString('zh-TW', {
    timeZone: 'Asia/Taipei',
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
  const name = [...winds.value.values()][0]?.style === CURRENT_STYLE ? '海流' : '風場'
  return `${name}：${t}${Date.parse(f.time) > Date.now() ? '（預報）' : ''}`
})

function showFrame() {
  const m = map.value
  const t = frameTimes.value[frameIndex.value]
  if (!m || !t) return
  for (const [id, list] of frames.value) {
    const f = [...list].reverse().find((x) => x.time <= t)
    const src = m.getSource(id) as maplibregl.ImageSource | undefined
    if (!src || !m.getLayer(id)) continue
    m.setLayoutProperty(id, 'visibility', f ? 'visible' : 'none')
    if (f) src.updateImage({ url: f.url, coordinates: f.coordinates })
  }
  void showTint()
}

const tints = new Map<string, Promise<Tint>>()
let tintUrl = ''
async function showTint() {
  const entry = [...winds.value.values()][0]
  const t = frameTimes.value[frameIndex.value]
  const list = [...frames.value.values()][0] ?? []
  const f = t ? [...list].reverse().find((x) => x.time <= t) : undefined
  if (!wind || entry?.style !== CURRENT_STYLE || !f) {
    tintUrl = ''
    wind?.setTint(null)
    return
  }
  if (tintUrl === f.url) return
  tintUrl = f.url
  let p = tints.get(f.url)
  if (!p) {
    const [[w, n], [e], , [, s]] = f.coordinates
    p = loadTint(f.url, { west: w, south: s, east: e, north: n })
    tints.set(f.url, p)
  }
  try {
    const tint = await p
    if (tintUrl === f.url) wind?.setTint(tint)
  } catch {
    tints.delete(f.url)
    tintUrl = ''
  }
}
watch([frameIndex, frames], showFrame)

const monthlyFrames = computed(() => {
  const [a, b] = frameTimes.value
  return !!a && !!b && Date.parse(b) - Date.parse(a) >= 27 * 864e5
})

const frameLabel = computed(() => {
  const t = frameTimes.value[frameIndex.value]
  if (t && monthlyFrames.value)
    return new Date(t).toLocaleDateString('zh-TW', {
      timeZone: 'Asia/Taipei',
      year: 'numeric',
      month: 'long',
    })
  return t
    ? new Date(t).toLocaleString('zh-TW', {
        timeZone: 'Asia/Taipei',
        month: 'numeric',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false,
      })
    : ''
})

function toggleFrames() {
  if (framePlaying.value) return stopFrames()
  framePlaying.value = true
  if (frameIndex.value >= frameTimes.value.length - 1) frameIndex.value = 0
  frameTimer = window.setInterval(() => {
    frameIndex.value = frameIndex.value >= frameTimes.value.length - 1 ? 0 : frameIndex.value + 1
  }, 500)
}

function stopFrames() {
  framePlaying.value = false
  window.clearInterval(frameTimer)
}
onBeforeUnmount(stopFrames)

type Extent = [[number, number], [number, number]]
const extents = new Map<string, Extent>()

const ranges = new Map<string, Extent>()

function updateLimits() {
  const m = map.value
  if (!m) return
  let [[w, s], [e, n]] = alongside(MAP_LIMITS.maxBounds as Extent, ranges.values())
  for (const [id, [[w2, s2], [e2, n2]]] of ranges) {
    const pad = extents.has(id) ? 1 : 0
    const dx = pad * Math.max(10, (e2 - w2) * 0.3)
    const dy = pad * Math.max(10, (n2 - s2) * 0.3)
    w = Math.min(w, w2 - dx)
    s = Math.max(-80, Math.min(s, s2 - dy))
    e = Math.max(e, e2 + dx)
    n = Math.min(80, Math.max(n, n2 + dy))
  }
  if (e - w > 359) {
    const c = (w + e) / 2
    ;[w, e] = [c - 179.9, c + 179.9]
  }
  m.setMinZoom(extents.size ? 1 : MAP_LIMITS.minZoom)
  m.setMaxBounds([
    [w, s],
    [e, n],
  ])
}

// 跨過換日線的影像用 -180 以西的經度表示，臺灣的範圍要跟著平移
function alongside(b: Extent, others: Iterable<Extent>): Extent {
  for (const o of others)
    if (o[0][0] < -180)
      return [
        [b[0][0] - 360, b[0][1]],
        [b[1][0] - 360, b[1][1]],
      ]
  return b
}

function nationalBounds(): LngLatBoundsLike {
  const [[w, s], [e, n]] = alongside(TAIWAN as Extent, extents.values())
  let b: Extent = [
    [w, s],
    [e, n],
  ]
  for (const [[w1, s2], [e1, n2]] of extents.values()) {
    const half = Math.min(120, (e1 - w1) / 2)
    const [w2, e2] = [(w1 + e1) / 2 - half, (w1 + e1) / 2 + half]
    b = [
      [Math.min(b[0][0], w2), Math.min(b[0][1], s2)],
      [Math.max(b[1][0], e2), Math.max(b[1][1], n2)],
    ]
  }
  return b
}

function countyOpacity(): maplibregl.ExpressionSpecification {
  const near: maplibregl.ExpressionSpecification | number = props.county
    ? ['case', ['==', ['get', 'code'], props.county], 0.8, 0.18]
    : 0.72
  const far: maplibregl.ExpressionSpecification | number = props.county
    ? ['case', ['==', ['get', 'code'], props.county], 0.2, 0.04]
    : 0.15
  return ['interpolate', ['linear'], ['zoom'], 12, near, 15, far]
}

function buildingColor() {
  return resolvedTheme.value === 'dark' ? '#5a616c' : '#bcc2ca'
}

async function sync() {
  const m = map.value
  if (!m || !ready.value) return
  const want = new Set(props.layers.map(layerId))
  for (const id of [...added]) if (!want.has(id)) removeLayer(id)
  const ordered = [...props.layers].sort(
    (a, b) =>
      Number(a.layer.source_type !== 'county_boundary') -
      Number(b.layer.source_type !== 'county_boundary'),
  )
  for (const a of ordered) {
    if (added.has(layerId(a)) && a.layer.source_type === 'county_boundary') {
      m.setPaintProperty(layerId(a), 'fill-opacity', countyOpacity())
      continue
    }
    if (added.has(layerId(a))) continue
    await addLayer(a)
  }
  const raster = (a: ActiveLayer) => a.layer.layer_type === 'raster'
  for (const a of [...ordered.filter(raster), ...ordered.filter((x) => !raster(x))])
    if (m.getLayer(layerId(a)) && a.layer.source_type !== 'county_boundary') m.moveLayer(layerId(a))
}

watch([() => props.layers.map(layerId).join(','), ready, counties], () => void sync())

function countyBounds(code: string): LngLatBoundsLike | null {
  const f = counties.value?.features.find((x) => x.properties.code === code)
  if (!f) return null
  const g = rewind(f).geometry
  let poly: GeoJSON.Polygon | null = null
  if (g.type === 'Polygon') poly = g
  else if (g.type === 'MultiPolygon') {
    let best = 0
    for (const p of g.coordinates) {
      const b = geoBounds({ type: 'Polygon', coordinates: p })
      const area = (b[1][0] - b[0][0]) * (b[1][1] - b[0][1])
      if (area > best) {
        best = area
        poly = { type: 'Polygon', coordinates: p }
      }
    }
  }
  if (!poly) return null
  const [[w, s], [e, n]] = geoBounds(poly)
  return [
    [w, s],
    [e, n],
  ]
}

function padding() {
  return { top: 40, left: 40, right: 40, bottom: 40 }
}

watch(
  () => props.insetBottom,
  (v) => {
    map.value?.setPadding({ top: 0, left: 0, right: 0, bottom: v ?? 0 })
    if (!userMoved) focus()
  },
)

function focus() {
  const m = map.value
  if (!m || !ready.value) return
  m.setPadding({ top: 0, left: 0, right: 0, bottom: props.insetBottom ?? 0 })
  const b = props.county ? countyBounds(props.county) : nationalBounds()
  if (b) m.fitBounds(b, { padding: padding(), duration: userMoved ? 600 : 0 })
  for (const id of added)
    if (m.getLayer(id) && m.getLayer(id)!.type === 'fill')
      m.setPaintProperty(id, 'fill-opacity', countyOpacity())
  for (const a of props.layers) {
    if (
      a.layer.source_type === 'query' &&
      a.layer.layer_type !== 'raster' &&
      a.layer.layer_type !== 'wind' &&
      added.has(layerId(a))
    ) {
      ;(m.getSource(layerId(a)) as GeoJSONSource | undefined)?.setData(
        layerUrl(a.component.slug, a.layer.id, props.county),
      )
    }
  }
}
function fetchLayer(url: string): Promise<GeoJSON.FeatureCollection | null> {
  return fetch(url, { cache: 'no-cache' })
    .then((r) => (r.ok ? (r.json() as Promise<GeoJSON.FeatureCollection>) : null))
    .catch(() => null)
}

async function refreshLayers() {
  const m = map.value
  if (!m || !ready.value) return
  for (const a of [...props.layers]) {
    const id = layerId(a)
    if (!added.has(id)) continue
    if (a.layer.source_type === 'county_boundary') {
      const data = await countyCollection(a, true)
      if (data) (m.getSource(id) as GeoJSONSource | undefined)?.setData(data)
      continue
    }
    const url = layerUrl(a.component.slug, a.layer.id, props.county)
    if (a.layer.layer_type === 'raster') {
      const style = (a.layer.style ?? {}) as {
        paint?: Record<string, unknown>
        tiles?: string[]
        fit?: boolean
      }
      if (!style.tiles) await addFrames(id, url, style.paint ?? {}, style.fit === true)
    } else if (a.layer.layer_type === 'wind') {
      await addWind(id, url, flowStyle(a.layer.style))
    } else {
      const fc = await fetchLayer(url)
      if (fc) (m.getSource(id) as GeoJSONSource | undefined)?.setData(fc)
    }
  }
}
onScheduledRefresh(refreshLayers)

watch(
  () => props.county,
  () => (userMoved = false),
)
watch([() => props.county, ready, counties], focus)

function flyToCounty(code: string) {
  const b = countyBounds(code)
  if (b) map.value?.fitBounds(b, { padding: padding(), duration: 600 })
}
defineExpose({ flyToCounty })

function onMapClick(e: maplibregl.MapMouseEvent) {
  const m = map.value!
  const ids = [...added].filter((id) => m.getLayer(id))
  const f = ids.length ? m.queryRenderedFeatures(e.point, { layers: ids })[0] : undefined
  if (!f) {
    popup?.remove()
    emit('select', null)
    return
  }
  const a = handlers[f.layer.id]
  if (a) showFeature(a, f, e.lngLat)
}

const canHover = window.matchMedia('(hover: hover) and (pointer: fine)')
let hoverKey = ''

function hideHover() {
  if (!hoverKey) return
  hoverKey = ''
  popup?.remove()
}

function onMapHover(e: maplibregl.MapMouseEvent) {
  if (!canHover.matches || mobile.matches) return
  const m = map.value!
  const ids = [...added].filter((id) => m.getLayer(id) && handlers[id])
  const f = ids.length ? m.queryRenderedFeatures(e.point, { layers: ids })[0] : undefined
  const a = f && handlers[f.layer.id]
  if (!f || !a) return hideHover()
  const key = `${f.layer.id}:${f.id ?? JSON.stringify(f.properties)}`
  if (key === hoverKey && popup?.isOpen()) {
    popup.setLngLat(e.lngLat)
    return
  }
  showFeature(a, f, e.lngLat, true)
  hoverKey = key
}

function showFeature(
  a: ActiveLayer,
  f: maplibregl.MapGeoJSONFeature,
  lngLat: maplibregl.LngLat,
  hover = false,
) {
  const p = f.properties as Record<string, unknown>
  let title: string
  let rows: [string, string][]
  if (a.layer.source_type === 'county_boundary') {
    title = String(p.name ?? '')
    rows = [[a.component.name, String(p.label ?? '')]]
  } else {
    const fields = (a.layer.popup_fields ?? []) as { key: string; name: string }[]
    title = a.layer.title
    rows = fields.map((x) => [
      x.name,
      p[x.key] === null || p[x.key] === undefined ? '—' : String(p[x.key]),
    ])
  }
  if (mobile.matches) {
    emit('select', { title, rows })
    return
  }
  const box = document.createElement('div')
  box.className = 'map-popup'
  const h = document.createElement('h4')
  h.textContent = title
  box.appendChild(h)
  for (const [k, v] of rows) {
    const line = document.createElement('p')
    const key = document.createElement('span')
    key.textContent = k
    const val = document.createElement('strong')
    val.textContent = v
    line.append(key, val)
    box.appendChild(line)
  }
  popup?.remove()
  hoverKey = ''
  popup = new maplibregl.Popup({
    closeButton: !hover,
    closeOnClick: !hover,
    maxWidth: '260px',
    offset: hover ? 14 : 0,
    className: hover ? 'map-popup-hover' : '',
  })
    .setLngLat(lngLat)
    .setDOMContent(box)
    .addTo(map.value!)
}
</script>

<template>
  <div class="map-root">
    <div
      ref="el"
      class="map-canvas"
      role="region"
      aria-label="地圖：可用滑鼠拖曳或方向鍵移動，滾輪或加減鍵縮放"
    ></div>
    <div
      v-if="frameTimes.length > 1"
      class="frame-bar"
      :style="{ bottom: `${(insetBottom ?? 0) + 28}px` }"
    >
      <button
        type="button"
        class="btn-plain"
        :aria-label="framePlaying ? '暫停' : '播放最近的變化'"
        @click="toggleFrames"
      >
        <span class="mi" aria-hidden="true">{{ framePlaying ? 'pause' : 'play_arrow' }}</span>
      </button>
      <label :for="frameSliderId" class="visually-hidden"
        >雷達、衛星等影像圖層的時間，用左右方向鍵切換前後一張</label
      >
      <input
        :id="frameSliderId"
        v-model.number="frameIndex"
        type="range"
        min="0"
        :max="frameTimes.length - 1"
        title="拖曳或用左右方向鍵切換影像圖層的時間"
        :aria-valuetext="frameLabel"
        @input="stopFrames"
      />
      <span class="frame-time">{{ frameLabel }}</span>
    </div>
    <p v-if="windLabel" class="wind-note">{{ windLabel }}</p>
  </div>
</template>

<style scoped>
.map-root {
  position: relative;
  width: 100%;
  height: 100%;
}
.map-canvas {
  width: 100%;
  height: 100%;
}
.frame-bar {
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
  width: min(26.25rem, calc(100% - 24px));
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-secondary);
  font-size: var(--font-s);
  box-shadow: 0 0 5px rgb(0 0 0 / 40%);
}
.wind-note {
  position: absolute;
  top: 10px;
  left: 50%;
  transform: translateX(-50%);
  margin: 0;
  white-space: nowrap;
  padding: 2px 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-secondary);
  font-size: var(--font-s);
  pointer-events: none;
}
.frame-bar input {
  flex: 1;
}
.frame-time {
  min-width: 7.5em;
  text-align: right;
  font-variant-numeric: tabular-nums;
}
</style>

<style>
.maplibregl-popup-content {
  padding: 8px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  box-shadow: 0 0 5px rgb(0 0 0 / 60%);
}
.maplibregl-popup-tip {
  display: none;
}
.maplibregl-popup-close-button {
  color: var(--text-muted);
}
.map-popup-hover {
  pointer-events: none;
}
.map-popup h4 {
  margin: 0 0 4px;
  font-size: var(--font-ms);
}
.map-popup p {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin: 0;
  font-size: 0.85rem;
}
.map-popup span {
  color: var(--text-muted);
}
.maplibregl-ctrl-group {
  border-radius: var(--radius) !important;
}
</style>
