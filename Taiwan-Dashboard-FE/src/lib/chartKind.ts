// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export function chartKind(type: string | undefined): 'bar' | 'donut' | 'line' | 'map' {
  switch (type) {
    case 'CountyMapChart':
    case 'ImageChart':
      return 'map'
    case 'DonutChart':
    case 'GaugeChart':
    case 'WaffleChart':
    case 'TreemapChart':
    case 'IconPercentChart':
    case 'PolarAreaChart':
    case 'RadarChart':
    case 'SunburstChart':
      return 'donut'
    case 'TimelineSeparateChart':
    case 'TimelineStackedChart':
    case 'SmallMultiplesChart':
    case 'RankChangeChart':
    case 'ColumnLineChart':
    case 'QuartileChart':
    case 'SankeyChart':
      return 'line'
    default:
      return 'bar'
  }
}
