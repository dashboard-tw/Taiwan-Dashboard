// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import * as maplibregl from 'maplibre-gl'
import type { LngLatBoundsLike, Map as MapLibreMap, StyleSpecification } from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?url'
import { resolvedTheme } from '../theme'
import type { MapSettings } from './mapSettings'

maplibregl.setWorkerUrl(workerUrl)

export const TAIWAN: LngLatBoundsLike = [
  [119.3, 21.85],
  [122.05, 25.35],
]

export const MAP_LIMITS: { minZoom: number; maxBounds: LngLatBoundsLike } = {
  minZoom: 5,
  maxBounds: [
    [115.5, 20.8],
    [125.3, 27.2],
  ],
}

const NLSC =
  '<a href="https://maps.nlsc.gov.tw/" target="_blank" rel="noopener">內政部國土測繪中心</a>'

function nlsc(layer: string, maxzoom: number): maplibregl.RasterSourceSpecification {
  return {
    type: 'raster',
    tiles: [`https://wmts.nlsc.gov.tw/wmts/${layer}/default/GoogleMapsCompatible/{z}/{y}/{x}`],
    tileSize: 256,
    maxzoom,
    attribution: `圖資：${NLSC}`,
  }
}

const RASTERS = [
  'emap-low',
  'photo-low',
  'emap',
  'photo',
  'hillshade',
  'landuse',
  'village',
] as const
type RasterId = (typeof RASTERS)[number]

function rasterPaint(id: RasterId): Record<string, number> {
  const dark = resolvedTheme.value === 'dark'
  switch (id) {
    case 'emap-low':
    case 'emap':
      return dark
        ? { 'raster-brightness-max': 0.38, 'raster-saturation': -0.7, 'raster-contrast': 0.1 }
        : { 'raster-brightness-max': 1, 'raster-saturation': -0.2, 'raster-contrast': 0 }
    case 'photo-low':
    case 'photo':
      return { 'raster-brightness-max': dark ? 0.75 : 1 }
    case 'hillshade':
      return dark
        ? { 'raster-opacity': 0.5, 'raster-brightness-max': 0.45 }
        : { 'raster-opacity': 0.35, 'raster-brightness-max': 1 }
    case 'landuse':
      return { 'raster-opacity': dark ? 0.5 : 0.6 }
    case 'village':
      return dark
        ? { 'raster-opacity': 0.9, 'raster-brightness-min': 0.35 }
        : { 'raster-opacity': 0.9, 'raster-brightness-min': 0 }
  }
}

const OMT = '© OpenStreetMap 貢獻者 · OpenFreeMap'
const NAME: maplibregl.ExpressionSpecification = [
  'coalesce',
  ['get', 'name:zh-Hant'],
  ['get', 'name'],
]

function vectorColors() {
  return resolvedTheme.value === 'dark'
    ? {
        bg: '#0f1012',
        water: '#1c2024',
        park: '#121513',
        minor: '#1c1e21',
        mid: '#25282c',
        major: '#2f3236',
        mway: '#3a3d42',
        rail: '#2a2c30',
        bound: '#45484d',
        label: '#8d9196',
        road: '#666a70',
        halo: '#0f1012',
      }
    : {
        bg: '#f2f2f0',
        water: '#d6dbe0',
        park: '#e6e9e3',
        minor: '#ffffff',
        mid: '#ffffff',
        major: '#ffffff',
        mway: '#d9d9d6',
        rail: '#d0d0cc',
        bound: '#a9acb0',
        label: '#5f6368',
        road: '#7a7e83',
        halo: '#f2f2f0',
      }
}
type VectorColor = keyof ReturnType<typeof vectorColors>

const VECTOR_PAINT: [string, string, VectorColor][] = [
  ['v-bg', 'background-color', 'bg'],
  ['v-park', 'fill-color', 'park'],
  ['v-landcover', 'fill-color', 'park'],
  ['v-water', 'fill-color', 'water'],
  ['v-waterway', 'line-color', 'water'],
  ['v-road-minor', 'line-color', 'minor'],
  ['v-road-mid', 'line-color', 'mid'],
  ['v-road-major', 'line-color', 'major'],
  ['v-road-mway', 'line-color', 'mway'],
  ['v-rail', 'line-color', 'rail'],
  ['v-boundary', 'line-color', 'bound'],
  ['v-road-label', 'text-color', 'road'],
  ['v-road-label', 'text-halo-color', 'halo'],
  ['v-place-small', 'text-color', 'road'],
  ['v-place-small', 'text-halo-color', 'halo'],
  ['v-place-town', 'text-color', 'label'],
  ['v-place-town', 'text-halo-color', 'halo'],
]
const VECTOR_LAYERS = [...new Set(VECTOR_PAINT.map(([id]) => id))]

