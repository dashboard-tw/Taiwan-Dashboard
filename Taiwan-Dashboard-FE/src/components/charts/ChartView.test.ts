// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { ComponentInfo, DataMeta } from '../../api/types'
import ChartView from './ChartView.vue'

vi.mock('../../api/client', () => ({
  getCountiesGeo: () => new Promise(() => {}), // 地圖的縣市界線不用真的載入
}))

const component = {
  slug: 'x',
  name: '測試',
  topic: 'aqi',
  chart_types: [],
  decimals: 0,
  unit: '',
  colors: [],
  scopes: ['national'],
} as unknown as ComponentInfo

const byCounty = (v: number) => [
  { county_code: '63000', data: v },
  { county_code: '64000', data: v + 1 },
]
const twoD = (v: number) => [
  {
    data: [
      { x: '甲', y: v },
      { x: '乙', y: v + 1 },
    ],
  },
]
const threeD = (v: number) => [
  { name: '甲', data: [v, v + 1, null] },
  { name: '乙', data: [v + 2, v + 3, v + 4] },
]
const time = (days: number) => [
  {
    name: '數值',
    data: Array.from({ length: days }, (_, i) => ({
      x: new Date(Date.UTC(2026, 10, 1 + i)).toISOString(),
      y: i,
    })),
  },
]

const time2 = (days: number) => [
  ...time(days),
  { name: '第二', data: time(days)[0]!.data.map((p) => ({ ...p, y: p.y + 1 })) },
]

const cases: [string, string, (n: number) => unknown][] = [
  ['CountyMapChart', 'by_county', byCounty],
  ['BarChart', 'by_county', byCounty],
  ['BarChart', 'two_d', twoD],
  ['ColumnChart', 'two_d', twoD],
  ['DonutChart', 'two_d', twoD],
  ['TreemapChart', 'two_d', twoD],
  ['NumberChart', 'two_d', twoD],
  ['ListChart', 'two_d', twoD],
  ['GaugeChart', 'two_d', twoD],
  ['HeatmapChart', 'three_d', threeD],
  ['CalendarChart', 'time', time],
  ['WaterTankChart', 'two_d', twoD],
  ['ChangeChart', 'two_d', twoD],
  ['WaffleChart', 'two_d', twoD],
  ['RankChangeChart', 'three_d', threeD],
  ['SmallMultiplesChart', 'time', time],
  ['ThresholdChart', 'two_d', twoD],
  ['TimelineSeparateChart', 'time', time],
  ['TimelineStackedChart', 'time', time],
  ['IconPercentChart', 'time', time2],
  ['IconPercentChart', 'two_d', twoD],
  ['BarPercentChart', 'three_d', threeD],
  ['ColumnLineChart', 'time', time2],
  ['RadarChart', 'two_d', twoD],
  ['RadarChart', 'three_d', threeD],
  ['NegativeColumnChart', 'two_d', twoD],
  ['BarChartWithGoal', 'by_county', byCounty],
  ['PolarAreaChart', 'two_d', twoD],
  ['IndicatorChart', 'by_county', byCounty],
  ['QuartileChart', 'by_county', byCounty],
  ['BubbleChart', 'three_d', threeD],
  ['SunburstChart', 'three_d', threeD],
  ['SankeyChart', 'three_d', threeD],
]

describe('ChartView', () => {
  it.each(cases)('draws and updates %s with %s data without errors', async (type, shape, make) => {
    const errors: unknown[] = []
    const w = mount(ChartView, {
      props: {
        type,
        data: make(3),
        meta: {
          data_shape: shape,
          sources: [],
          observed_at: null,
          categories: ['一月', '二月', '三月'],
        } as unknown as DataMeta,
        component,
        counties: [],
      },
      global: {
        stubs: { ApexChart: true, CountyMap: true },
        config: {
          errorHandler: (e) => errors.push(e),
          warnHandler: (msg) => errors.push(msg),
        },
      },
    })
    await w.setProps({ data: make(4) })
    await w.setProps({ type: type === 'BarChart' ? 'ColumnChart' : 'BarChart' })
    expect(errors).toEqual([])
  })

  it('adds the change from extra to number labels', () => {
    const w = mount(ChartView, {
      props: {
        type: 'NumberChart',
        data: [
          {
            data: [
              { x: '布蘭特', y: 84.04, extra: { previous: 90.16, change: -6.12 } },
              { x: '西德州', y: 71.25, extra: { change: 1.25 } },
              { x: '杜拜', y: 80, extra: { change: 0 } },
              { x: '油價', y: 31.2, extra: { previous: 30.9 } },
            ],
          },
        ],
        meta: { data_shape: 'two_d', sources: [], observed_at: null } as unknown as DataMeta,
        component: { ...component, decimals: 2 },
        counties: [],
      },
      global: { stubs: { ApexChart: true, CountyMap: true } },
    })
    expect(w.findAll('.number-label').map((l) => l.text())).toEqual([
      '布蘭特 跌 6.12',
      '西德州 漲 1.25',
      '杜拜 持平',
      '油價',
    ])
  })
})
