<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { ApexOptions } from 'apexcharts'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import 'apexcharts/bar'
import 'apexcharts/line'
import 'apexcharts/donut'
import 'apexcharts/area'
import 'apexcharts/treemap'
import 'apexcharts/radialBar'
import 'apexcharts/radar'
import 'apexcharts/polarArea'
import 'apexcharts/features/legend'
import 'apexcharts/features/annotations'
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

const draws = computed(
  () => !!props.animated && !reducedMotion && (props.type === 'line' || props.type === 'area'),
)
const staggers = computed(() => !!props.animated && !reducedMotion && props.type === 'bar')

type Point = number | null | { x?: unknown; y?: unknown; [k: string]: unknown }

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

const DRAW_MS = 1300
const DRAW_EASE = 'cubic-bezier(0.65, 0, 0.35, 1)'
const DRAW_FROM = 'inset(-12px 100% -12px -12px) stroke-box'
const DRAW_TO = 'inset(-12px -12px -12px -12px) stroke-box'
const box = ref<HTMLElement | null>(null)
let drawn = false
let drawStart = 0
let drawObserver: IntersectionObserver | null = null

function eased(t: number) {
  return t < 0.5 ? 4 * t * t * t : 1 - (-2 * t + 2) ** 3 / 2
}
function reachAt(f: number) {
  let lo = 0
  let hi = 1
  for (let i = 0; i < 20; i++) {
    const mid = (lo + hi) / 2
    if (eased(mid) < f) lo = mid
    else hi = mid
  }
  return lo * DRAW_MS
}

function animateDraw(el: HTMLElement) {
  const elapsed = performance.now() - drawStart
  if (elapsed >= DRAW_MS) return
  for (const g of el.querySelectorAll<SVGGElement>('.apexcharts-plot-series')) {
    if (g.getAnimations().length) continue
    g.style.clipPath = ''
    g.animate([{ clipPath: DRAW_FROM }, { clipPath: DRAW_TO }], {
      duration: DRAW_MS,
      delay: -elapsed,
      easing: DRAW_EASE,
      fill: 'backwards',
    })
    const width = g.getBoundingClientRect().width
    const left = g.getBoundingClientRect().left
    if (!width) continue
    for (const m of g.querySelectorAll<SVGGraphicsElement>('.apexcharts-marker')) {
      const r = m.getBoundingClientRect()
      const f = Math.min(1, Math.max(0, (r.left + r.width / 2 - left) / width))
      m.style.transformBox = 'fill-box'
      m.style.transformOrigin = 'center'
      m.animate(
        [{ transform: 'scale(0)' }, { transform: 'scale(1.4)' }, { transform: 'scale(1)' }],
        {
          duration: 260,
          delay: reachAt(f) - elapsed,
          easing: 'ease-out',
          fill: 'backwards',
        },
      )
    }
  }
}

function startDraw() {
  const el = box.value
  if (!el) return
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
      if (box.value) animateDraw(box.value)
    },
    { threshold: 0.25 },
  )
  drawObserver.observe(el)
}

function onRendered() {
  const el = box.value
  if (!el || !draws.value) return
  if (!drawn) {
    drawn = true
    startDraw()
  }
  if (!drawStart)
    for (const g of el.querySelectorAll<SVGGElement>('.apexcharts-plot-series'))
      g.style.clipPath = DRAW_FROM
  else animateDraw(el)
}

watch(
  () => props.type,
  () => {
    drawn = false
    drawStart = 0
    drawObserver?.disconnect()
    drawObserver = null
  },
)
onBeforeUnmount(() => drawObserver?.disconnect())

const chart = ref<{
  chart?: { dataURI: () => Promise<{ imgURI: string } | { blob: Blob }> }
} | null>(null)

const steadyAxis = computed<ApexOptions['yaxis'] | undefined>(() => {
  const y = props.options.yaxis
  if (!draws.value || props.type === 'bar' || Array.isArray(y)) return undefined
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
      animations: draws.value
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
              animateGradually: { enabled: true, delay: 150 },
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
      events: draws.value
        ? { ...props.options.chart?.events, mounted: onRendered, updated: onRendered }
        : props.options.chart?.events,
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
      :series="series"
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