function vectorLayers(): maplibregl.LayerSpecification[] {
  const c = vectorColors()
  const hidden = { visibility: 'none' as const }
  const w = (a: number, b: number): maplibregl.ExpressionSpecification => [
    'interpolate',
    ['exponential', 1.6],
    ['zoom'],
    10,
    a,
    18,
    b,
  ]
  const road = (
    id: string,
    classes: string[],
    color: string,
    width: maplibregl.ExpressionSpecification,
    minzoom: number,
  ): maplibregl.LayerSpecification => ({
    id,
    type: 'line',
    source: 'omt',
    'source-layer': 'transportation',
    minzoom,
    filter: ['in', ['get', 'class'], ['literal', classes]],
    layout: { ...hidden, 'line-cap': 'round', 'line-join': 'round' },
    paint: { 'line-color': color, 'line-width': width },
  })
  const text = (color: string) => ({
    'text-color': color,
    'text-halo-color': c.halo,
    'text-halo-width': 1.5,
  })
  const font = ['Noto Sans Regular']
  return [
    { id: 'v-bg', type: 'background', layout: hidden, paint: { 'background-color': c.bg } },
    {
      id: 'v-park',
      type: 'fill',
      source: 'omt',
      'source-layer': 'park',
      layout: hidden,
      paint: { 'fill-color': c.park },
    },
    {
      id: 'v-landcover',
      type: 'fill',
      source: 'omt',
      'source-layer': 'landcover',
      filter: ['in', ['get', 'class'], ['literal', ['wood', 'grass', 'farmland']]],
      layout: hidden,
      paint: { 'fill-color': c.park, 'fill-opacity': 0.6 },
    },
    {
      id: 'v-water',
      type: 'fill',
      source: 'omt',
      'source-layer': 'water',
      layout: hidden,
      paint: { 'fill-color': c.water },
    },
    {
      id: 'v-waterway',
      type: 'line',
      source: 'omt',
      'source-layer': 'waterway',
      minzoom: 9,
      layout: hidden,
      paint: { 'line-color': c.water, 'line-width': w(0.5, 4) },
    },
    road('v-road-minor', ['minor', 'service'], c.minor, w(0.3, 8), 13),
    road('v-road-mid', ['tertiary', 'secondary'], c.mid, w(0.6, 12), 10),
    road('v-road-major', ['primary', 'trunk'], c.major, w(0.8, 16), 7),
    road('v-road-mway', ['motorway'], c.mway, w(1, 18), 6),
    {
      id: 'v-rail',
      type: 'line',
      source: 'omt',
      'source-layer': 'transportation',
      minzoom: 11,
      filter: ['==', ['get', 'class'], 'rail'],
      layout: hidden,
      paint: { 'line-color': c.rail, 'line-width': 1.2, 'line-dasharray': [3, 2] },
    },
    {
      id: 'v-boundary',
      type: 'line',
      source: 'omt',
      'source-layer': 'boundary',
      filter: ['<=', ['get', 'admin_level'], 4],
      layout: hidden,
      paint: { 'line-color': c.bound, 'line-width': 0.8, 'line-dasharray': [2, 2] },
    },
    {
      id: 'v-road-label',
      type: 'symbol',
      source: 'omt',
      'source-layer': 'transportation_name',
      minzoom: 15,
      layout: {
        ...hidden,
        'symbol-placement': 'line',
        'text-field': NAME,
        'text-font': font,
        'text-size': 12,
      },
      paint: text(c.road),
    },
    {
      id: 'v-place-small',
      type: 'symbol',
      source: 'omt',
      'source-layer': 'place',
      minzoom: 12,
      filter: ['in', ['get', 'class'], ['literal', ['suburb', 'village', 'neighbourhood']]],
      layout: { ...hidden, 'text-field': NAME, 'text-font': font, 'text-size': 12 },
      paint: text(c.road),
    },
    {
      id: 'v-place-town',
      type: 'symbol',
      source: 'omt',
      'source-layer': 'place',
      minzoom: 8,
      maxzoom: 15,
      filter: ['in', ['get', 'class'], ['literal', ['city', 'town']]],
      layout: {
        ...hidden,
        'text-field': NAME,
        'text-font': font,
        'text-size': ['interpolate', ['linear'], ['zoom'], 8, 11, 14, 15],
      },
      paint: text(c.label),
    },
  ]
}

