<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { vTip } from '../../lib/chartTip'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { formatNumber } from '../../lib/format'

export interface CalendarLevel {
  label: string
  color: string
  min?: number
  max?: number
}

const props = defineProps<{
  points: { date: string; value: number | null }[]
  color: string
  decimals: number
  unit: string
  label: string
  levels?: CalendarLevel[]
}>()

const DAY_MS = 86_400_000
const MAX_WEEKS = 53
const STEP_MS = 12
const CELL_IN_MS = 360
const MIN_CELL = 6
const MAX_CELL = 40
const FALLBACK_CELL = 12
const WEEKDAYS = ['日', '一', '二', '三', '四', '五', '六']
const LABEL_ROWS = [1, 3, 5]
const RAMP_STEPS = [0, 0.25, 0.5, 0.75, 1]

const reduced =
  typeof window !== 'undefined' && !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches

const taipeiDay = new Intl.DateTimeFormat('en-CA', {
  timeZone: 'Asia/Taipei',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
})
const YMD = /^(\d{4})-(\d{2})-(\d{2})$/

function dayOf(s: string): number | null {
  let m = YMD.exec(s)
  if (!m) {
    const d = new Date(s)
    if (Number.isNaN(d.getTime())) return null
    m = YMD.exec(taipeiDay.format(d))
  }
  if (!m) return null
  return Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])) / DAY_MS
}

const weekday = (day: number) => (((day + 4) % 7) + 7) % 7
const dateOf = (day: number) => new Date(day * DAY_MS)
const ymd = (day: number) => {
  const d = dateOf(day)
  return `${d.getUTCFullYear()}/${d.getUTCMonth() + 1}/${d.getUTCDate()}`
}

const fmt = (v: number) => `${formatNumber(v, props.decimals)}${props.unit ? ` ${props.unit}` : ''}`

const daily = computed(() => {
  const acc = new Map<number, { sum: number; n: number }>()
  for (const p of props.points) {
    const day = dayOf(p.date)
    if (day === null) continue
    const a = acc.get(day) ?? { sum: 0, n: 0 }
    if (p.value !== null && Number.isFinite(p.value)) {
      a.sum += p.value
      a.n++
    }
    acc.set(day, a)
  }
  return new Map([...acc].map(([day, a]) => [day, a.n ? a.sum / a.n : null]))
})

const range = computed(() => {
  const days = [...daily.value.keys()]
  if (days.length === 0) return null
  const last = Math.max(...days)
  const end = last - weekday(last) + 6
  const earliest = Math.min(...days)
  const start = Math.max(earliest - weekday(earliest), end - 6 - (MAX_WEEKS - 1) * 7)
  return { first: Math.max(earliest, start), last, start, weeks: (end + 1 - start) / 7 }
})

const weeks = computed(() => range.value?.weeks ?? 0)

const inRange = computed(() => {
  const r = range.value
  if (!r) return []
  return [...daily.value]
    .filter(([day]) => day >= r.first)
    .map(([, v]) => v)
    .filter((v): v is number => v !== null)
})

const stats = computed(() => {
  const vs = inRange.value
  if (vs.length === 0) return null
  return {
    min: Math.min(...vs),
    max: Math.max(...vs),
    mean: vs.reduce((a, b) => a + b, 0) / vs.length,
  }
})

function levelOf(v: number): CalendarLevel | null {
  const ls = props.levels
  if (!ls?.length) return null
  if (ls.every((l) => l.max === undefined)) {
    let level = ls[0]!
    for (const l of ls) if (l.min === undefined || v >= l.min) level = l
    return level
  }
  const hit = ls.find(
    (l) => (l.min === undefined || v >= l.min) && (l.max === undefined || v < l.max),
  )
  if (hit) return hit
  const first = ls[0]!
  return first.min !== undefined && v < first.min ? first : ls[ls.length - 1]!
}

