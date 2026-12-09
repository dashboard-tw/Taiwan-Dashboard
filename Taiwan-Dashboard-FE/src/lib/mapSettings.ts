// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { reactive, watch } from 'vue'

export type BasemapId = 'emap' | 'vector' | 'photo' | 'none'
export type OverlayId = 'landuse' | 'village' | 'hillshade'

export interface MapSettings {
  basemap: BasemapId
  overlays: OverlayId[]
  buildings: boolean
  terrain: boolean
}

export const BASEMAPS: { id: BasemapId; label: string }[] = [
  { id: 'emap', label: '電子地圖' },
  { id: 'vector', label: '向量地圖' },
  { id: 'photo', label: '航照' },
  { id: 'none', label: '無底圖' },
]

export const OVERLAYS: { id: OverlayId; label: string }[] = [
  { id: 'hillshade', label: '地形陰影' },
  { id: 'landuse', label: '國土利用現況' },
  { id: 'village', label: '村里界' },
]

export const LANDUSE_LEGEND = [
  { label: '農業', color: '#b4e073' },
  { label: '森林', color: '#38a800' },
  { label: '交通', color: '#e694a3' },
  { label: '水利', color: '#9ecaff' },
  { label: '建築', color: '#f6df24' },
  { label: '公共', color: '#ff9f29' },
  { label: '遊憩', color: '#acacf7' },
  { label: '礦鹽', color: '#956f23' },
  { label: '其他', color: '#c0af54' },
]

const KEY = 'dashboardtw:map'

export function defaultMapSettings(): MapSettings {
  return { basemap: 'emap', overlays: [], buildings: true, terrain: false }
}

export function parseMapSettings(raw: string | null): MapSettings {
  const s = defaultMapSettings()
  if (!raw) return s
  try {
    const v = JSON.parse(raw) as Partial<MapSettings>
    if (BASEMAPS.some((b) => b.id === v.basemap)) s.basemap = v.basemap!
    if (Array.isArray(v.overlays))
      s.overlays = OVERLAYS.map((o) => o.id).filter((id) => v.overlays!.includes(id))
    if (typeof v.buildings === 'boolean') s.buildings = v.buildings
    if (typeof v.terrain === 'boolean') s.terrain = v.terrain
  } catch {}
  return s
}

function load(): MapSettings {
  try {
    return parseMapSettings(localStorage.getItem(KEY))
  } catch {
    return defaultMapSettings()
  }
}

export const mapSettings = reactive<MapSettings>(load())

watch(
  mapSettings,
  (v) => {
    try {
      localStorage.setItem(KEY, JSON.stringify(v))
    } catch {}
  },
  { deep: true },
)
