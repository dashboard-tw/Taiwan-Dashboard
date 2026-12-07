<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { vTip } from '../../lib/chartTip'
import { computed, ref } from 'vue'
import { useSeen } from '../../composables/useSeen'
import { formatNumber } from '../../lib/format'

const props = defineProps<{
  rows: { name: string; data: (number | null)[] }[]
  columns: string[]
  decimals: number
  unit: string
  label: string
}>()

const ROW = 13.5
const TOP = 20
const LEFT = 128
const RIGHT = 212

function ranks(col: number): Map<string, number> {
  const list = props.rows
    .map((r) => ({ name: r.name, v: r.data[col] }))
    .filter((r): r is { name: string; v: number } => typeof r.v === 'number')
    .sort((a, b) => b.v - a.v)
  return new Map(list.map((r, i) => [r.name, i + 1]))
}

const items = computed(() => {
  const a = ranks(0)
  const b = ranks(1)
  return props.rows
    .filter((r) => a.has(r.name) && b.has(r.name))
    .map((r) => {
      const from = a.get(r.name)!
      const to = b.get(r.name)!
      return {
        name: r.name,
        from,
        to,
        before: r.data[0] as number,
        after: r.data[1] as number,
        move: from - to,
      }
    })
})
const count = computed(() => items.value.length)
const height = computed(() => TOP + count.value * ROW + 4)
const y = (rank: number) => TOP + (rank - 0.5) * ROW

function color(move: number): string {
  if (move > 0) return '#2563eb'
  if (move < 0) return '#ea580c'
  return 'var(--text-muted)'
}
function fmt(v: number): string {
  return `${formatNumber(v, props.decimals)}${props.unit ? ` ${props.unit}` : ''}`
}
function title(i: (typeof items.value)[number]): string {
  const how = i.move > 0 ? `上升 ${i.move} 名` : i.move < 0 ? `下降 ${-i.move} 名` : '名次不變'
  return `${i.name}：${props.columns[0]}第 ${i.from} 名 ${fmt(i.before)}，${props.columns[1]}第 ${i.to} 名 ${fmt(i.after)}，${how}`
}
const summary = computed(() => {
  const up = [...items.value].sort((a, b) => b.move - a.move)[0]
  const down = [...items.value].sort((a, b) => a.move - b.move)[0]
  const parts = []
  if (up && up.move > 0) parts.push(`${up.name}上升最多，${up.move} 名`)
  if (down && down.move < 0) parts.push(`${down.name}下降最多，${-down.move} 名`)
  return parts.join('。')
})

const active = ref<string | null>(null)
const root = ref<HTMLElement | null>(null)
const ready = useSeen(root)
</script>

<template>
  <div ref="root" class="rank">
    <svg
      :viewBox="`0 0 340 ${height}`"
      :class="{ ready, focus: active !== null }"
      role="img"
      :aria-label="`${label}：${summary || '名次沒有變化'}`"
    >
      <text :x="LEFT - 6" y="12" text-anchor="end" class="head">{{ columns[0] }}</text>
      <text :x="RIGHT + 6" y="12" class="head">{{ columns[1] }}</text>
      <g
        v-for="(i, n) in items"
        :key="i.name"
        v-tip="title(i)"
        class="row"
        :class="{ on: active === i.name }"
        @mouseenter="active = i.name"
        @mouseleave="active = null"
      >
        <text :x="LEFT - 8" :y="y(i.from) + 4" text-anchor="end">
          <tspan class="no">{{ i.from }}</tspan>
          {{ i.name }}
        </text>
        <line
          :x1="LEFT"
          :y1="y(i.from)"
          :x2="RIGHT"
          :y2="y(i.to)"
          :stroke="color(i.move)"
          :style="{ transitionDelay: `${n * 25}ms` }"
          pathLength="1"
        />
        <circle :cx="LEFT" :cy="y(i.from)" r="2.6" :fill="color(i.move)" />
        <circle :cx="RIGHT" :cy="y(i.to)" r="2.6" :fill="color(i.move)" />
        <text :x="RIGHT + 8" :y="y(i.to) + 4">
          <tspan class="no">{{ i.to }}</tspan>
          {{ i.name }}
        </text>
      </g>
    </svg>
    <p class="legend">
      <span><i style="background: #2563eb"></i>名次上升</span>
      <span><i style="background: #ea580c"></i>名次下降</span>
      <span>數值高的排前面</span>
    </p>
  </div>
</template>

<style scoped>
.rank {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow-y: auto;
  scrollbar-width: thin;
}
svg {
  flex: none;
  width: 100%;
  max-width: 28rem;
  margin: 0 auto;
  font-size: 0.65625rem;
}
text {
  fill: var(--text-secondary);
}
.head {
  fill: var(--text-muted);
  font-size: 0.625rem;
}
.no {
  fill: var(--text-muted);
  font-variant-numeric: tabular-nums;
}
line {
  stroke-width: 1.6;
  stroke-dasharray: 1;
  stroke-dashoffset: 1;
  transition: stroke-dashoffset 0.6s ease-out;
}
.ready line {
  stroke-dashoffset: 0;
}
.row {
  cursor: default;
  transition: opacity 0.15s;
}
.focus .row:not(.on) {
  opacity: 0.25;
}
.row.on line {
  stroke-width: 2.6;
}
.row.on text {
  fill: var(--text-primary);
  font-weight: 700;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 0.9rem;
  justify-content: center;
  margin: 4px 0 0;
  color: var(--text-muted);
  font-size: 0.6875rem;
}
.legend i {
  display: inline-block;
  width: 0.7rem;
  height: 0.2rem;
  margin-right: 0.3rem;
  vertical-align: middle;
  border-radius: 1px;
}
@media (prefers-reduced-motion: reduce) {
  line {
    stroke-dashoffset: 0;
    transition: none;
  }
}
</style>
