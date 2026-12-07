<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { vTip } from '../../lib/chartTip'
import { computed, onMounted, ref } from 'vue'
import { formatNumber } from '../../lib/format'
import { levelIn, type Level } from '../../lib/levels'

const props = defineProps<{
  rows: { name: string; data: (number | null)[] }[]
  columns: string[]
  color: string
  decimals: number
  unit: string
  label: string
  total?: string
  levels?: Level[]
}>()

const values = computed(() =>
  props.rows.flatMap((r) => r.data).filter((v): v is number => v !== null),
)
const min = computed(() => (values.value.length ? Math.min(...values.value) : 0))
const max = computed(() => (values.value.length ? Math.max(...values.value) : 0))
const showText = computed(() => {
  const widest = Math.max(0, ...values.value.map((v) => formatNumber(v, props.decimals).length))
  return props.columns.length * (widest + 1) <= 64
})
function labelWidth(text: string): number {
  let w = 0.6
  for (const ch of text) w += ch.charCodeAt(0) > 255 ? 1 : 0.6
  return w
}
const labelStep = computed(() => {
  const widest = Math.max(0, ...props.columns.map(labelWidth))
  return Math.max(1, Math.ceil((props.columns.length * widest) / 26))
})

function share(v: number | null): number {
  if (v === null) return 0
  if (max.value === min.value) return 70
  return Math.round(12 + ((v - min.value) / (max.value - min.value)) * 83)
}
const shownLevels = computed(() => {
  const ls = props.levels
  if (!ls?.length || !values.value.length) return []
  const lo = ls.indexOf(levelIn(ls, min.value))
  const hi = ls.indexOf(levelIn(ls, max.value))
  return ls.slice(lo, hi + 1)
})
function cellStyle(v: number | null, col: number, row: number) {
  if (props.levels?.length && v !== null) {
    const l = levelIn(props.levels, v)
    return {
      background: l.color,
      color: l.ink ?? '#ffffff',
      animationDelay: `${col * 30 + row * 10}ms`,
    }
  }
  return {
    background:
      v === null
        ? 'transparent'
        : `color-mix(in srgb, ${props.color} ${share(v)}%, var(--surface))`,
    color: share(v) > 55 ? '#ffffff' : 'var(--text-primary)',
    animationDelay: `${col * 30 + row * 10}ms`,
  }
}
function title(row: string, col: string, v: number | null): string {
  return `${row}・${col}：${v === null ? '沒有資料' : formatNumber(v, props.decimals)}${v !== null && props.unit ? ` ${props.unit}` : ''}`
}

const ready = ref(false)
onMounted(() => requestAnimationFrame(() => (ready.value = true)))
</script>

<template>
  <div class="heat">
    <p v-if="total" class="total">
      總合 <strong>{{ total }}</strong>
    </p>
    <table :class="{ ready }">
      <caption class="visually-hidden">
        {{
          label
        }}
      </caption>
      <thead>
        <tr>
          <td></td>
          <th
            v-for="(c, i) in columns"
            :key="c"
            scope="col"
            :class="{ minor: i % labelStep !== 0 }"
          >
            {{ c }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(r, ri) in rows" :key="r.name">
          <th scope="row">{{ r.name }}</th>
          <td
            v-for="(v, ci) in r.data"
            :key="ci"
            v-tip="title(r.name, columns[ci] ?? '', v)"
            :style="cellStyle(v, ci, ri)"
            :class="{ none: v === null }"
          >
            <span v-if="showText && v !== null">{{ formatNumber(v, decimals) }}</span>
            <span v-else class="visually-hidden">{{ formatNumber(v, decimals) }}</span>
          </td>
        </tr>
      </tbody>
    </table>
    <div v-if="shownLevels.length" class="scale" aria-hidden="true">
      <span v-for="l in shownLevels" :key="l.label" class="key">
        <b :style="{ background: l.color }"></b>{{ l.label }}
      </span>
    </div>
    <div v-else class="scale" aria-hidden="true">
      <span>{{ formatNumber(min, decimals) }}</span>
      <i
        :style="{
          background: `linear-gradient(90deg, color-mix(in srgb, ${color} 12%, var(--surface)), ${color})`,
        }"
      ></i>
      <span>{{ formatNumber(max, decimals) }}{{ unit ? ` ${unit}` : '' }}</span>
    </div>
  </div>
</template>

<style scoped>
.heat {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow-x: hidden;
  overflow-y: auto;
  scrollbar-width: thin;
}
table {
  width: 100%;
  border-collapse: separate;
  border-spacing: 2px;
  table-layout: fixed;
  font-size: 0.6875rem;
}
thead th {
  overflow: visible;
  color: var(--text-muted);
  font-weight: 400;
  text-align: center;
  white-space: nowrap;
}
tbody th {
  width: 3.6rem;
  padding-right: 4px;
  overflow: hidden;
  color: var(--text-secondary);
  font-weight: 400;
  text-align: right;
  white-space: nowrap;
  text-overflow: ellipsis;
}
thead th.minor {
  color: transparent;
}
thead td {
  width: 3.6rem;
}
tbody td {
  height: 1.5rem;
  border-radius: 2px;
  text-align: center;
  font-variant-numeric: tabular-nums;
  opacity: 0;
  transform: scale(0.5);
}
tbody td.none {
  outline: 1px dashed var(--border);
  outline-offset: -1px;
}
.ready tbody td {
  animation: cell-in 0.32s ease-out forwards;
}
@keyframes cell-in {
  to {
    opacity: 1;
    transform: scale(1);
  }
}
@media (prefers-reduced-motion: reduce) {
  tbody td,
  .ready tbody td {
    opacity: 1;
    transform: none;
    animation: none;
  }
}
.total {
  margin: 0 0 0.25rem;
  color: var(--text-secondary);
  font-size: 0.75rem;
}
.total strong {
  margin-left: 0.25rem;
  color: var(--text-primary);
  font-size: 1rem;
  font-weight: 500;
}
.scale {
  display: flex;
  align-items: center;
  gap: 6px;
  justify-content: flex-end;
  margin-top: 6px;
  color: var(--text-muted);
  font-size: 0.6875rem;
}
.key {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.key b {
  width: 0.65rem;
  height: 0.65rem;
  border-radius: 2px;
}
.scale i {
  width: 6rem;
  height: 0.5rem;
  border-radius: 2px;
}
</style>
