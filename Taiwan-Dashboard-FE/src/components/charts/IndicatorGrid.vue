<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useSeen } from '../../composables/useSeen'
import { formatNumber } from '../../lib/format'
import type { Level } from '../../lib/levels'

const props = defineProps<{
  items: { label: string; value: number | null }[]
  levels: Level[]
  levelOf: (v: number) => Level
  decimals: number
  unit: string
  label: string
}>()

const rows = computed(() =>
  props.items
    .filter((i): i is { label: string; value: number } => i.value !== null)
    .map((i) => ({
      ...i,
      level: props.levels.findIndex((l) => l.label === props.levelOf(i.value).label),
    }))
    .sort((a, b) => b.level - a.level || b.value - a.value),
)
const used = computed(() => {
  const seen = new Set(rows.value.map((r) => r.level))
  return props.levels.map((l, i) => ({ ...l, i })).filter((l) => seen.has(l.i))
})

const root = ref<HTMLElement | null>(null)
const ready = useSeen(root)
</script>

<template>
  <div ref="root" class="indicator">
    <ul class="legend">
      <li v-for="l in used" :key="l.label">
        <i :style="{ background: l.color }"></i>{{ l.label }}
      </li>
    </ul>
    <table :class="{ ready }">
      <caption class="visually-hidden">
        {{
          label
        }}
      </caption>
      <thead>
        <tr>
          <th scope="col"><span class="visually-hidden">縣市</span></th>
          <th v-for="l in used" :key="l.label" scope="col">
            <i class="swatch" :style="{ background: l.color }" aria-hidden="true"></i>
            <span class="visually-hidden">{{ l.label }}</span>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(r, ri) in rows" :key="r.label">
          <th scope="row">{{ r.label }}</th>
          <td v-for="l in used" :key="l.label">
            <span
              v-if="l.i === r.level"
              class="dot"
              :style="{ '--c': l.color, animationDelay: `${ri * 25}ms` }"
              >{{ formatNumber(r.value, decimals) }}</span
            >
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.indicator {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  height: 100%;
  overflow-y: auto;
  scrollbar-width: thin;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 0.2rem 0.75rem;
  margin: 0;
  padding: 0;
  list-style: none;
  color: var(--text-secondary);
  font-size: 0.75rem;
}
.legend i,
.swatch {
  display: inline-block;
  width: 0.7rem;
  height: 0.7rem;
  margin-right: 0.3rem;
  border-radius: 2px;
  vertical-align: -1px;
}
.swatch {
  margin: 0;
}
table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  font-size: 0.75rem;
}
thead th {
  padding-bottom: 0.2rem;
  font-weight: 400;
}
thead th:first-child {
  width: 3.5rem;
}
tbody th {
  padding-right: 0.4rem;
  color: var(--text-secondary);
  font-weight: 400;
  text-align: right;
  white-space: nowrap;
}
tbody td {
  height: 1.5rem;
  border-left: 1px solid var(--border);
  text-align: center;
}
.dot {
  display: inline-block;
  min-width: 2.2rem;
  padding: 0.05rem 0.3rem;
  border: 2px solid var(--c);
  border-radius: 999px;
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
  opacity: 0;
  transform: scale(0.4);
}
.ready .dot {
  animation: pop 0.3s ease-out forwards;
}
@keyframes pop {
  to {
    opacity: 1;
    transform: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .dot,
  .ready .dot {
    opacity: 1;
    transform: none;
    animation: none;
  }
}
</style>
