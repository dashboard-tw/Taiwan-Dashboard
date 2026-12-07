<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { vTip } from '../../lib/chartTip'
import { computed, onMounted, ref } from 'vue'
import { formatNumber } from '../../lib/format'

const props = defineProps<{
  rows: { name: string; data: (number | null)[] }[]
  columns: string[]
  colors: string[]
  decimals: number
  unit: string
  label: string
}>()

const C = 120
const total = computed(() =>
  props.rows.reduce((a, r) => a + r.data.reduce<number>((b, v) => b + Math.max(0, v ?? 0), 0), 0),
)
function arc(r0: number, r1: number, a0: number, a1: number): string {
  const big = a1 - a0 > Math.PI ? 1 : 0
  const p = (r: number, a: number) => `${C + r * Math.sin(a)},${C - r * Math.cos(a)}`
  if (a1 - a0 >= Math.PI * 2 - 1e-6) a1 = a0 + Math.PI * 2 - 1e-4
  return `M${p(r1, a0)}A${r1},${r1} 0 ${big} 1 ${p(r1, a1)}L${p(r0, a1)}A${r0},${r0} 0 ${big} 0 ${p(r0, a0)}Z`
}
const fmt = (v: number) => `${formatNumber(v, props.decimals)}${props.unit}`
const segments = computed(() => {
  const inner: {
    d: string
    color: string
    title: string
    label: string
    mid: number
    span: number
  }[] = []
  const outer: { d: string; color: string; opacity: number; title: string }[] = []
  if (!total.value) return { inner, outer }
  let a = 0
  props.rows.forEach((r, ri) => {
    const sum = r.data.reduce<number>((b, v) => b + Math.max(0, v ?? 0), 0)
    const span = (sum / total.value) * Math.PI * 2
    const color = props.colors[ri % props.colors.length]!
    inner.push({
      d: arc(38, 76, a, a + span),
      color,
      title: `${r.name}：${fmt(sum)}`,
      label: r.name,
      mid: a + span / 2,
      span,
    })
    let b = a
    r.data.forEach((v, ci) => {
      const s = (Math.max(0, v ?? 0) / total.value) * Math.PI * 2
      if (s > 0)
        outer.push({
          d: arc(79, 112, b, b + s),
          color,
          opacity: 0.85 - (ci / Math.max(1, props.columns.length)) * 0.55,
          title: `${r.name}・${props.columns[ci]}：${fmt(v ?? 0)}`,
        })
      b += s
    })
    a += span
  })
  return { inner, outer }
})
const summary = computed(
  () => `${props.label}：${segments.value.inner.map((s) => s.title).join('，')}`,
)

const ready = ref(false)
onMounted(() => requestAnimationFrame(() => (ready.value = true)))
</script>

<template>
  <figure class="sunburst">
    <svg viewBox="0 0 240 240" :class="{ ready }" role="img" :aria-label="summary">
      <g class="ring outer">
        <path
          v-for="(s, i) in segments.outer"
          :key="`o${i}`"
          v-tip="s.title"
          :d="s.d"
          :style="{ fill: s.color, fillOpacity: s.opacity }"
        />
      </g>
      <g class="ring inner">
        <path
          v-for="(s, i) in segments.inner"
          :key="`i${i}`"
          v-tip="s.title"
          :d="s.d"
          :style="{ fill: s.color }"
        />
      </g>
      <text x="120" y="116" text-anchor="middle" class="t">總合</text>
      <text x="120" y="132" text-anchor="middle" class="v">
        {{ formatNumber(total, decimals) }}
      </text>
    </svg>
    <ul class="legend">
      <li v-for="s in segments.inner" :key="s.label">
        <i :style="{ background: s.color }"></i>{{ s.title }}
      </li>
    </ul>
    <p class="note">外圈依序是{{ columns.join('、') }}</p>
  </figure>
</template>

<style scoped>
.sunburst {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.3rem;
  height: 100%;
  margin: 0;
}
svg {
  display: block;
  flex: 1;
  width: 100%;
  min-height: 0;
}
path {
  stroke: var(--surface);
  stroke-width: 1.5;
}
.ring {
  transform-origin: 120px 120px;
  opacity: 0;
  transform: rotate(-60deg) scale(0.7);
  transition:
    transform 0.6s ease-out,
    opacity 0.6s ease-out;
}
.ring.outer {
  transition-delay: 0.2s;
}
.ready .ring {
  opacity: 1;
  transform: none;
}
.t {
  fill: var(--text-secondary);
  font-size: 0.6875rem;
}
.v {
  fill: var(--text-primary);
  font-size: 0.875rem;
  font-weight: 600;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.15rem 0.75rem;
  margin: 0;
  padding: 0;
  list-style: none;
  color: var(--text-secondary);
  font-size: 0.75rem;
}
.legend i {
  display: inline-block;
  width: 0.7rem;
  height: 0.7rem;
  margin-right: 0.3rem;
  border-radius: 2px;
  vertical-align: -1px;
}
.note {
  margin: 0;
  color: var(--text-secondary);
  font-size: 0.75rem;
}
@media (prefers-reduced-motion: reduce) {
  .ring,
  .ready .ring {
    opacity: 1;
    transform: none;
    transition: none;
  }
}
</style>
