<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { ApexOptions } from 'apexcharts'
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { getCountiesGeo, type CountyCollection } from '../../api/client'
import type {
  ByCountyItem,
  ComponentInfo,
  County,
  DataMeta,
  NamedValues,
  Series,
} from '../../api/types'
import { formatAxisTime, formatNumber, formatObserved } from '../../lib/format'
import {
  POWER_COLORS,
  SERIES_COLORS,
  SERIES_COLORS_DARK,
  STATUS_LEVELS,
  autoLevels,
  levelIn,
  levelsFor,
  waterLevel,
  type Level,
} from '../../lib/levels'
import { resolvedTheme } from '../../theme'
import AnimatedNumber from './AnimatedNumber.vue'
import ApexChart from './ApexChart.vue'
import ChartSkeleton from '../skeleton/ChartSkeleton.vue'
import CountyMap from './CountyMap.vue'
import ImageFrames from './ImageFrames.vue'
import CandidateList from './CandidateList.vue'
import LiveBoard from './LiveBoard.vue'
import HeatGrid from './HeatGrid.vue'
import CalendarGrid from './CalendarGrid.vue'
import WaterTanks from './WaterTanks.vue'
import WaffleGrid from './WaffleGrid.vue'
import RankChange from './RankChange.vue'
import IconPercent from './IconPercent.vue'
import IndicatorGrid from './IndicatorGrid.vue'
import QuartileBox from './QuartileBox.vue'
import BubbleGrid from './BubbleGrid.vue'
import SunburstRings from './SunburstRings.vue'
import SankeyFlow from './SankeyFlow.vue'
import SmallMultiples from './SmallMultiples.vue'
import ThresholdBars from './ThresholdBars.vue'

const props = defineProps<{
  type: string
  data: unknown
  meta: DataMeta
  component: ComponentInfo
  counties: County[]
  height?: number | string
  selectedCounty?: string | null
  pending?: boolean
  paused?: boolean
}>()

const emit = defineEmits<{ selectCounty: [code: string] }>()

const shape = computed(() => props.meta.data_shape)
const decimals = computed(() => props.component.decimals)
const unit = computed(() => props.component.unit)
const countyName = computed(() => new Map(props.counties.map((c) => [c.code, c.name])))

const fmt = (v: number | null) =>
  `${formatNumber(v, decimals.value)}${unit.value ? ` ${unit.value}` : ''}`

const flat = computed<{ labels: string[]; values: (number | null)[] }>(() => {
  if (shape.value === 'by_county') {
    const items = [...(props.data as ByCountyItem[])].sort(
      (a, b) => (b.data ?? -1) - (a.data ?? -1),
    )
    return {
      labels: items.map((i) => countyName.value.get(i.county_code) ?? i.county_code),
      values: items.map((i) => i.data),
    }
  }
  if (shape.value === 'three_d' || shape.value === 'percent') {
    const r = (props.data as NamedValues[])[0]
    return { labels: props.meta.categories ?? [], values: r?.data ?? [] }
  }
  const s = (props.data as Series[])[0]
  return { labels: s?.data.map((p) => p.x) ?? [], values: s?.data.map((p) => p.y) ?? [] }
})

const levels = computed(
  () =>
    levelsFor(props.component.slug, props.component.topic, props.component.unit) ??
    (shape.value === 'by_county' && props.component.chart_types.includes('CountyMapChart')
      ? autoLevels(flat.value.values, props.component.unit)
      : null),
)
const levelOf = computed<((v: number) => Level) | null>(() => {
  const ls = levels.value
  return ls ? (v: number) => levelIn(ls, v) : null
})

const isChange = computed(() => props.type === 'ChangeChart')
const UP = '#dc2626'
const DOWN = '#16a34a'

function pointColors(labels: string[], values: (number | null)[], categorical = false): string[] {
  if (isChange.value) {
    const [up, down] = props.component.colors.length === 2 ? props.component.colors : [UP, DOWN]
    return values.map((v) => ((v ?? 0) > 0 ? up! : (v ?? 0) < 0 ? down! : '#a8a29e'))
  }
  const status = STATUS_LEVELS[props.component.slug]
  if (status) return labels.map((l) => status.find((x) => x.label === l)?.color ?? '#a8a29e')
  const lv = levelOf.value
  if (lv)
    return values.map((v) =>
      v === null
        ? '#a8a29e'
        : lv(v).color.startsWith('var(')
          ? resolveVar(lv(v).color)
          : lv(v).color,
    )
  if (props.component.topic === 'power')
    return labels.map((l, i) => POWER_COLORS[l] ?? SERIES_COLORS[i % SERIES_COLORS.length]!)
  if (props.component.colors.length)
    return labels.map((_, i) => props.component.colors[i % props.component.colors.length]!)
  const palette = resolvedTheme.value === 'dark' ? SERIES_COLORS_DARK : SERIES_COLORS
  if (categorical) return labels.map((_, i) => palette[i % palette.length]!)
  return labels.map(() => palette[1]!)
}