export function basemapPaint() {
  return rasterPaint('emap')
}

export function mapBackground() {
  return getComputedStyle(document.documentElement).getPropertyValue('--bg').trim() || '#090909'
}

export function basemapStyle(): StyleSpecification {
  return {
    version: 8,
    glyphs: 'https://tiles.openfreemap.org/fonts/{fontstack}/{range}.pbf',
    sources: {
      omt: { type: 'vector', url: 'https://tiles.openfreemap.org/planet', attribution: OMT },
      'emap-low': nlsc('EMAP5', 12),
      'photo-low': nlsc('PHOTO2', 12),
      emap: nlsc('EMAP5', 18),
      photo: nlsc('PHOTO2', 18),
      hillshade: nlsc('MOI_HILLSHADE', 16),
      landuse: nlsc('LUIMAP', 18),
      village: nlsc('Village', 18),
    },
    layers: [
      { id: 'background', type: 'background', paint: { 'background-color': mapBackground() } },
      ...vectorLayers(),
      ...RASTERS.map((id) => ({
        id,
        type: 'raster' as const,
        source: id,
        paint: rasterPaint(id),
        layout: { visibility: id === 'emap' ? ('visible' as const) : ('none' as const) },
      })),
    ],
  }
}

// worldStyle 是只用向量圖磚的底圖，給看得到臺灣以外的地圖用
export function worldStyle(): StyleSpecification {
  const s = basemapStyle()
  s.layers = s.layers
    .filter((l) => l.id === 'background' || VECTOR_LAYERS.includes(l.id))
    .map(
      (l) =>
        ({ ...l, layout: { ...l.layout, visibility: 'visible' } }) as maplibregl.LayerSpecification,
    )
  for (const id of Object.keys(s.sources)) if (id !== 'omt') delete s.sources[id]
  return s
}

export function applyBasemapTheme(m: MapLibreMap) {
  m.setPaintProperty('background', 'background-color', mapBackground())
  for (const id of RASTERS.filter((r) => m.getLayer(r)))
    for (const [k, v] of Object.entries(rasterPaint(id)))
      m.setPaintProperty(id, k as 'raster-opacity', v)
  const c = vectorColors()
  for (const [id, k, key] of VECTOR_PAINT)
    if (m.getLayer(id)) m.setPaintProperty(id, k as 'fill-color', c[key])
}

export function applyMapSettings(m: MapLibreMap, s: MapSettings) {
  const show = (id: string, on: boolean) => {
    if (m.getLayer(id)) m.setLayoutProperty(id, 'visibility', on ? 'visible' : 'none')
  }
  show('emap', s.basemap === 'emap')
  show('photo', s.basemap === 'photo')
  for (const id of VECTOR_LAYERS) show(id, s.basemap === 'vector')
  show('emap-low', s.terrain && s.basemap === 'emap')
  show('photo-low', s.terrain && s.basemap === 'photo')
  for (const id of ['hillshade', 'landuse', 'village'] as const) show(id, s.overlays.includes(id))
  show('buildings-3d', s.buildings)
  if (s.terrain && !m.getSource('terrain'))
    m.addSource('terrain', {
      type: 'raster-dem',
      tiles: [`${location.origin}/assets/terrain/{z}/{x}/{y}.png`],
      encoding: 'terrarium',
      tileSize: 256,
      maxzoom: 11,
      bounds: [119.95, 21.85, 122.05, 25.35],
      attribution: `地形：${NLSC}`,
    })
  const on = !!m.getTerrain()
  if (s.terrain && !on) m.setTerrain({ source: 'terrain', exaggeration: 1.5 })
  if (!s.terrain && on) m.setTerrain(null)
}
