<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useSeen } from '../../composables/useSeen'
import { formatNumber } from '../../lib/format'

const props = defineProps<{
  series: { name: string; data: { x: number; y: number | null }[] }[]
  decimals: number
  unit: string
  label: string
  color: string
}>()

const W = 100
const H = 32

const cells = computed(() =>
  props.series.map((s) => {
    const pts = s.data.filter((p): p is { x: number; y: number } => typeof p.y === 'number')
    const ys = pts.map((p) => p.y)
    const lo = Math.min(...ys)
    const hi = Math.max(...ys)
    const x0 = pts[0]?.x ?? 0
    const x1 = pts[pts.length - 1]?.x ?? 1
    const px = (x: number) => (x1 === x0 ? W / 2 : ((x - x0) / (x1 - x0)) * W)
    const py = (v: number) => (hi === lo ? H / 2 : H - 3 - ((v - lo) / (hi - lo)) * (H - 6))
    const line = pts.map((p) => `${px(p.x).toFixed(1)},${py(p.y).toFixed(1)}`).join(' ')
    const last = pts[pts.length - 1]
    const first = pts[0]
    const change =
      first && last && first.y !== 0 ? ((last.y - first.y) / Math.abs(first.y)) * 100 : null
    return {
      name: s.name,
      line,
      area: pts.length ? `0,${H} ${line} ${W},${H}` : '',
      end: last ? { x: px(last.x), y: py(last.y) } : null,
      last: last?.y ?? null,
      change,
    }
  }),
)

function fmt(v: number | null): string {
  return v === null ? '—' : formatNumber(v, props.decimals)
}
function changeText(c: number | null): string {
  if (c === null || !Number.isFinite(c)) return ''
  return `${c > 0 ? '+' : ''}${formatNumber(c, 0)}%`
}

const root = ref<HTMLElement | null>(null)
const ready = useSeen(root)
</script>

<template>
  <div ref="root" class="multiples">
    <ul :class="{ ready }" :aria-label="label">
      <li v-for="(c, i) in cells" :key="c.name" :style="{ '--d': `${i * 30}ms` }">
        <span class="name">{{ c.name }}</span>
        <span class="val">{{ fmt(c.last) }}</span>
        <svg :viewBox="`0 0 ${W} ${H}`" preserveAspectRatio="none" aria-hidden="true">
          <polygon :points="c.area" :fill="color" class="area" />
          <polyline :points="c.line" :stroke="color" pathLength="1" />
          <circle
            v-if="c.end"
            :cx="c.end.x"
            :cy="c.end.y"
            r="2"
            :fill="color"
            vector-effect="non-scaling-stroke"
          />
        </svg>
        <span class="chg" :class="{ up: (c.change ?? 0) > 0, down: (c.change ?? 0) < 0 }">{{
          changeText(c.change)
        }}</span>
        <span class="visually-hidden"
          >最新 {{ fmt(c.last) }}{{ unit }}，和第一期比
          {{ changeText(c.change) || '沒有變化' }}</span
        >
      </li>
    </ul>
    <p class="note">每格用各自的刻度。數字是最新一期，百分比是和第一期比。</p>
  </div>
</template>

<style scoped>
.multiples {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow-y: auto;
  scrollbar-width: thin;
}
ul {
  display: grid;
  flex: 1;
  grid-template-columns: repeat(auto-fill, minmax(5.6rem, 1fr));
  grid-auto-rows: minmax(4.6rem, 1fr);
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: grid;
  grid-template-columns: 1fr auto;
  grid-template-rows: auto minmax(1.9rem, 1fr) auto;
  padding: 4px 6px 3px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  font-size: 0.6875rem;
}
.name {
  color: var(--text-secondary);
  white-space: nowrap;
}
.val {
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}
svg {
  grid-column: 1 / -1;
  width: 100%;
  height: 100%;
  overflow: visible;
}
polyline {
  fill: none;
  stroke-width: 1.4;
  vector-effect: non-scaling-stroke;
  stroke-dasharray: 1;
  stroke-dashoffset: 1;
}
.area {
  opacity: 0;
}
.ready polyline {
  animation: draw 0.7s ease-out var(--d) forwards;
}
.ready .area {
  animation: fade 0.5s ease-out calc(var(--d) + 0.4s) forwards;
}
@keyframes draw {
  to {
    stroke-dashoffset: 0;
  }
}
@keyframes fade {
  to {
    opacity: 0.12;
  }
}
.chg {
  grid-column: 1 / -1;
  color: var(--text-muted);
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.chg.up {
  color: #2563eb;
}
.chg.down {
  color: #ea580c;
}
.note {
  margin: 6px 0 0;
  color: var(--text-muted);
  font-size: 0.6875rem;
}
@media (prefers-reduced-motion: reduce) {
  polyline,
  .ready polyline {
    stroke-dashoffset: 0;
    animation: none;
  }
  .area,
  .ready .area {
    opacity: 0.12;
    animation: none;
  }
}
</style>