function luminance(hex: string): number {
  const m = /^#([0-9a-f]{6})$/i.exec(hex)
  if (!m) return 0.2
  const c = [0, 2, 4].map((i) => {
    const x = parseInt(m[1]!.slice(i, i + 2), 16) / 255
    return x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * c[0]! + 0.7152 * c[1]! + 0.0722 * c[2]!
}

function textOn(hex: string): string {
  const l = luminance(hex)
  return (l + 0.05) / 0.0623 >= 1.05 / (l + 0.05) ? '#1c1917' : '#ffffff'
}

function resolveVar(v: string): string {
  const name = v.slice(4, -1)
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim() || '#3b82f6'
}

const barOptions = computed<ApexOptions>(() => {
  const { labels, values } = flat.value
  const colors = pointColors(labels, values, shape.value !== 'by_county' && labels.length <= 12)
  return {
    chart: { type: 'bar' },
    plotOptions: {
      bar: {
        horizontal: true,
        distributed: true,
        borderRadius: 3,
        barHeight: '70%',
        dataLabels: { position: 'top' },
      },
    },
    colors,
    legend: { show: false },
    dataLabels: {
      enabled: true,
      avoidOverlap: false,
      formatter: (v: number) =>
        `${isChange.value && v > 0 ? '+' : ''}${formatNumber(v, decimals.value)}${isChange.value && (unit.value === '%' || unit.value === '‰') ? unit.value : ''}`,
      style: { colors: [resolvedTheme.value === 'dark' ? '#f5f5f4' : '#1c1917'], fontWeight: 500 },
      offsetX: Math.max(
        26,
        ...values.map(
          (v) =>
            (formatNumber(v ?? 0, decimals.value).length + (isChange.value ? 2 : 0)) * 3.6 + 10,
        ),
      ),
    },
    xaxis: {
      categories: labels,
      ...barRange(values, labelRoom(values)),
      ...(values.some((v) => Math.abs(v ?? 0) >= 1e5) ? { tickAmount: 4 } : {}),
      axisBorder: { show: false },
      axisTicks: { show: false },
      labels: {
        show: values.some((v) => (v ?? 0) < 0),
        formatter: (v: string) => axisNumber(Number(v), axisDecimals(values), isBig(values)),
      },
    },
    yaxis: { labels: { maxWidth: labels.some((l) => l.length > 7) ? 150 : 110 } },
    tooltip: { y: { formatter: (v: number) => fmt(v) } },
    grid: { show: false, padding: { right: 12 } },
  }
})

function axisDecimals(values: (number | null)[]): number {
  const span = Math.max(0, ...values.map((v) => Math.abs(v ?? 0)))
  return span > 0 && span < 5 ? Math.min(decimals.value, 1) : 0
}

function labelRoom(values: (number | null)[]): number {
  const len =
    Math.max(0, ...values.map((v) => formatNumber(v ?? 0, decimals.value).length)) +
    (isChange.value ? 2 : 0)
  return Math.max(1.15, 1 + len * 0.06)
}

function axisNumber(v: number, digits: number, big = Math.abs(v) >= 1e5): string {
  const a = Math.abs(v)
  if (big && a >= 1e8) return `${formatNumber(v / 1e8, a % 1e8 ? 1 : 0)} 億`
  if (big && a > 0) return `${formatNumber(v / 1e4, (v / 1e4) % 1 ? 1 : 0)} 萬`
  const r = Number(v.toFixed(digits))
  return formatNumber(r === 0 ? 0 : r, Number.isInteger(r) ? 0 : digits)
}

function isBig(values: (number | null)[]): boolean {
  return values.some((v) => Math.abs(v ?? 0) >= 1e5)
}

function barRange(values: (number | null)[], room = 1.15): { min?: number; max?: number } {
  const nums = values.filter((v): v is number => v !== null)
  const hi = Math.max(0, ...nums) * room
  const lo = Math.min(0, ...nums) * 1.15
  if (lo === 0 && hi === 0) return { min: 0, max: unit.value === '%' ? 100 : 10 }
  if (lo === 0) return { min: 0, max: niceMax(hi) }
  const step = 10 ** Math.floor(Math.log10(Math.max(hi, -lo)))
  return { min: Math.floor(lo / step) * step, max: Math.ceil(hi / step) * step }
}

function niceMax(v: number): number | undefined {
  if (v <= 0) return undefined
  const step = 10 ** Math.floor(Math.log10(v))
  const nice = [1, 1.2, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10].find((m) => m * step >= v) ?? 10
  return nice * step
}

const barSeries = computed(() => [{ name: props.component.name, data: flat.value.values }])

const columnOptions = computed<ApexOptions>(() => {
  const { labels, values } = flat.value
  return {
    chart: { type: 'bar' },
    plotOptions: {
      bar: {
        horizontal: false,
        distributed: true,
        borderRadius: 5,
        borderRadiusApplication: 'end',
        columnWidth: '60%',
        dataLabels: { position: 'top' },
      },
    },
    colors: pointColors(labels, values),
    legend: { show: false },
    dataLabels: {
      enabled: labels.length <= 8,
      avoidOverlap: false,
      formatter: (v: number) => formatNumber(v, decimals.value),
      style: { colors: [resolvedTheme.value === 'dark' ? '#f5f5f4' : '#1c1917'], fontWeight: 500 },
      offsetY: -20,
    },
    xaxis: {
      categories: labels,
      axisTicks: { show: false },
      labels: { rotate: -45, hideOverlappingLabels: false, trim: true },
    },
    grid: { show: false },
    yaxis: {
      ...barRange(values),
      labels: { formatter: (v: number) => axisNumber(v, axisDecimals(values), isBig(values)) },
    },
    tooltip: { y: { formatter: (v: number) => fmt(v) } },
  }
})

const treemapOptions = computed<ApexOptions>(() => {
  const { labels, values } = flat.value
  return {
    chart: { type: 'treemap' },
    colors: pointColors(labels, values, true),
    legend: { show: false },
    plotOptions: {
      treemap: { distributed: true, enableShades: false },
    },
    dataLabels: {
      enabled: true,
      style: {
        fontSize: '12px',
        fontWeight: 500,
        colors: pointColors(labels, values, true).map(textOn),
      },
      dropShadow: { enabled: false },
      formatter: (text, opts) => {
        const v = Number((opts as { value?: number } | undefined)?.value ?? 0)
        const total = values.reduce<number>((a, b) => a + Math.max(0, b ?? 0), 0)
        if (!total || v / total < 0.08) return ''
        const name = String(text)
        return [name.length > 7 ? `${name.slice(0, 6)}…` : name, formatNumber(v, decimals.value)]
      },
    },
    tooltip: { y: { formatter: (v: number) => fmt(v) } },
  }
})

const summable = computed(
  () =>
    /^(件|人|人次|次|家|所|座|隻|例|起|處|戶|輛|個|張|筆|元|萬元|億元|公噸|噸)$/.test(unit.value) &&
    !/率|平均|指數|倍|比例|密度|每/.test(props.component.name),
)
function totalText(values: (number | null | undefined)[]): string {
  const sum = values.reduce<number>((a, b) => a + (b ?? 0), 0)
  return `${formatNumber(sum, decimals.value)}${unit.value ? ` ${unit.value}` : ''}`
}
const treemapTotal = computed(() => (summable.value ? totalText(flat.value.values) : ''))

const treemapSeries = computed(() => [
  {
    data: flat.value.labels
      .map((x, i) => ({ x, y: flat.value.values[i] ?? 0 }))
      .filter((p) => p.y > 0),
  },
])

const gaugeItems = computed(() =>
  flat.value.labels.slice(0, 6).map((label, i) => ({ label, value: flat.value.values[i] ?? null })),
)
const gaugeOptions = computed<ApexOptions>(() => {
  const items = gaugeItems.value
  const colors = pointColors(
    items.map((i) => i.label),
    items.map((i) => i.value),
    true,
  )
  const dark = resolvedTheme.value === 'dark'
  return {
    chart: { type: 'radialBar' },
    labels: items.map((i) => i.label),
    colors,
    legend: { show: false },
    plotOptions: {
      radialBar: {
        hollow: { size: items.length > 3 ? '28%' : '45%' },
        track: { background: dark ? '#3a3c3f' : '#e6e8eb', margin: 4 },
        dataLabels: {
          name: { fontSize: '0.8125rem' },
          value: { fontSize: '1.25rem', formatter: (v: number) => fmt(v) },
          total:
            items.length > 1
              ? {
                  show: true,
                  label: '平均',
                  formatter: () => {
                    const vs = items.map((i) => i.value).filter((v): v is number => v !== null)
                    return vs.length ? fmt(vs.reduce((a, b) => a + b, 0) / vs.length) : '—'
                  },
                }
              : undefined,
        },
      },
    },
    tooltip: { enabled: false },
  }
})
const gaugeSeries = computed(() =>
  gaugeItems.value.map((i) => Math.max(0, Math.min(100, i.value ?? 0))),
)
const gaugeLegend = computed(() => {
  const colors = (gaugeOptions.value.colors ?? []) as string[]
  return gaugeItems.value.map((it, i) => ({ ...it, color: colors[i] ?? '#a8a29e' }))
})

const heatRows = computed(() => (shape.value === 'three_d' ? (props.data as NamedValues[]) : []))
const heatCategories = computed(() => props.meta.categories ?? [])
const heatColor = computed(() => props.component.colors[0] ?? SERIES_COLORS[1]!)
const calendarPoints = computed(() =>
  shape.value === 'time'
    ? ((props.data as Series[])[0]?.data.map((p) => ({ date: p.x, value: p.y })) ?? [])
    : [],
)
const tankItems = computed(() =>
  flat.value.labels.map((label, i) => ({ label, value: flat.value.values[i] ?? null })),
)

const listItems = computed(() =>
  flat.value.labels.map((text, i) => {
    const [title = '', ...rest] = text.split('\n')
    return { title, detail: rest.join('\n').trim(), value: flat.value.values[i] ?? null }
  }),
)

const numberTiles = computed(() =>
  flat.value.labels.slice(0, 8).map((label, i) => ({ label, value: flat.value.values[i] ?? null })),
)

const donutOptions = computed<ApexOptions>(() => {
  const { labels, values } = flat.value
  const colors = pointColors(labels, values, true)
  return {
    chart: { type: 'donut' },
    labels,
    colors,
    legend: { show: false },
    stroke: { width: 3, colors: [resolveVar('var(--surface)')] },
    dataLabels: {
      formatter: (v: number) => `${v.toFixed(1)}%`,
      style: { colors: colors.map(textOn) },
      dropShadow: { enabled: false },
    },
    tooltip: { y: { formatter: (v: number) => fmt(v) } },
    plotOptions: {
      pie: {
        dataLabels: { minAngleToShowLabel: 18, offset: 0 },
        donut: {
          size: '74%',
          labels: {
            show: true,
            name: { fontSize: '0.8125rem', offsetY: -4 },
            value: { fontSize: '0.95rem', offsetY: 4 },
            total: {
              show: true,
              label: '總合',
              formatter: () => fmt(values.reduce<number>((a, b) => a + (b ?? 0), 0)),
            },
          },
        },
      },
    },
  }
})

const donutSeries = computed(() => flat.value.values.map((v) => v ?? 0))
const donutLegend = computed(() => {
  const { labels } = flat.value
  const colors = (donutOptions.value.colors ?? []) as string[]
  return labels.map((label, i) => ({ label, color: colors[i] ?? '#a8a29e' }))
})

const timeSeries = computed(() =>
  (props.data as Series[]).map((s) => ({
    name: s.name ?? props.component.name,
    data: s.data.map((p) => ({ x: new Date(p.x).getTime(), y: p.y })),
  })),
)

function pointsApart(days: number): boolean {
  const xs = timeSeries.value[0]?.data.map((p) => p.x) ?? []
  if (xs.length < 2) return false
  return xs.slice(1).every((x, i) => x - xs[i]! >= days * 24 * 3600 * 1000)
}

const seriesPalette = computed(() =>
  resolvedTheme.value === 'dark' ? SERIES_COLORS_DARK : SERIES_COLORS,
)

const timeStep = computed(
  () => props.meta.step ?? (pointsApart(360) ? 'year' : pointsApart(27) ? 'month' : 'day'),
)

const iconData = computed(() => {
  const palette = seriesPalette.value
  const colors: [string, string] = [palette[0]!, palette[1]!]
  if (shape.value === 'time') {
    const [a, b] = timeSeries.value
    if (!a || !b) return null
    const periods = a.data
      .map((p, i) => ({ x: p.x, a: p.y ?? 0, b: b.data[i]?.y ?? 0 }))
      .slice(-5)
      .reverse()
      .map((p) => ({
        label: formatAxisTime(new Date(p.x).toISOString(), timeStep.value),
        a: p.a,
        b: p.b,
      }))
    return { names: [a.name, b.name] as [string, string], colors, periods }
  }
  const { labels, values } = flat.value
  if (labels.length < 2) return null
  return {
    names: [labels[0]!, labels[1]!] as [string, string],
    colors,
    periods: [{ label: '', a: values[0] ?? 0, b: values[1] ?? 0 }],
  }
})

const percentOptions = computed<ApexOptions>(() => {
  const cats = heatCategories.value
  return {
    chart: { type: 'bar', stacked: true, stackType: '100%' },
    plotOptions: { bar: { horizontal: true, barHeight: '70%', borderRadius: 2 } },
    colors: cats.map((_, i) => seriesPalette.value[i % seriesPalette.value.length]!),
    stroke: { width: 1, colors: [resolveVar('var(--surface)')] },
    dataLabels: { enabled: false },
    legend: { show: true, position: 'top', horizontalAlign: 'left' },
    grid: { show: false },
    xaxis: {
      categories: heatRows.value.map((r) => r.name),
      axisBorder: { show: false },
      axisTicks: { show: false },
      labels: { formatter: (v: string) => `${v}%` },
    },
    tooltip: { y: { formatter: (v: number) => fmt(v) } },
  }
})
const percentSeries = computed(() =>
  heatCategories.value.map((name, j) => ({
    name,
    data: heatRows.value.map((r) => r.data[j] ?? 0),
  })),
)

const columnLineSeries = computed(() =>
  timeSeries.value.slice(0, 2).map((s, i) => ({ ...s, type: i === 0 ? 'column' : 'line' })),
)
const columnLineOptions = computed<ApexOptions>(() => {
  const base = timeOptions.value
  const palette = seriesPalette.value
  return {
    ...base,
    chart: { type: 'line', stacked: false },
    colors: [palette[1]!, palette[2]!],
    stroke: { width: [0, 2], curve: 'straight' },
    fill: { opacity: [0.9, 1] },
    markers: { size: [0, 3], strokeWidth: 0 },
    plotOptions: { bar: { columnWidth: '60%', borderRadius: 2 } },
    legend: { show: true, position: 'bottom' },
    grid: { show: false },
  }
})

const radarData = computed(() => {
  if (shape.value === 'three_d')
    return {
      labels: heatCategories.value,
      series: heatRows.value.map((r) => ({ name: r.name, data: r.data.map((v) => v ?? 0) })),
    }
  const { labels, values } = flat.value
  return { labels, series: [{ name: props.component.name, data: values.map((v) => v ?? 0) }] }
})
const radarOptions = computed<ApexOptions>(() => {
  const all = radarData.value.series.flatMap((s) => s.data)
  const lo = Math.min(0, ...all)
  const muted = resolveVar('var(--text-secondary)')
  return {
    chart: { type: 'radar' },
    labels: radarData.value.labels,
    colors: radarData.value.series.map(
      (_, i) => seriesPalette.value[(i + 1) % seriesPalette.value.length]!,
    ),
    stroke: { width: 2 },
    fill: { opacity: 0.25 },
    markers: { size: 3, strokeWidth: 0 },
    dataLabels: { enabled: false },
    legend: { show: radarData.value.series.length > 1, position: 'bottom' },
    yaxis: { show: false, min: lo, max: niceMax(Math.max(...all, 0)) },
    plotOptions: {
      radar: {
        polygons: {
          strokeColors: resolveVar('var(--border)'),
          connectorColors: resolveVar('var(--border)'),
          fill: { colors: ['transparent'] },
        },
      },
    },
    xaxis: { labels: { style: { colors: radarData.value.labels.map(() => muted) } } },
    tooltip: { y: { formatter: (v: number) => fmt(v) } },
  }
})

const negColumnOptions = computed<ApexOptions>(() => {
  const base = columnOptions.value
  const { values } = flat.value
  const up = seriesPalette.value[0]!
  const down = seriesPalette.value[2]!
  return {
    ...base,
    colors: values.map((v) => ((v ?? 0) >= 0 ? up : down)),
    dataLabels: {
      ...base.dataLabels,
      enabled: values.length <= 12,
      formatter: (v: number) => `${v > 0 ? '+' : ''}${formatNumber(v, decimals.value)}`,
    },
    yaxis: {
      ...barRange(values),
      labels: { formatter: (v: number) => axisNumber(v, axisDecimals(values), isBig(values)) },
    },
    xaxis: {
      ...base.xaxis,
      labels: {
        rotate: values.length > 8 ? -90 : -45,
        rotateAlways: values.length > 8,
        hideOverlappingLabels: false,
        trim: false,
        style: { fontSize: values.length > 12 ? '10px' : '11px' },
      },
    },
    annotations: { yaxis: [{ y: 0, borderColor: resolveVar('var(--text-secondary)') }] },
  }
})

const goalAverage = computed(() => {
  const nums = flat.value.values.filter((v): v is number => v !== null)
  return nums.length ? nums.reduce((a, b) => a + b, 0) / nums.length : 0
})
const goalSeries = computed(() => [
  {
    name: props.component.name,
    data: flat.value.labels.map((x, i) => ({
      x,
      y: flat.value.values[i] ?? 0,
      goals: [
        {
          name: '縣市平均',
          value: goalAverage.value,
          strokeWidth: 3,
          strokeHeight: 16,
          strokeColor: resolveVar('var(--text-primary)'),
        },
      ],
    })),
  },
])
const goalOptions = computed<ApexOptions>(() => {
  const base = barOptions.value
  return {
    ...base,
    colors: [seriesPalette.value[1]!],
    plotOptions: { bar: { ...base.plotOptions?.bar, distributed: false } },
    legend: {
      show: true,
      position: 'top',
      horizontalAlign: 'left',
      showForSingleSeries: true,
      customLegendItems: [props.component.name, `縣市平均 ${fmt(goalAverage.value)}`],
      markers: { fillColors: [seriesPalette.value[1]!, resolveVar('var(--text-primary)')] },
    },
  }
})

const polarOptions = computed<ApexOptions>(() => {
  const { labels, values } = flat.value
  return {
    chart: { type: 'polarArea' },
    labels,
    colors: pointColors(labels, values, true),
    stroke: { width: 2, colors: [resolveVar('var(--surface)')] },
    fill: { opacity: 0.9 },
    legend: { show: true, position: 'bottom' },
    yaxis: { show: false },
    dataLabels: { enabled: false },
    plotOptions: {
      polarArea: {
        rings: { strokeWidth: 1, strokeColor: resolveVar('var(--border)') },
        spokes: { strokeWidth: 0 },
      },
    },
    tooltip: { y: { formatter: (v: number) => fmt(v) } },
  }
})

const pointItems = computed(() =>
  flat.value.labels.map((label, i) => ({ label, value: flat.value.values[i] ?? null })),
)

const timeOptions = computed<ApexOptions>(() => {
  const names = timeSeries.value.map((s) => s.name)
  const colors =
    props.component.topic === 'power'
      ? names.map((n, i) => POWER_COLORS[n] ?? SERIES_COLORS[i % SERIES_COLORS.length]!)
      : names.map((_, i) => seriesPalette.value[i % seriesPalette.value.length]!)
  const step = timeStep.value
  const stacked = props.type === 'TimelineStackedChart'
  return {
    chart: { type: stacked ? 'area' : 'line', stacked },
    colors,
    stroke: { width: stacked ? 1 : 2, curve: 'straight' },
    fill: stacked ? { type: 'solid', opacity: 0.8 } : undefined,
    markers: {
      size: (timeSeries.value[0]?.data.length ?? 0) <= (stacked ? 1 : 24) ? 3 : 0,
      strokeWidth: 0,
      hover: { size: 5 },
    },
    legend: { show: names.length > 1, position: 'bottom' },
    dataLabels: { enabled: false },
    xaxis: {
      type: 'datetime',
      ...(step === 'month' || step === 'year'
        ? { tickAmount: Math.max(1, Math.min(6, (timeSeries.value[0]?.data.length ?? 2) - 1)) }
        : {}),
      labels: {
        datetimeUTC: false,
        formatter: (_: string, ts?: number) =>
          ts ? formatAxisTime(new Date(ts).toISOString(), step) : '',
      },
    },
    yaxis: {
      labels: {
        formatter: (v: number) =>
          axisNumber(
            v,
            decimals.value,
            isBig(timeSeries.value.flatMap((s) => s.data.map((p) => p.y))),
          ),
      },
    },
    tooltip: {
      x: {
        formatter: (ts: number) =>
          step === 'month' || step === 'year'
            ? formatAxisTime(new Date(ts).toISOString(), step)
            : new Date(ts).toLocaleString('zh-TW', { timeZone: 'Asia/Taipei', hour12: false }),
      },
      y: { formatter: (v: number) => fmt(v) },
    },
  }
})

const geo = shallowRef<CountyCollection | null>(null)
const geoError = ref(false)
let geoRetry: ReturnType<typeof setTimeout> | undefined
async function loadGeo() {
  clearTimeout(geoRetry)
  if (props.type !== 'CountyMapChart' || geo.value) return
  try {
    geo.value = await getCountiesGeo()
    geoError.value = false
  } catch {
    geoError.value = true
    geoRetry = setTimeout(loadGeo, 15_000)
  }
}
watch(() => props.type, loadGeo, { immediate: true })
function retryGeoSoon() {
  if (geoError.value && document.visibilityState === 'visible') void loadGeo()
}
if (typeof window !== 'undefined') {
  window.addEventListener('online', retryGeoSoon)
  document.addEventListener('visibilitychange', retryGeoSoon)
}
onBeforeUnmount(() => {
  clearTimeout(geoRetry)
  window.removeEventListener('online', retryGeoSoon)
  document.removeEventListener('visibilitychange', retryGeoSoon)
})

const mapValues = computed(() => {
  const m = new Map<string, number>()
  if (shape.value === 'by_county')
    for (const i of props.data as ByCountyItem[]) if (i.data !== null) m.set(i.county_code, i.data)
  return m
})

const outerHeight = computed(() =>
  props.type === 'LiveBoardChart'
    ? 'auto'
    : typeof props.height === 'number'
      ? `${props.height}px`
      : (props.height ?? '100%'),
)
const root = ref<HTMLDivElement | null>(null)
const boxHeight = ref(0)
const measured = ref(false)
let resize: ResizeObserver | null = null
onMounted(() => {
  if (!root.value || typeof ResizeObserver === 'undefined') {
    measured.value = true
    return
  }
  resize = new ResizeObserver(([e]) => {
    boxHeight.value = e?.contentRect.height ?? 0
    measured.value = true
  })
  resize.observe(root.value)
})
onBeforeUnmount(() => resize?.disconnect())

const inView = ref(typeof IntersectionObserver === 'undefined')
let viewObserver: IntersectionObserver | null = null
onMounted(() => {
  if (inView.value || !root.value) return
  viewObserver = new IntersectionObserver(
    (entries) => {
      if (!entries.some((e) => e.isIntersecting)) return
      viewObserver?.disconnect()
      viewObserver = null
      const idle = window.requestIdleCallback ?? ((cb: () => void) => setTimeout(cb, 1))
      idle(() => (inView.value = true), { timeout: 600 })
    },
    { rootMargin: '400px 0px' },
  )
  viewObserver.observe(root.value)
})
onBeforeUnmount(() => viewObserver?.disconnect())
const skeletonKind = computed<'bar' | 'donut' | 'line' | 'map' | null>(() => {
  const t = resolved.value
  if (t === 'map' || t === 'donut') return t
  if (t === 'gauge' || t === 'waffle') return 'donut'
  if (t === 'heatmap' || t === 'calendar' || t === 'tanks' || t === 'threshold') return 'bar'
  if (t === 'rank' || t === 'multiples') return 'line'
  if (t === 'bar' || t === 'column' || t === 'treemap' || t === 'percentbar') return 'bar'
  if (t === 'icons' || t === 'polar' || t === 'radar' || t === 'sunburst') return 'donut'
  if (t === 'negcolumn' || t === 'goalbar' || t === 'indicator' || t === 'bubble') return 'bar'
  if (t === 'quartile' || t === 'sankey') return 'line'
  if (t === 'number' || t === 'list' || t === 'image') return null
  return 'line'
})
const barRows = computed(() =>
  resolved.value === 'bar' || resolved.value === 'goalbar'
    ? flat.value.labels.length
    : resolved.value === 'percentbar'
      ? heatRows.value.length
      : 0,
)
const barScroll = computed(() => {
  if (!barRows.value) return false
  const rem = parseFloat(getComputedStyle(document.documentElement).fontSize) || 16
  const need = (barRows.value * 1.75 + 4) * rem
  return boxHeight.value > 0 && need > boxHeight.value + 1
})
const innerHeight = computed(() => (barScroll.value ? `${barRows.value * 1.75 + 4}rem` : '100%'))

const MAX_SUMMARY = new Set(['quake-max-intensity-by-county'])
const mapSummaryLabel = computed(() => (MAX_SUMMARY.has(props.component.slug) ? '最大' : '平均'))
const mapAverage = computed(() => {
  const vs = [...mapValues.value.values()]
  if (!vs.length) return null
  if (MAX_SUMMARY.has(props.component.slug)) return Math.max(...vs)
  return vs.reduce((a, b) => a + b, 0) / vs.length
})

const resolved = computed(() => {
  if (props.type === 'CountyMapChart' && shape.value === 'by_county') return 'map'
  if (props.type === 'ImageChart' && shape.value === 'time') return 'image'
  if (props.type === 'CalendarChart' && shape.value === 'time') return 'calendar'
  if (props.type === 'WaterTankChart' && shape.value !== 'time') return 'tanks'
  if (props.type === 'WaffleChart' && shape.value !== 'time') return 'waffle'
  if (props.type === 'SmallMultiplesChart' && shape.value === 'time') return 'multiples'
  if (props.type === 'RankChangeChart' && shape.value === 'three_d') return 'rank'
  if (props.type === 'ThresholdChart' && shape.value !== 'time' && levels.value) return 'threshold'
  if (props.type === 'IconPercentChart' && iconData.value) return 'icons'
  if (props.type === 'BarPercentChart' && shape.value === 'three_d') return 'percentbar'
  if (props.type === 'ColumnLineChart' && timeSeries.value.length >= 2) return 'columnline'
  if (shape.value !== 'time') {
    const flatShape = shape.value !== 'three_d'
    if (props.type === 'RadarChart') return 'radar'
    if (props.type === 'NegativeColumnChart' && flatShape) return 'negcolumn'
    if (props.type === 'BarChartWithGoal' && flatShape) return 'goalbar'
    if (props.type === 'PolarAreaChart' && flatShape) return 'polar'
    if (props.type === 'IndicatorChart' && flatShape && levels.value) return 'indicator'
    if (props.type === 'QuartileChart' && flatShape) return 'quartile'
    if (props.type === 'BubbleChart' && !flatShape) return 'bubble'
    if (props.type === 'SunburstChart' && !flatShape) return 'sunburst'
    if (props.type === 'SankeyChart' && !flatShape) return 'sankey'
  }
  if (shape.value === 'time') return 'time'
  if (props.type === 'HeatmapChart' && shape.value === 'three_d') return 'heatmap'
  if (props.type === 'GaugeChart') return 'gauge'
  if (props.type === 'DonutChart') return 'donut'
  if (props.type === 'TreemapChart') return 'treemap'
  if (props.type === 'ColumnChart') return 'column'
  if (props.type === 'NumberChart') return 'number'
  if (props.type === 'ListChart') return 'list'
  if (props.type === 'CandidateChart') return 'candidates'
  if (props.type === 'LiveBoardChart') return 'liveboard'
  return 'bar'
})

const empty = computed(() => {
  if (props.pending) return false
  if (shape.value === 'time') return timeSeries.value.every((s) => s.data.length === 0)
  if (shape.value === 'three_d') return heatRows.value.length === 0
  return flat.value.labels.length === 0
})

const CALM: Record<string, string> = {
  'work-closure-by-county': '今天各縣市都正常上班上課',
  'work-closure-tomorrow': '明天各縣市都正常上班上課',
  'weather-warning-by-county': '目前沒有天氣警特報',
  'weather-warning-list': '目前沒有天氣警特報',
  'water-outage-by-county': '目前沒有停水公告',
  'power-outage-by-county': '目前沒有停電',
  'shelter-open': '目前沒有開設中的收容所',
  'debris-alert-by-county': '目前沒有土石流警戒',
  'debris-flow-alert': '目前沒有土石流警戒',
  'flood-by-county': '目前沒有積淹水',
  'typhoon-warning-now': '目前沒有颱風警報',
  'disaster-alert-list': '目前沒有防災示警',
  'debris-alert-summary': '目前沒有土石流警戒',
  'mayor-by-town': '中選會還沒有公布這次的鄉鎮市區結果',
}

const emptyText = computed(() => {
  if (props.component.slug.startsWith('live-')) return '各投開票所正在計票，中選會還沒有回報'
  const calm = CALM[props.component.slug]
  if (calm && !props.paused) return calm
  const what = props.type === 'ListChart' ? `沒有${props.component.name}` : '沒有資料'
  if (props.meta.as_of) return `${formatObserved(props.meta.as_of)} 時${what}`
  return props.paused ? '暫時無法取得資料' : `目前${what}`
})

const reducedMotion =
  typeof window !== 'undefined' && !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
const lineBox = ref<HTMLElement | null>(null)
let lineDrawn = false
let pendingShift = 0

const pointTimes = (series: { data: { x: number }[] }[]) =>
  series.flatMap((s) => s.data.map((p) => p.x))

watch(
  () => (resolved.value === 'time' ? timeSeries.value : null),
  (now, before) => onTimeSeries(now, before),
)

function onTimeSeries(now: typeof timeSeries.value | null, before: typeof timeSeries.value | null) {
  if (!now?.length || !before?.length) return
  const was = pointTimes(before)
  const is = pointTimes(now)
  if (!was.length || !is.length) return
  const oldLast = Math.max(...was)
  const newLast = Math.max(...is)
  const newFirst = Math.min(...is)
  if (newLast > oldLast && newLast > newFirst) {
    pendingShift = Math.min((newLast - oldLast) / (newLast - newFirst), 0.5)
  }
}

function replay(el: HTMLElement, cls: string, ms: number) {
  el.classList.remove(cls)
  void el.offsetWidth // 重新開始 CSS 動畫
  el.classList.add(cls)
  setTimeout(() => el.classList.remove(cls), ms + 100)
}

function wrapSeries(el: HTMLElement) {
  const SVG = 'http://www.w3.org/2000/svg'
  for (const path of el.querySelectorAll<SVGPathElement>('.apexcharts-series > path')) {
    const clip = path.getAttribute('clip-path')
    const outer = document.createElementNS(SVG, 'g')
    if (clip) outer.setAttribute('clip-path', clip)
    const inner = document.createElementNS(SVG, 'g')
    inner.setAttribute('class', 'line-motion')
    path.removeAttribute('clip-path')
    path.replaceWith(outer)
    outer.append(inner)
    inner.append(path)
  }
}

let drawStart = 0
let drawObserver: IntersectionObserver | null = null
const DRAW_FROM = 'inset(-12px 100% -12px -12px) stroke-box'
const DRAW_TO = 'inset(-12px -12px -12px -12px) stroke-box'

function animateDraw(el: HTMLElement) {
  const elapsed = performance.now() - drawStart
  if (elapsed >= LINE_DRAW_MS) return
  for (const g of el.querySelectorAll<SVGGElement>('.apexcharts-plot-series')) {
    if (g.getAnimations().length) continue
    g.animate([{ clipPath: DRAW_FROM }, { clipPath: DRAW_TO }], {
      duration: LINE_DRAW_MS,
      delay: -elapsed,
      easing: 'ease-out',
      fill: 'backwards',
    })
  }
}

function startDrawWhenVisible(el: HTMLElement) {
  if (typeof IntersectionObserver === 'undefined') {
    drawStart = performance.now()
    animateDraw(el)
    return
  }
  drawObserver = new IntersectionObserver(
    (entries) => {
      if (!entries.some((e) => e.isIntersecting)) return
      drawObserver?.disconnect()
      drawObserver = null
      drawStart = performance.now()
      animateDraw(el)
    },
    { threshold: 0.25 },
  )
  drawObserver.observe(el)
}
onBeforeUnmount(() => drawObserver?.disconnect())

watch([resolved, () => props.type], () => {
  lineDrawn = false
  drawStart = 0
  pendingShift = 0
  drawObserver?.disconnect()
  drawObserver = null
})

function onLineRendered() {
  const el = lineBox.value
  if (!el || reducedMotion) return
  if (!lineDrawn) {
    lineDrawn = true
    startDrawWhenVisible(el)
  } else if (drawStart && performance.now() - drawStart < LINE_DRAW_MS) {
    animateDraw(el)
  } else if (pendingShift > 0) {
    el.style.setProperty('--line-shift', `${(pendingShift * 100).toFixed(2)}%`)
    pendingShift = 0
    wrapSeries(el)
    replay(el, 'line-shift', LINE_SHIFT_MS)
  }
}
const LINE_DRAW_MS = 900
const LINE_SHIFT_MS = 700
const timeChartOptions = computed<ApexOptions>(() => ({
  ...timeOptions.value,
  chart: {
    ...timeOptions.value.chart,
    events: { mounted: onLineRendered, updated: onLineRendered },
  },
}))

const apexAnimated = computed(() =>
  [
    'bar',
    'column',
    'donut',
    'treemap',
    'gauge',
    'percentbar',
    'columnline',
    'radar',
    'negcolumn',
    'goalbar',
    'polar',
  ].includes(resolved.value),
)

const apex = ref<InstanceType<typeof ApexChart> | null>(null)
const map = ref<InstanceType<typeof CountyMap> | null>(null)

async function pngDataUrl(): Promise<string | null> {
  return (await (map.value ?? apex.value)?.pngDataUrl()) ?? null
}

defineExpose({ pngDataUrl })
</script>

<template>
  <div ref="root" :class="['chart-view', { scroll: barScroll }]" :style="{ height: outerHeight }">
    <p v-if="empty" class="empty muted">{{ emptyText }}</p>
    <ChartSkeleton v-else-if="!inView && skeletonKind" :kind="skeletonKind" />
    <template v-else-if="resolved === 'map'">
      <CountyMap
        v-if="geo"
        ref="map"
        :geo="geo"
        :values="mapValues"
        :level-of="levelOf ?? waterLevel"
        :decimals="decimals"
        :unit="unit"
        :selected="selectedCounty"
        :label="component.name"
        @select="emit('selectCounty', $event)"
      />
      <p v-else-if="geoError" class="empty muted">
        地圖載入失敗
        <button type="button" class="retry" @click="loadGeo">重新載入</button>
      </p>
      <ChartSkeleton v-else kind="map" />
      <div v-if="geo" class="map-overlay">
        <div class="map-total">
          <span>{{ mapSummaryLabel }}</span>
          <strong
            >{{ formatNumber(mapAverage, decimals) }}<small v-if="unit"> {{ unit }}</small></strong
          >
        </div>
        <ul v-if="levels" class="map-legend" :aria-label="`${component.name}的分級`">
          <li v-for="l in levels" :key="l.label">
            <i :style="{ background: l.color }"></i>{{ l.label }}
          </li>
        </ul>
      </div>
    </template>
    <div v-else-if="resolved === 'bar'" class="inner" :style="{ height: innerHeight }">
      <ApexChart
        v-if="measured"
        ref="apex"
        type="bar"
        :series="barSeries"
        :options="barOptions"
        :animated="apexAnimated"
      />
    </div>
    <div v-else-if="resolved === 'donut'" class="donut">
      <div class="donut-chart">
        <ApexChart
          ref="apex"
          type="donut"
          :series="donutSeries"
          :options="donutOptions"
          :animated="apexAnimated"
        />
      </div>
      <ul class="donut-legend">
        <li v-for="l in donutLegend" :key="l.label">
          <i :style="{ background: l.color }"></i>{{ l.label }}
        </li>
      </ul>
    </div>
    <div v-else-if="resolved === 'column'" class="inner">
      <ApexChart
        ref="apex"
        type="bar"
        :series="barSeries"
        :options="columnOptions"
        :animated="apexAnimated"
      />
    </div>
    <div v-else-if="resolved === 'gauge'" class="donut">
      <div class="donut-chart">
        <ApexChart
          ref="apex"
          type="radialBar"
          :series="gaugeSeries"
          :options="gaugeOptions"
          :animated="apexAnimated"
        />
      </div>
      <ul v-if="gaugeLegend.length > 1" class="donut-legend">
        <li v-for="l in gaugeLegend" :key="l.label">
          <i :style="{ background: l.color }"></i>{{ l.label }} {{ fmt(l.value) }}
        </li>
      </ul>
    </div>
    <CalendarGrid
      v-else-if="resolved === 'calendar'"
      :points="calendarPoints"
      :color="heatColor"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
      :levels="levels ?? undefined"
    />
    <WaffleGrid
      v-else-if="resolved === 'waffle'"
      :labels="flat.labels"
      :values="flat.values"
      :colors="pointColors(flat.labels, flat.values, true)"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <WaterTanks
      v-else-if="resolved === 'tanks'"
      :items="tankItems"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <div v-else-if="resolved === 'radar'" class="inner">
      <ApexChart
        ref="apex"
        type="radar"
        :series="radarData.series"
        :options="radarOptions"
        :animated="apexAnimated"
      />
    </div>
    <div v-else-if="resolved === 'negcolumn'" class="inner">
      <ApexChart
        ref="apex"
        type="bar"
        :series="barSeries"
        :options="negColumnOptions"
        :animated="apexAnimated"
      />
    </div>
    <div v-else-if="resolved === 'goalbar'" class="inner" :style="{ height: innerHeight }">
      <ApexChart
        v-if="measured"
        ref="apex"
        type="bar"
        :series="goalSeries"
        :options="goalOptions"
        :animated="apexAnimated"
      />
    </div>
    <div v-else-if="resolved === 'polar'" class="inner">
      <ApexChart
        ref="apex"
        type="polarArea"
        :series="donutSeries"
        :options="polarOptions"
        :animated="apexAnimated"
      />
    </div>
    <IndicatorGrid
      v-else-if="resolved === 'indicator' && levels && levelOf"
      :items="pointItems"
      :levels="levels"
      :level-of="levelOf"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <QuartileBox
      v-else-if="resolved === 'quartile'"
      :items="pointItems"
      :color="seriesPalette[1]!"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <BubbleGrid
      v-else-if="resolved === 'bubble'"
      :rows="heatRows"
      :columns="heatCategories"
      :colors="seriesPalette"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <SunburstRings
      v-else-if="resolved === 'sunburst'"
      :rows="heatRows"
      :columns="heatCategories"
      :colors="seriesPalette"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <SankeyFlow
      v-else-if="resolved === 'sankey'"
      :rows="heatRows"
      :columns="heatCategories"
      :colors="seriesPalette"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <IconPercent
      v-else-if="resolved === 'icons' && iconData"
      :names="iconData.names"
      :colors="iconData.colors"
      :periods="iconData.periods"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <div v-else-if="resolved === 'percentbar'" class="inner" :style="{ height: innerHeight }">
      <ApexChart
        v-if="measured"
        ref="apex"
        type="bar"
        :series="percentSeries"
        :options="percentOptions"
        :animated="apexAnimated"
      />
    </div>
    <div v-else-if="resolved === 'columnline'" class="inner">
      <ApexChart
        ref="apex"
        type="line"
        :series="columnLineSeries"
        :options="columnLineOptions"
        :animated="apexAnimated"
      />
    </div>
    <RankChange
      v-else-if="resolved === 'rank'"
      :rows="heatRows"
      :columns="heatCategories"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <SmallMultiples
      v-else-if="resolved === 'multiples'"
      :series="timeSeries"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
      :color="component.colors[0] ?? SERIES_COLORS[0]!"
    />
    <ThresholdBars
      v-else-if="resolved === 'threshold' && levels"
      :labels="flat.labels"
      :values="flat.values"
      :levels="levels"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <HeatGrid
      v-else-if="resolved === 'heatmap'"
      :rows="heatRows"
      :columns="heatCategories"
      :color="heatColor"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
      :total="summable ? totalText(heatRows.flatMap((r) => r.data)) : ''"
    />
    <div v-else-if="resolved === 'treemap'" class="treemap">
      <p v-if="treemapTotal" class="chart-total">
        總合 <strong>{{ treemapTotal }}</strong>
      </p>
      <div class="treemap-chart">
        <ApexChart
          ref="apex"
          type="treemap"
          :series="treemapSeries"
          :options="treemapOptions"
          :animated="apexAnimated"
        />
      </div>
    </div>
    <ul
      v-else-if="resolved === 'number'"
      :class="['numbers', { single: numberTiles.length === 1 }]"
    >
      <li v-for="t in numberTiles" :key="t.label">
        <span class="number-label">{{ t.label }}</span>
        <strong class="number-value"
          ><AnimatedNumber :value="t.value" :decimals="decimals" /><small v-if="unit">
            {{ unit }}</small
          ></strong
        >
      </li>
    </ul>
    <LiveBoard
      v-else-if="resolved === 'liveboard'"
      :labels="flat.labels"
      :values="flat.values"
      :label="component.name"
    />
    <CandidateList
      v-else-if="resolved === 'candidates'"
      :labels="flat.labels"
      :values="flat.values"
      :decimals="decimals"
      :unit="unit"
      :label="component.name"
    />
    <ul v-else-if="resolved === 'list'" class="list">
      <li v-for="(it, i) in listItems" :key="i">
        <div>
          <strong>{{ it.title }}</strong>
          <p v-if="it.detail">{{ it.detail }}</p>
        </div>
        <span v-if="it.value !== null" class="list-value"
          >{{ formatNumber(it.value, decimals) }}<small v-if="unit"> {{ unit }}</small></span
        >
      </li>
    </ul>
    <ImageFrames
      v-else-if="resolved === 'image'"
      :series="data as Series[]"
      :label="component.name"
    />
    <div v-else ref="lineBox" class="line-box">
      <ApexChart
        ref="apex"
        :type="type === 'TimelineStackedChart' ? 'area' : 'line'"
        :series="timeSeries"
        :options="timeChartOptions"
      />
    </div>
  </div>
</template>

<style scoped>
.chart-view {
  position: relative;
  width: 100%;
  min-height: 140px;
  overflow: hidden;
}
.line-box {
  height: 100%;
}
.line-box :deep(.line-motion) {
  transform-box: fill-box;
}
.line-box.line-shift :deep(.line-motion) {
  animation: line-shift 0.7s ease-out;
}
@keyframes line-shift {
  from {
    transform: translateX(var(--line-shift));
  }
}
@media (prefers-reduced-motion: reduce) {
  .line-box :deep(.line-motion) {
    animation: none !important;
  }
}
.chart-view.scroll {
  overflow-y: auto;
  scrollbar-width: thin;
}
.inner {
  position: relative;
  height: 100%;
}
.donut {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.treemap {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.treemap-chart {
  flex: 1;
  min-height: 0;
}
.chart-total {
  margin: 0 0 0.25rem;
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.chart-total strong {
  margin-left: 0.25rem;
  color: var(--text-primary);
  font-size: 1rem;
  font-weight: 500;
}
.donut-chart {
  flex: 1;
  min-height: 0;
}
.list {
  height: 100%;
  margin: 0;
  padding: 0;
  overflow-y: auto;
  list-style: none;
}
.list li {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 2px;
  border-bottom: 1px solid var(--border);
}
.list li:last-child {
  border-bottom: none;
}
.list strong {
  color: var(--text-primary);
  font-size: var(--font-ms);
  font-weight: 600;
}
.list p {
  margin: 2px 0 0;
  color: var(--text-muted);
  font-size: var(--font-s);
  line-height: 1.5;
  white-space: pre-line;
}
.list-value {
  flex-shrink: 0;
  color: var(--text-primary);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.list-value small {
  color: var(--text-muted);
  font-weight: 400;
}
.numbers {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  align-content: safe center;
  gap: 8px 12px;
  height: 100%;
  margin: 0;
  padding: 4px 0;
  overflow-y: auto;
  scrollbar-width: thin;
  list-style: none;
}
.numbers li {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 6px 12px;
  border-left: 3px solid var(--border-strong);
}
.numbers.single {
  grid-template-columns: 1fr;
  text-align: center;
}
.numbers.single li {
  align-items: center;
  border-left: none;
}
.number-label {
  color: var(--text-muted);
  font-size: var(--font-s);
}
.number-value {
  color: var(--text-primary);
  font-size: 1.75rem;
  font-weight: 600;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
}
.numbers.single .number-value {
  font-size: 2.75rem;
}
.number-value small {
  margin-left: 2px;
  color: var(--text-muted);
  font-size: var(--font-ms);
  font-weight: 400;
}
.donut-legend {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 2px 10px;
  margin: 4px 0 0;
  padding: 0;
  list-style: none;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.donut-legend li,
.map-legend li {
  display: flex;
  align-items: center;
  gap: 4px;
}
.donut-legend i {
  width: 0.6rem;
  height: 0.6rem;
  border-radius: 50%;
}
.map-overlay {
  position: absolute;
  left: 0;
  bottom: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
  pointer-events: none;
}
.map-total {
  display: flex;
  flex-direction: column;
  color: var(--text-muted);
  font-size: var(--font-s);
  pointer-events: none;
}
.map-total strong {
  color: var(--text-muted);
  font-size: var(--font-l);
  font-weight: 400;
  line-height: 1.2;
}
.map-total small {
  font-size: var(--font-ms);
}
.map-legend {
  margin: 0;
  padding: 0;
  list-style: none;
  color: var(--text-muted);
  font-size: 0.7rem;
  line-height: 1.5;
  pointer-events: none;
}
.map-legend li {
  display: flex;
  align-items: center;
  gap: 4px;
}
.map-legend i {
  width: 0.65rem;
  height: 0.65rem;
  border-radius: 2px;
}
.empty {
  display: grid;
  place-items: center;
  height: 100%;
  margin: 0;
}
.retry {
  margin-left: 8px;
  padding: 2px 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.85em;
  cursor: pointer;
}
.retry:hover {
  color: var(--text-primary);
}
</style>
