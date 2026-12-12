<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { ApexOptions, ApexTooltipCustomOpts } from 'apexcharts'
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
  const host = window as unknown as { Apex?: ApexOptions & { _chartInstances?: unknown[] } }
  host.Apex = {
    ...host.Apex,
    xaxis: { labels: label },
    yaxis: { labels: label },
    dataLabels: { style: { fontSize: '12px' } },
    _chartInstances: host.Apex?._chartInstances ?? [],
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
const sweeps = computed(() => !!props.animated && !reducedMotion && props.type === 'donut')
const gauges = computed(() => !!props.animated && !reducedMotion && props.type === 'radialBar')
const waits = computed(() => !!props.animated && !reducedMotion && !draws.value && !sweeps.value)
const ready = ref(typeof IntersectionObserver === 'undefined')
let readyObserver: IntersectionObserver | null = null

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

const SWEEP_MS = 900
const SWEEP_HIDDEN_MS = 40
let sweepReadyAt = 0
let sweepFrame = 0

function arcPath(cx: number, cy: number, R: number, r: number, a0: number, a1: number) {
  const pt = (a: number, k: number) => `${cx + k * Math.sin(a)} ${cy - k * Math.cos(a)}`
  const large = a1 - a0 > Math.PI ? 1 : 0
  return `M ${pt(a0, R)} A ${R} ${R} 0 ${large} 1 ${pt(a1, R)} L ${pt(a1, r)} A ${r} ${r} 0 ${large} 0 ${pt(a0, r)} Z`
}

function countText(el: Element | null) {
  const final = el?.textContent ?? ''
  const m = /^(-?[\d,]+(?:\.(\d+))?)(.*)$/.exec(final)
  if (!el || !m) return null
  const target = Number(m[1]!.replace(/,/g, ''))
  const digits = m[2]?.length ?? 0
  return (f: number) => {
    el.textContent =
      f >= 1
        ? final
        : (target * f).toLocaleString('en-US', {
            minimumFractionDigits: digits,
            maximumFractionDigits: digits,
          }) + m[3]
  }
}

function runSweep(el: HTMLElement, tries = 0) {
  const paths = [...el.querySelectorAll<SVGPathElement>('.apexcharts-pie-area')]
  const values = ((props.series ?? []) as unknown[]).map((v) => (typeof v === 'number' ? v : 0))
  const total = values.reduce((a, b) => a + Math.max(0, b), 0)
  const finalD = (p: SVGPathElement) => p.getAttribute('data:pathOrig') ?? ''
  const orig = paths.map((p) => (/A/.test(finalD(p)) ? finalD(p) : ''))
  const waiting = performance.now() < sweepReadyAt || !orig.some((d) => d)
  if (total && tries < 60 && waiting) {
    sweepFrame = requestAnimationFrame(() => runSweep(el, tries + 1))
    return
  }
  const pie = el.querySelector<SVGGElement>('.apexcharts-pie')
  const show = () => {
    if (pie) pie.style.visibility = ''
  }
  sweepFrame = 0
  if (!total || paths.length !== values.length) return show()
  const ref = orig.find((d) => d)
  const radii = [...(ref ?? '').matchAll(/A\s*([\d.]+)/g)].map((m) => Number(m[1]))
  const start = /M\s*([\d.-]+)[\s,]+([\d.-]+)/.exec(ref ?? '')
  if (radii.length < 2 || !start) return show()
  const R = radii[0]!
  const r = radii[1]!
  const ends: number[] = []
  let acc = 0
  for (const v of values) ends.push((acc += Math.max(0, v)) / total)
  const first = orig.indexOf(ref!)
  const a0 = (first ? ends[first - 1]! : 0) * 2 * Math.PI
  const cx = Number(start[1]) - R * Math.sin(a0)
  const cy = Number(start[2]) + R * Math.cos(a0)
  const labels = el.querySelectorAll<SVGGElement>('.apexcharts-pie .apexcharts-datalabels')
  for (const l of labels) l.style.opacity = '0'
  const count = countText(el.querySelector('.apexcharts-datalabel-value'))
  for (const p of paths) p.setAttribute('d', '')
  count?.(0)
  show()
  const t0 = performance.now()
  const step = (now: number) => {
    const f = eased(Math.min(1, (now - t0) / SWEEP_MS))
    if (f >= 1) {
      paths.forEach((p, i) => {
        if (orig[i] || !(values[i]! > 0)) return p.setAttribute('d', finalD(p))
        const d = arcPath(
          cx,
          cy,
          R,
          r,
          (i ? ends[i - 1]! : 0) * 2 * Math.PI,
          ends[i]! * 2 * Math.PI,
        )
        p.setAttribute('data:pathOrig', d)
        p.setAttribute('d', d)
      })
      for (const l of labels) {
        l.style.transition = 'opacity 0.3s'
        l.style.opacity = ''
      }
      count?.(1)
      sweepFrame = 0
      return
    }
    paths.forEach((p, i) => {
      const s = (i ? ends[i - 1]! : 0) * f * 2 * Math.PI
      const e = ends[i]! * f * 2 * Math.PI
      p.setAttribute('d', e - s > 0.0005 ? arcPath(cx, cy, R, r, s, e) : '')
    })
    count?.(f)
    sweepFrame = requestAnimationFrame(step)
  }
  sweepFrame = requestAnimationFrame(step)
}

function onSweepRendered() {
  const el = box.value
  if (!el || !sweeps.value) return
  if (sweepFrame) {
    cancelAnimationFrame(sweepFrame)
    sweepFrame = 0
    const pie = el.querySelector<SVGGElement>('.apexcharts-pie')
    if (pie) pie.style.visibility = ''
    for (const l of el.querySelectorAll<SVGGElement>('.apexcharts-datalabels')) l.style.opacity = ''
  }
  if (drawn) return
  drawn = true
  sweepReadyAt = performance.now() + SWEEP_HIDDEN_MS * 2 + 30
  const pie = el.querySelector<SVGGElement>('.apexcharts-pie')
  if (pie) pie.style.visibility = 'hidden'
  const go = () => setTimeout(() => box.value && runSweep(box.value), 20)
  if (typeof IntersectionObserver === 'undefined') return go()
  drawObserver = new IntersectionObserver(
    (entries) => {
      if (!entries.some((e) => e.isIntersecting)) return
      drawObserver?.disconnect()
      drawObserver = null
      go()
    },
    { threshold: 0.25 },
  )
  drawObserver.observe(el)
}

const GAUGE_MS = 800
let gaugeFrame = 0

function onGaugeMounted() {
  const el = box.value
  if (!el || !gauges.value || drawn) return
  drawn = true
  const counts = [...el.querySelectorAll('.apexcharts-datalabel-value')]
    .map(countText)
    .filter((c) => c !== null)
  if (!counts.length) return
  for (const c of counts) c(0)
  const t0 = performance.now()
  const step = (now: number) => {
    const t = Math.min(1, (now - t0) / GAUGE_MS)
    const f = t >= 1 ? 1 : eased(t)
    for (const c of counts) c(f)
    gaugeFrame = t < 1 ? requestAnimationFrame(step) : 0
  }
  gaugeFrame = requestAnimationFrame(step)
}

watch(
  () => props.type,
  () => {
    cancelAnimationFrame(gaugeFrame)
    gaugeFrame = 0
    drawn = false
    drawStart = 0
    drawObserver?.disconnect()
    drawObserver = null
    cancelAnimationFrame(sweepFrame)
    sweepFrame = 0
  },
)
onMounted(() => {
  if (ready.value || !waits.value || !box.value) {
    ready.value = true
    return
  }
  readyObserver = new IntersectionObserver((entries) => {
    if (!entries.some((e) => e.isIntersecting)) return
    ready.value = true
    readyObserver?.disconnect()
    readyObserver = null
  })
  readyObserver.observe(box.value)
})
onBeforeUnmount(() => {
  readyObserver?.disconnect()
  drawObserver?.disconnect()
  cancelAnimationFrame(sweepFrame)
  cancelAnimationFrame(gaugeFrame)
})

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
      animations:
        draws.value || sweeps.value
          ? {
              enabled: true,
              speed: sweeps.value ? SWEEP_HIDDEN_MS : 1,
              animateGradually: { enabled: false },
              easing: 'easeOutBack',
              dynamicAnimation: { enabled: true, speed: sweeps.value ? 350 : 800 },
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
        : sweeps.value
          ? { ...props.options.chart?.events, mounted: onSweepRendered, updated: onSweepRendered }
          : gauges.value
            ? { ...props.options.chart?.events, mounted: onGaugeMounted }
            : props.options.chart?.events,
    },
    states: {
      ...props.options.states,
      hover: { filter: { type: 'none' }, ...props.options.states?.hover },
    },
    theme: { mode: dark ? 'dark' : 'light' },
    grid: { borderColor: dark ? '#3a3c3f' : '#e1e3e7', ...props.options.grid },
    legend: { fontSize: '0.75rem', ...props.options.legend },
    tooltip: {
      theme: dark ? 'dark' : 'light',
      followCursor: true,
      ...props.options.tooltip,
      custom: props.options.tooltip?.custom ?? tipHtml,
      style: { fontSize: '0.75rem', ...props.options.tooltip?.style },
    },
  }
})

