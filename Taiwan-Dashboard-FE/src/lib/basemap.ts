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
    [114, 18],
    [128, 30],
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

export function basemapPaint() {
  return rasterPaint('emap')
}

export function mapBackground() {
  return getComputedStyle(document.documentElement).getPropertyValue('--bg').trim() || '#090909'
}

export function basemapStyle(): StyleSpecification {
  return {
    version: 8,
    sources: {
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

export function applyBasemapTheme(m: MapLibreMap) {
  m.setPaintProperty('background', 'background-color', mapBackground())
  for (const id of RASTERS)
    for (const [k, v] of Object.entries(rasterPaint(id)))
      m.setPaintProperty(id, k as 'raster-opacity', v)
}

export function applyMapSettings(m: MapLibreMap, s: MapSettings) {
  const show = (id: string, on: boolean) => {
    if (m.getLayer(id)) m.setLayoutProperty(id, 'visibility', on ? 'visible' : 'none')
  }
  show('emap', s.basemap === 'emap')
  show('photo', s.basemap === 'photo')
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