function mix(t: number): string {
  const pct = Math.round(15 + Math.min(Math.max(t, 0), 1) * 85)
  return `color-mix(in srgb, ${props.color} ${pct}%, var(--surface))`
}

function fill(v: number): string {
  const level = levelOf(v)
  if (level) return level.color
  const s = stats.value
  if (!s || s.max === s.min) return mix(1)
  return mix((v - s.min) / (s.max - s.min))
}

const cells = computed(() => {
  const r = range.value
  if (!r) return []
  return Array.from({ length: r.weeks * 7 }, (_, i) => {
    const day = r.start + i
    const out = day < r.first || day > r.last
    const value = out ? null : (daily.value.get(day) ?? null)
    const when = `${ymd(day)}（${WEEKDAYS[weekday(day)]}）`
    return {
      i,
      week: Math.floor(i / 7),
      out,
      empty: !out && value === null,
      background: value === null ? undefined : fill(value),
      title: out ? undefined : `${when}：${value === null ? '沒有資料' : fmt(value)}`,
    }
  })
})

const hasEmpty = computed(() => cells.value.some((c) => c.empty))

const months = computed(() => {
  const r = range.value
  if (!r) return []
  const marks: { week: number; text: string }[] = []
  for (let w = 0; w < r.weeks; w++) {
    for (let d = 0; d < 7; d++) {
      const day = r.start + w * 7 + d
      if (day < r.first || day > r.last) continue
      const date = dateOf(day)
      if (date.getUTCDate() === 1 || (w === 0 && marks.length === 0)) {
        marks.push({ week: w, text: `${date.getUTCMonth() + 1}月` })
        break
      }
    }
  }
  if (marks.length > 1 && marks[0]!.week === 0 && marks[1]!.week < 3) marks.shift()
  return marks
})

const summary = computed(() => {
  const r = range.value
  const s = stats.value
  if (!r || !s) return `${props.label}，沒有資料`
  return `${props.label}，${ymd(r.first)}到${ymd(r.last)}，最高 ${fmt(s.max)}，最低 ${fmt(s.min)}，平均 ${fmt(s.mean)}`
})

const legendRamp = computed(() => RAMP_STEPS.map(mix))

const box = ref<HTMLElement | null>(null)
const size = ref<{ w: number; h: number } | null>(null)
let resizer: ResizeObserver | null = null
watch(
  box,
  (el) => {
    resizer?.disconnect()
    if (!el || typeof ResizeObserver === 'undefined') return
    resizer = new ResizeObserver(() => {
      const r = el.getBoundingClientRect()
      size.value = { w: r.width, h: r.height }
    })
    resizer.observe(el)
  },
  { immediate: true },
)

const rem = () =>
  typeof window === 'undefined'
    ? 16
    : parseFloat(getComputedStyle(document.documentElement).fontSize) || 16

const gap = computed(() => (cellPitch.value >= 12 ? 3 : 2))
const cellPitch = computed(() => {
  const s = size.value
  if (!s || weeks.value === 0) return FALLBACK_CELL + 3
  const base = rem()
  const byW = (s.w - 1.75 * base) / weeks.value
  const byH = s.h > 0 ? (s.h - 1.25 * base) / 7 : Infinity
  return Math.min(Math.max(Math.floor(Math.min(byW, byH)), MIN_CELL), MAX_CELL)
})
const cell = computed(() => cellPitch.value - gap.value)

const intro = ref(false)
let introTimer: number | undefined
watch(
  () => cells.value.length > 0,
  (ready) => {
    if (!ready || reduced || introTimer !== undefined) return
    intro.value = true
    introTimer = window.setTimeout(
      () => (intro.value = false),
      weeks.value * STEP_MS + CELL_IN_MS + 100,
    )
  },
  { immediate: true },
)
onBeforeUnmount(() => {
  resizer?.disconnect()
  window.clearTimeout(introTimer)
})
</script>

