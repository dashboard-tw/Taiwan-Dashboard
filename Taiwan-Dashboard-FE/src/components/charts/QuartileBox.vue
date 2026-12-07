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
  items: { label: string; value: number | null }[]
  color: string
  decimals: number
  unit: string
  label: string
}>()

const W = 320
const L = 16
const R = 304
const sorted = computed(() =>
  props.items
    .filter((i): i is { label: string; value: number } => i.value !== null)
    .sort((a, b) => a.value - b.value),
)
function quantile(p: number): number {
  const v = sorted.value.map((i) => i.value)
  if (!v.length) return 0
  const pos = (v.length - 1) * p
  const lo = Math.floor(pos)
  const hi = Math.ceil(pos)
  return v[lo]! + (v[hi]! - v[lo]!) * (pos - lo)
}
const stats = computed(() => ({
  min: quantile(0),
  q1: quantile(0.25),
  med: quantile(0.5),
  q3: quantile(0.75),
  max: quantile(1),
}))
function x(v: number): number {
  const { min, max } = stats.value
  return max === min ? (L + R) / 2 : L + ((v - min) / (max - min)) * (R - L)
}
const dots = computed(() => {
  const placed: { cx: number; cy: number; label: string; value: number }[] = []
  for (const i of sorted.value) {
    const cx = x(i.value)
    let row = 0
    while (placed.some((p) => Math.abs(p.cx - cx) < 9 && p.cy === 124 + row * 9)) row++
    placed.push({ cx, cy: 124 + row * 9, label: i.label, value: i.value })
  }
  return placed
})
const height = computed(() => Math.max(150, ...dots.value.map((d) => d.cy + 12)))
const fmt = (v: number) => formatNumber(v, props.decimals)
const lowest = computed(() => sorted.value[0])
const highest = computed(() => sorted.value[sorted.value.length - 1])
const summary = computed(
  () =>
    `${props.label}：最小 ${fmt(stats.value.min)}，第一四分位 ${fmt(stats.value.q1)}，中位數 ${fmt(stats.value.med)}，第三四分位 ${fmt(stats.value.q3)}，最大 ${fmt(stats.value.max)}${props.unit}`,
)

const ready = ref(false)
onMounted(() => requestAnimationFrame(() => (ready.value = true)))
</script>

<template>
  <figure class="quartile">
    <svg :viewBox="`0 0 ${W} ${height}`" :class="{ ready }" role="img" :aria-label="summary">
      <line :x1="x(stats.min)" :x2="x(stats.max)" y1="70" y2="70" class="whisker" />
      <line :x1="x(stats.min)" :x2="x(stats.min)" y1="60" y2="80" class="whisker" />
      <line :x1="x(stats.max)" :x2="x(stats.max)" y1="60" y2="80" class="whisker" />
      <g class="box" :style="{ transformOrigin: `${x(stats.med)}px 70px` }">
        <rect
          :x="x(stats.q1)"
          y="50"
          :width="Math.max(1, x(stats.q3) - x(stats.q1))"
          height="40"
          rx="3"
          :style="{ fill: color }"
        />
        <line :x1="x(stats.med)" :x2="x(stats.med)" y1="46" y2="94" class="median" />
      </g>
      <text :x="x(stats.med)" y="108" text-anchor="middle" class="em">
        中位數 {{ fmt(stats.med) }}
      </text>
      <text v-if="lowest" :x="x(stats.min)" y="24" text-anchor="start">
        {{ lowest.label }} {{ fmt(stats.min) }}
      </text>
      <text v-if="highest" :x="x(stats.max)" y="24" text-anchor="end">
        {{ highest.label }} {{ fmt(stats.max) }}
      </text>
      <circle
        v-for="(d, i) in dots"
        :key="d.label"
        v-tip="`${d.label}：${fmt(d.value)}${unit}`"
        :cx="d.cx"
        :cy="d.cy"
        r="3.6"
        class="dot"
        :style="{ fill: color, animationDelay: `${300 + i * 20}ms` }"
      />
    </svg>
    <dl class="stats">
      <div>
        <dt>第一四分位</dt>
        <dd>{{ fmt(stats.q1) }}</dd>
      </div>
      <div>
        <dt>中位數</dt>
        <dd>{{ fmt(stats.med) }}</dd>
      </div>
      <div>
        <dt>第三四分位</dt>
        <dd>{{ fmt(stats.q3) }}</dd>
      </div>
    </dl>
  </figure>
</template>

<style scoped>
.quartile {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 0.5rem;
  height: 100%;
  margin: 0;
}
svg {
  display: block;
  width: 100%;
  max-height: 80%;
  overflow: visible;
  font-size: 0.6875rem;
}
text {
  fill: var(--text-secondary);
}
text.em {
  fill: var(--text-primary);
  font-weight: 600;
}
.whisker {
  stroke: var(--text-secondary);
  stroke-width: 1.5;
}
.median {
  stroke: var(--text-primary);
  stroke-width: 3;
}
.box rect {
  opacity: 0.75;
}
.box {
  transform: scaleX(0);
  transition: transform 0.5s ease-out;
}
.ready .box {
  transform: none;
}
.dot {
  opacity: 0;
}
.ready .dot {
  animation: show 0.25s ease-out forwards;
}
@keyframes show {
  to {
    opacity: 0.9;
  }
}
.stats {
  display: flex;
  justify-content: space-around;
  margin: 0;
}
.stats div {
  text-align: center;
}
.stats dt {
  color: var(--text-secondary);
  font-size: 0.75rem;
}
.stats dd {
  margin: 0;
  font-size: 1rem;
  font-weight: 500;
}
@media (prefers-reduced-motion: reduce) {
  .box,
  .ready .box {
    transform: none;
    transition: none;
  }
  .dot,
  .ready .dot {
    opacity: 0.9;
    animation: none;
  }
}
</style>