type TipArgs = {
  series: (number | null)[] | (number | null)[][]
  seriesIndex: number
  dataPointIndex: number
  w: {
    config: { series: unknown[]; xaxis?: { type?: string }; tooltip?: { shared?: boolean } }
    globals: {
      labels: (string | number)[]
      categoryLabels?: (string | number)[]
      seriesNames: string[]
      seriesX: number[][]
      colors: string[]
      collapsedSeriesIndices?: number[]
    }
  }
}

const esc = (s: unknown) =>
  String(s ?? '').replace(
    /[&<>"']/g,
    (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]!,
  )

function tipHtml(opts: ApexTooltipCustomOpts): string {
  const { series, seriesIndex, dataPointIndex, w } = opts as unknown as TipArgs
  const tip = props.options.tooltip
  const yf = (tip?.y as { formatter?: (v: number) => string } | undefined)?.formatter
  const xf = (tip?.x as { formatter?: (v: number) => string } | undefined)?.formatter
  const val = (v: number | null | undefined) =>
    v === null || v === undefined || Number.isNaN(v) ? '—' : yf ? yf(v) : String(v)
  const g = w.globals
  const si = Math.max(0, seriesIndex)
  const box = (name: string, body: string) =>
    `<div class="dtw-tip">${name ? `<span class="dtw-tip-name">${esc(name)}</span>` : ''}${body}</div>`
  const one = (name: string, v: number | null | undefined) =>
    box(name, `<strong class="dtw-tip-value">${esc(val(v))}</strong>`)
  const flat = series as (number | null)[]
  const grid = series as (number | null)[][]
  if (props.type === 'donut' || props.type === 'polarArea' || props.type === 'radialBar')
    return one(String(g.labels[si] ?? ''), flat[si])
  if (props.type === 'treemap') {
    const p = (w.config.series[si] as { data?: { x?: unknown; y?: number }[] })?.data?.[
      dataPointIndex
    ]
    return one(String(p?.x ?? ''), p?.y)
  }
  const x =
    w.config.xaxis?.type === 'datetime'
      ? xf
        ? xf(g.seriesX[si]?.[dataPointIndex] ?? 0)
        : ''
      : String((g.categoryLabels?.length ? g.categoryLabels : g.labels)[dataPointIndex] ?? '')
  const shown = g.seriesNames
    .map((n, i) => ({ n, i }))
    .filter(({ i }) => !g.collapsedSeriesIndices?.includes(i))
  const shared = (props.type === 'line' || props.type === 'area') && shown.length > 1
  if (shared)
    return box(
      x,
      shown
        .map(
          ({ n, i }) =>
            `<span class="dtw-tip-row"><i style="background:${esc(g.colors[i])}"></i>${esc(n)}<strong>${esc(val(grid[i]?.[dataPointIndex]))}</strong></span>`,
        )
        .join(''),
    )
  const name = shown.length > 1 ? `${x}・${g.seriesNames[si] ?? ''}` : x
  return one(name, grid[si]?.[dataPointIndex])
}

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

let pointerX = 0
let tipObserver: MutationObserver | null = null
function trackPointer(e: MouseEvent) {
  pointerX = e.clientX
}
function keepTipInside(tt: HTMLElement) {
  const parent = tt.offsetParent as HTMLElement | null
  if (!parent || !box.value) return
  const p = parent.getBoundingClientRect()
  const b = box.value.getBoundingClientRect()
  const width = tt.offsetWidth
  const left = parseFloat(tt.style.left)
  if (Number.isNaN(left)) return
  const min = b.left - p.left + 4
  const max = b.right - p.left - width - 4
  if (min > max || (left <= max && left >= min)) return
  const flipped = pointerX - p.left - width - 12
  tt.style.left = `${Math.max(min, Math.min(max, flipped))}px`
}
function glide(tt: HTMLElement) {
  const on = tt.classList.contains('apexcharts-active')
  if (!on) tt.removeAttribute('data-positioned')
  else if (!tt.hasAttribute('data-positioned'))
    requestAnimationFrame(() => {
      if (tt.classList.contains('apexcharts-active')) tt.setAttribute('data-positioned', 'true')
    })
}
onMounted(() => {
  if (!box.value || typeof MutationObserver === 'undefined') return
  box.value.addEventListener('mousemove', trackPointer, { passive: true })
  tipObserver = new MutationObserver((records) => {
    for (const r of records)
      if (r.target instanceof HTMLElement && r.target.classList.contains('apexcharts-tooltip')) {
        keepTipInside(r.target)
        glide(r.target)
      }
  })
  tipObserver.observe(box.value, {
    subtree: true,
    attributes: true,
    attributeFilter: ['style', 'class'],
  })
})
onBeforeUnmount(() => {
  tipObserver?.disconnect()
  box.value?.removeEventListener('mousemove', trackPointer)
})
</script>

<template>
  <div
    ref="box"
    class="apex-box"
    :style="{ minHeight: typeof height === 'number' ? `${height}px` : undefined }"
  >
    <VueApexCharts
      v-if="ready"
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
