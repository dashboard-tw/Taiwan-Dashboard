// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import type { Map as MapLibreMap } from 'maplibre-gl'
import { describe, expect, it } from 'vitest'
import { applyMapSettings, basemapStyle } from './basemap'
import { defaultMapSettings } from './mapSettings'

function fakeMap() {
  const style = basemapStyle()
  const vis: Record<string, string> = {}
  for (const l of style.layers) vis[l.id] = String(l.layout?.visibility ?? 'visible')
  let terrain: unknown = null
  const sources = new Set(Object.keys(style.sources))
  const m = {
    getLayer: (id: string) => (id in vis ? {} : undefined),
    setLayoutProperty: (id: string, _k: string, v: string) => (vis[id] = v),
    getSource: (id: string) => (sources.has(id) ? {} : undefined),
    addSource: (id: string) => sources.add(id),
    getTerrain: () => terrain,
    setTerrain: (t: unknown) => (terrain = t),
  }
  return { m: m as unknown as MapLibreMap, vis }
}

describe('applyMapSettings', () => {
  it('3D 地形關閉時不載入低解析底圖', () => {
    const { m, vis } = fakeMap()
    applyMapSettings(m, defaultMapSettings())
    expect(vis['emap']).toBe('visible')
    expect(vis['emap-low']).toBe('none')
    expect(vis['photo-low']).toBe('none')
  })

  it('3D 地形開啟時在底圖下方墊低解析底圖', () => {
    const { m, vis } = fakeMap()
    applyMapSettings(m, { ...defaultMapSettings(), terrain: true })
    expect(vis['emap-low']).toBe('visible')
    applyMapSettings(m, { ...defaultMapSettings(), basemap: 'photo', terrain: true })
    expect(vis['emap-low']).toBe('none')
    expect(vis['photo-low']).toBe('visible')
    applyMapSettings(m, { ...defaultMapSettings(), basemap: 'none', terrain: true })
    expect(vis['photo-low']).toBe('none')
  })

  it('選向量地圖時只顯示向量圖層', () => {
    const { m, vis } = fakeMap()
    applyMapSettings(m, { ...defaultMapSettings(), basemap: 'vector', terrain: true })
    expect(vis['v-bg']).toBe('visible')
    expect(vis['v-road-major']).toBe('visible')
    expect(vis['emap']).toBe('none')
    expect(vis['emap-low']).toBe('none')
    applyMapSettings(m, defaultMapSettings())
    expect(vis['v-bg']).toBe('none')
    expect(vis['emap']).toBe('visible')
  })

  it('低解析底圖畫在正常底圖下面', () => {
    const ids = basemapStyle().layers.map((l) => l.id)
    expect(ids.indexOf('emap-low')).toBeLessThan(ids.indexOf('emap'))
    expect(ids.indexOf('photo-low')).toBeLessThan(ids.indexOf('photo'))
  })
})
