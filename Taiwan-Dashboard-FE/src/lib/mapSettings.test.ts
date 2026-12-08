// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { defaultMapSettings, parseMapSettings } from './mapSettings'

describe('parseMapSettings', () => {
  it('預設是電子地圖', () => {
    expect(parseMapSettings(null)).toEqual(defaultMapSettings())
    expect(defaultMapSettings().basemap).toBe('emap')
  })

  it('讀回儲存的設定', () => {
    const s = parseMapSettings(
      JSON.stringify({
        basemap: 'photo',
        overlays: ['village', 'landuse'],
        buildings: false,
        terrain: true,
      }),
    )
    expect(s).toEqual({
      basemap: 'photo',
      overlays: ['landuse', 'village'],
      buildings: false,
      terrain: true,
    })
  })

  it('忽略不認得的值', () => {
    const s = parseMapSettings(JSON.stringify({ basemap: 'osm', overlays: ['x'], buildings: 1 }))
    expect(s).toEqual(defaultMapSettings())
    expect(parseMapSettings('{bad')).toEqual(defaultMapSettings())
  })
})
