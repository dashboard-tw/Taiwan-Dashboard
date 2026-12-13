// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export type SkeletonKind =
  | 'map'
  | 'image'
  | 'hbar'
  | 'column'
  | 'line'
  | 'area'
  | 'donut'
  | 'gauge'
  | 'radar'
  | 'treemap'
  | 'heatmap'
  | 'calendar'
  | 'tanks'
  | 'waffle'
  | 'icons'
  | 'multiples'
  | 'number'
  | 'list'
  | 'sankey'

const KINDS: Record<string, SkeletonKind> = {
  CountyMapChart: 'map',
  ImageChart: 'image',
  BarChart: 'hbar',
  BarChartWithGoal: 'hbar',
  ChangeChart: 'hbar',
  ThresholdChart: 'hbar',
  BarPercentChart: 'hbar',
  QuartileChart: 'hbar',
  ColumnChart: 'column',
  NegativeColumnChart: 'column',
  WaterTankChart: 'tanks',
  TimelineSeparateChart: 'line',
  ColumnLineChart: 'line',
  RankChangeChart: 'line',
  TimelineStackedChart: 'area',
  DonutChart: 'donut',
  SunburstChart: 'donut',
  PolarAreaChart: 'donut',
  GaugeChart: 'gauge',
  RadarChart: 'radar',
  TreemapChart: 'treemap',
  HeatmapChart: 'heatmap',
  CalendarChart: 'calendar',
  BubbleChart: 'heatmap',
  IndicatorChart: 'heatmap',
  WaffleChart: 'waffle',
  IconPercentChart: 'icons',
  SmallMultiplesChart: 'multiples',
  NumberChart: 'number',
  ListChart: 'list',
  CandidateChart: 'list',
  LiveBoardChart: 'list',
  SankeyChart: 'sankey',
  SatelliteCountChart: 'number',
  SatelliteSkyChart: 'map',
  SatellitePassChart: 'list',
}

export function chartKind(type: string | undefined): SkeletonKind {
  return KINDS[type ?? ''] ?? 'hbar'
}
