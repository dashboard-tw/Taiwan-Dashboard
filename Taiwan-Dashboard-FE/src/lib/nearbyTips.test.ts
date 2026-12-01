// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import type { Nearby } from '../api/client'
import { nearbyTips } from './nearbyTips'

const base: Nearby = {
  town: { geocode: '63000050', county_code: '63000', county: '臺北市', name: '中正區' },
  forecast: [],
  weather: null,
  rain: null,
  aqi: null,
  flood: { sensors: 0, flooded: [] },
  shelters: [],
  ltc: [],
  aed: [],
  outages: [],
  health: [],
  uv: null,
  warnings: [],
  events: [],
}

describe('nearbyTips', () => {
  it('has nothing to say on a calm day', () => {
    expect(nearbyTips(base)).toEqual([])
  })

  it('puts warnings first and keeps official levels', () => {
    const tips = nearbyTips({
      ...base,
      warnings: ['陸上強風特報'],
      forecast: [
        {
          starts_at: '2026-12-02T06:00:00+08:00',
          ends_at: '2026-12-02T09:00:00+08:00',
          weather: '陣雨',
          temp_c: 18,
          rain_chance_pct: 70,
        },
      ],
      health: [{ kind: 'cold', level: '警戒', index: 10 }],
      aqi: {
        site: '萬華',
        distance_m: 900,
        observed_at: '2026-12-02T03:00:00+08:00',
        aqi: 120,
        status: '對敏感族群不健康',
        pm25_ug_m3: 40,
      },
      uv: { site: '臺北', distance_m: 600, observed_at: '2026-12-02T12:00:00+08:00', uvi: 9 },
    })
    expect(tips[0]?.title).toBe('陸上強風特報')
    expect(tips.map((t) => t.icon)).toEqual(
      expect.arrayContaining(['umbrella', 'ac_unit', 'masks', 'wb_sunny']),
    )
  })
})
