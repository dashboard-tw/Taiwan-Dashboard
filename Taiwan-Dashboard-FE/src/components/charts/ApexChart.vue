<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { ApexOptions } from 'apexcharts'
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import 'apexcharts/bar'
import 'apexcharts/line'
import 'apexcharts/donut'
import 'apexcharts/area'
import 'apexcharts/treemap'
import 'apexcharts/radialBar'
import 'apexcharts/radar'
import 'apexcharts/polarArea'
import 'apexcharts/features/legend'
import 'apexcharts/features/exports'
import VueApexCharts from 'vue3-apexcharts/core'
import 'apexcharts/dist/apexcharts.css'
import 'apexcharts/dist/apexcharts-legend.css'
import { resolvedTheme } from '../../theme'

if (typeof window !== 'undefined') {
  const label = { style: { fontSize: '0.6875rem' } }
  ;(window as unknown as { Apex: ApexOptions }).Apex = {
    xaxis: { labels: label },
    yaxis: { labels: label },
    dataLabels: { style: { fontSize: '12px' } },
  }
}

const props = defineProps<{
  type: 'bar' | 'donut' | 'line' | 'area' | 'treemap' | 'radialBar' | 'radar' | 'polarArea'
  series: ApexOptions['series']
  options: ApexOptions
  height?: number | string
  animated?: boolean
}>()

const reducedMotion =
  typeof window !== 'undefined' && !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches

const rises = computed(
  () => !!props.animated && !reducedMotion && (props.type === 'line' || props.type === 'area'),
)
const staggers = computed(() => !!props.animated && !reducedMotion && props.type === 'bar')

type Point = number | null | { x?: unknown; y?: unknown; [k: string]: unknown }
function lowest(series: ApexOptions['series']): number {
  let lo = Infinity
  for (const s of (series ?? []) as { data?: Point[] }[])
    for (const p of s.data ?? []) {
      const y = typeof p === 'number' ? p : p && typeof p.y === 'number' ? p.y : null
      if (y !== null && y < lo) lo = y
    }
  return Number.isFinite(lo) ? lo : 0
}
function flattened(series: ApexOptions['series']): ApexOptions['series'] {
  const base = props.type === 'bar' ? 0 : lowest(series)
  return ((series ?? []) as { data?: Point[] }[]).map((s) => ({
    ...s,
    data: (s.data ?? []).map((p) =>
      typeof p === 'number'
        ? base
        : p && typeof p === 'object' && typeof p.y === 'number'
          ? { ...p, y: base }
          : p,
    ),
  })) as ApexOptions['series']
}

function fixedRange(series: ApexOptions['series']): {
  min: number
  max: number
  tickAmount: number
} | null {
  const rows = ((series ?? []) as { data?: Point[] }[]).map((s) =>
    (s.data ?? []).map((p) =>
      typeof p === 'number' ? p : p && typeof p.y === 'number' ? (p.y as number) : null,
    ),
  )
  const stacked = !!props.options.chart?.stacked
  const values = stacked
    ? (rows[0] ?? []).map((_, i) => rows.reduce((a, r) => a + (r[i] ?? 0), 0))
    : rows.flat().filter((v): v is number => v !== null)
  if (!values.length) return null
  let lo = Math.min(...values)
  let hi = Math.max(...values)
  if (stacked) lo = Math.min(0, lo)
  const raw = (hi - lo || Math.abs(hi) || 1) / 5
  const mag = 10 ** Math.floor(Math.log10(raw))
  const step = ([1, 2, 2.5, 5, 10].find((m) => m * mag >= raw) ?? 10) * mag
  lo = Math.floor(lo / step) * step
  hi = Math.ceil(hi / step) * step
  if (hi === lo) hi = lo + step
  return { min: lo, max: hi, tickAmount: Math.round((hi - lo) / step) }
}

const shown = shallowRef<ApexOptions['series']>(
  rises.value ? flattened(props.series) : props.series,
)
let risen = !rises.value
watch(
  () => props.series,
  (s) => {
    if (risen) shown.value = s
  },
)
onMounted(() => {
  if (risen) return
  requestAnimationFrame(() =>
    requestAnimationFrame(() => {
      risen = true
      shown.value = props.series
    }),
  )
})