<template>
  <div class="calendar" role="img" :aria-label="summary">
    <div ref="box" class="plot" aria-hidden="true">
      <div
        v-if="weeks"
        class="board"
        :style="{ '--cell': `${cell}px`, '--gap': `${gap}px`, '--weeks': weeks }"
      >
        <div class="months">
          <span v-for="m in months" :key="m.week" :style="{ gridColumn: m.week + 1 }">{{
            m.text
          }}</span>
        </div>
        <div class="weekdays">
          <span v-for="r in LABEL_ROWS" :key="r" :style="{ gridRow: r + 1 }">{{
            WEEKDAYS[r]
          }}</span>
        </div>
        <div class="cells" :class="{ intro }">
          <i
            v-for="c in cells"
            :key="c.i"
            :class="{ out: c.out, empty: c.empty }"
            :style="{ background: c.background, '--w': c.week }"
            v-tip="c.title"
          ></i>
        </div>
      </div>
    </div>
    <div v-if="stats" class="legend" aria-hidden="true">
      <template v-if="levels?.length">
        <span v-for="l in levels" :key="l.label" class="key">
          <i :style="{ background: l.color }"></i>{{ l.label }}
        </span>
      </template>
      <span v-else class="key">
        {{ formatNumber(stats.min, decimals) }}
        <span class="ramp">
          <i v-for="(c, n) in legendRamp" :key="n" :style="{ background: c }"></i>
        </span>
        {{ formatNumber(stats.max, decimals) }}<template v-if="unit"> {{ unit }}</template>
      </span>
      <span v-if="hasEmpty" class="key"><i class="empty"></i>沒有資料</span>
    </div>
  </div>
</template>

<style scoped>
.calendar {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  width: 100%;
  height: 100%;
  min-height: 0;
}
.plot {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  min-height: 0;
  overflow: hidden;
}
.board {
  display: grid;
  grid-template-columns: auto auto;
  grid-template-areas:
    '. months'
    'days cells';
  gap: 0.25rem 0.375rem;
}
.months {
  display: grid;
  grid-area: months;
  grid-template-columns: repeat(var(--weeks), var(--cell));
  column-gap: var(--gap);
  height: 1rem;
  color: var(--text-muted);
  font-size: 0.6875rem;
  line-height: 1rem;
}
.months span {
  white-space: nowrap;
}
.weekdays {
  display: grid;
  grid-area: days;
  grid-template-rows: repeat(7, var(--cell));
  row-gap: var(--gap);
  color: var(--text-muted);
  font-size: 0.6875rem;
}
.weekdays span {
  display: flex;
  align-items: center;
  line-height: 1;
}
.cells {
  display: grid;
  grid-area: cells;
  grid-auto-flow: column;
  grid-template-rows: repeat(7, var(--cell));
  grid-auto-columns: var(--cell);
  gap: var(--gap);
}
.cells i {
  border-radius: max(2px, calc(var(--cell) * 0.18));
}
.cells i:hover {
  outline: 1px solid var(--text-primary);
  outline-offset: 1px;
}
.cells i.out {
  visibility: hidden;
}
.cells i.empty,
.legend i.empty {
  border: 1px dashed var(--border-strong);
  background: transparent;
}
.cells.intro i {
  animation: cell-in 0.36s ease-out both;
  animation-delay: calc(var(--w) * 12ms);
}
@keyframes cell-in {
  from {
    opacity: 0;
    transform: scale(0.4);
  }
}
@media (prefers-reduced-motion: reduce) {
  .cells.intro i {
    animation: none;
  }
}
.legend {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.25rem 0.875rem;
  color: var(--text-muted);
  font-size: var(--font-s);
  font-variant-numeric: tabular-nums;
}
.key {
  display: inline-flex;
  align-items: center;
  gap: 0.3em;
}
.legend i {
  display: inline-block;
  box-sizing: border-box;
  width: 0.75rem;
  height: 0.75rem;
  border-radius: 2px;
}
.ramp {
  display: inline-flex;
  gap: 2px;
}
</style>
