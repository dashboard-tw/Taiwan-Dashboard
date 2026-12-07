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

const clipId = `sankey-${Math.random().toString(36).slice(2, 8)}`
const W = 340
const H = 240
const X0 = 96
const X1 = 236
const NODE = 8
const GAP = 8

const val = (v: number | null | undefined) => Math.max(0, v ?? 0)
const leftTotals = computed(() =>
  props.rows.map((r) => r.data.reduce<number>((a, v) => a + val(v), 0)),
)
const rightTotals = computed(() =>
  props.columns.map((_, ci) => props.rows.reduce((a, r) => a + val(r.data[ci]), 0)),
)
const total = computed(() => leftTotals.value.reduce((a, b) => a + b, 0))
const scale = computed(() => {
  const n = Math.max(props.rows.length, props.columns.length)
  return total.value ? (H - GAP * (n - 1) - 8) / total.value : 0
})
function stack(totals: number[]) {
  const nodes: { y: number; h: number }[] = []
  let y = 4
  for (const t of totals) {
    const h = Math.max(1.5, t * scale.value)
    nodes.push({ y, h })
    y += h + GAP
  }
  return nodes
}
const left = computed(() => stack(leftTotals.value))
const right = computed(() => stack(rightTotals.value))
const fmt = (v: number) => formatNumber(v, props.decimals)
function labelYs(nodes: { y: number; h: number }[]): number[] {
  const ys: number[] = []
  for (const n of nodes) {
    const want = n.y + n.h / 2 + 4
    ys.push(Math.max(want, (ys[ys.length - 1] ?? -Infinity) + 12))
  }
  return ys
}
const leftLabels = computed(() => labelYs(left.value))
const rightLabels = computed(() => labelYs(right.value))

const links = computed(() => {
  const out: { d: string; color: string; title: string }[] = []
  const usedR = right.value.map(() => 0)
  props.rows.forEach((r, ri) => {
    let usedL = 0
    r.data.forEach((v, ci) => {
      const w = val(v) * scale.value
      if (w <= 0) return
      const y0 = left.value[ri]!.y + usedL
      const y1 = right.value[ci]!.y + usedR[ci]!
      usedL += w
      usedR[ci]! += w
      const a = X0 + NODE
      const b = X1
      const m = (a + b) / 2
      out.push({
        d: `M${a},${y0}C${m},${y0} ${m},${y1} ${b},${y1}L${b},${y1 + w}C${m},${y1 + w} ${m},${y0 + w} ${a},${y0 + w}Z`,
        color: props.colors[ri % props.colors.length]!,
        title: `${r.name} → ${props.columns[ci]}：${fmt(val(v))}${props.unit}`,
      })
    })
  })
  return out
})
const summary = computed(() => `${props.label}：${links.value.map((l) => l.title).join('，')}`)

const ready = ref(false)
onMounted(() => requestAnimationFrame(() => (ready.value = true)))
</script>

<template>
  <figure class="sankey">
    <svg :viewBox="`0 0 ${W} ${H}`" :class="{ ready }" role="img" :aria-label="summary">
      <defs>
        <clipPath :id="clipId">
          <rect class="wipe" x="0" y="0" :height="H" :width="W" />
        </clipPath>
      </defs>
      <g :clip-path="`url(#${clipId})`">
        <path
          v-for="(l, i) in links"
          :key="i"
          v-tip="l.title"
          :d="l.d"
          class="link"
          :style="{ fill: l.color }"
        />
      </g>
      <g v-for="(r, ri) in rows" :key="r.name">
        <rect
          :x="X0"
          :y="left[ri]!.y"
          :width="NODE"
          :height="left[ri]!.h"
          :style="{ fill: colors[ri % colors.length] }"
        />
        <text :x="X0 - 5" :y="leftLabels[ri]" text-anchor="end">
          {{ r.name }}
          <tspan class="n">{{ fmt(leftTotals[ri]!) }}</tspan>
        </text>
      </g>
      <g v-for="(c, ci) in columns" :key="c">
        <rect :x="X1" :y="right[ci]!.y" :width="NODE" :height="right[ci]!.h" class="right" />
        <text :x="X1 + NODE + 5" :y="rightLabels[ci]">
          {{ c }}
          <tspan class="n">{{ fmt(rightTotals[ci]!) }}</tspan>
        </text>
      </g>
    </svg>
  </figure>
</template>

<style scoped>
.sankey {
  display: flex;
  align-items: center;
  height: 100%;
  margin: 0;
}
svg {
  display: block;
  width: 100%;
  max-height: 100%;
  overflow: visible;
  font-size: 0.625rem;
}
text {
  fill: var(--text-secondary);
}
.n {
  fill: var(--text-primary);
  font-weight: 600;
}
.right {
  fill: var(--text-secondary);
}
.link {
  fill-opacity: 0.45;
}
.link:hover {
  fill-opacity: 0.75;
}
.wipe {
  transform: scaleX(0);
  transform-origin: 0 0;
  transition: transform 0.8s ease-out;
}
.ready .wipe {
  transform: none;
}
@media (prefers-reduced-motion: reduce) {
  .wipe,
  .ready .wipe {
    transform: none;
    transition: none;
  }
}
</style>