const chart = ref<{
  chart?: { dataURI: () => Promise<{ imgURI: string } | { blob: Blob }> }
} | null>(null)

const steadyAxis = computed<ApexOptions['yaxis'] | undefined>(() => {
  const y = props.options.yaxis
  if (!rises.value || props.type === 'bar' || Array.isArray(y)) return undefined
  if (y && (y.min !== undefined || y.max !== undefined)) return undefined
  const range = fixedRange(props.series)
  return range ? { ...(y ?? {}), ...range } : undefined
})

const themed = computed<ApexOptions>(() => {
  const dark = resolvedTheme.value === 'dark'
  return {
    ...props.options,
    ...(steadyAxis.value ? { yaxis: steadyAxis.value } : {}),
    chart: {
      fontFamily: 'inherit',
      background: 'transparent',
      injectStyleSheet: false,
      foreColor: dark ? '#c3c3c3' : '#4a4d52',
      toolbar: { show: false },
      animations: rises.value
        ? {
            enabled: true,
            speed: 1,
            animateGradually: { enabled: false },
            easing: 'easeOutBack',
            dynamicAnimation: { enabled: true, speed: 800 },
          }
        : staggers.value
          ? {
              enabled: true,
              speed: 800,
              easing: 'easeOutBack',
              animateGradually: { enabled: true, delay: 70 },
              dynamicAnimation: { enabled: true, speed: 500 },
            }
          : props.animated && !reducedMotion
            ? {
                enabled: true,
                speed: 800,
                animateGradually: { enabled: true, delay: 150 },
                dynamicAnimation: { enabled: true, speed: 350 },
              }
            : { enabled: false },
      zoom: { enabled: false },
      ...props.options.chart,
    },
    theme: { mode: dark ? 'dark' : 'light' },
    grid: { borderColor: dark ? '#3a3c3f' : '#e1e3e7', ...props.options.grid },
    legend: { fontSize: '0.75rem', ...props.options.legend },
    tooltip: {
      theme: dark ? 'dark' : 'light',
      ...props.options.tooltip,
      style: { fontSize: '0.75rem', ...props.options.tooltip?.style },
    },
  }
})

async function pngDataUrl(): Promise<string | null> {
  const res = await chart.value?.chart?.dataURI()
  return res && 'imgURI' in res ? res.imgURI : null
}

defineExpose({ pngDataUrl })

const box = ref<HTMLElement | null>(null)
const LEGEND = /^(.*), (visible|hidden)\. Press Enter or Space to toggle\.$/
function translate(el: Element) {
  const m = LEGEND.exec(el.getAttribute('aria-label') ?? '')
  if (m)
    el.setAttribute(
      'aria-label',
      `${m[1]}，${m[2] === 'visible' ? '顯示中' : '已隱藏'}，按 Enter 或空白鍵切換`,
    )
}
let legendObserver: MutationObserver | null = null
onMounted(() => {
  if (!box.value || typeof MutationObserver === 'undefined') return
  legendObserver = new MutationObserver((records) => {
    for (const r of records) {
      if (r.type === 'attributes' && r.target instanceof Element) translate(r.target)
      for (const n of r.addedNodes)
        if (n instanceof Element) n.querySelectorAll('[aria-label]').forEach(translate)
    }
  })
  legendObserver.observe(box.value, {
    subtree: true,
    childList: true,
    attributes: true,
    attributeFilter: ['aria-label'],
  })
  box.value.querySelectorAll('[aria-label]').forEach(translate)
})
onBeforeUnmount(() => legendObserver?.disconnect())
</script>

<template>
  <div ref="box" class="apex-box">
    <VueApexCharts
      ref="chart"
      :type="type"
      :series="shown"
      :options="themed"
      :height="height ?? '100%'"
      width="100%"
    />
  </div>
</template>

<style scoped>
.apex-box {
  height: 100%;
}
</style>
