<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { formatNumber } from '../../lib/format'

const props = defineProps<{
  labels: string[]
  values: (number | null)[]
  colors: string[]
  decimals: number
  unit: string
  label: string
}>()

const parts = computed(() => {
  const items = props.labels
    .map((l, i) => ({
      label: l,
      value: Math.max(0, props.values[i] ?? 0),
      color: props.colors[i] ?? '#a8a29e',
    }))
    .filter((x) => x.value > 0)
  const total = items.reduce((a, b) => a + b.value, 0)
  if (!total) return []
  const raw = items.map((x) => ({ ...x, exact: (x.value / total) * 100 }))
  const cells = raw.map((x) => Math.floor(x.exact))
  let left = 100 - cells.reduce((a, b) => a + b, 0)
  const order = raw
    .map((x, i) => ({ i, rest: x.exact - Math.floor(x.exact) }))
    .sort((a, b) => b.rest - a.rest)
  for (const o of order) {
    if (left <= 0) break
    cells[o.i]!++
    left--
  }
  return raw.map((x, i) => ({ ...x, cells: cells[i]! }))
})

const grid = computed(() =>
  parts.value.flatMap((p) => Array.from({ length: p.cells }, () => p.color)),
)

const summary = computed(() =>
  parts.value.map((p) => `${p.label} ${formatNumber(p.exact, 1)}%`).join('、'),
)

const ready = ref(false)
onMounted(() => requestAnimationFrame(() => (ready.value = true)))
</script>

<template>
  <div class="waffle">
    <div class="grid" :class="{ ready }" role="img" :aria-label="`${label}：${summary}`">
      <i
        v-for="(c, i) in grid"
        :key="i"
        :style="{ background: c, animationDelay: `${i * 9}ms` }"
        aria-hidden="true"
      ></i>
    </div>
    <ul class="legend" aria-hidden="true">
      <li v-for="p in parts" :key="p.label">
        <i :style="{ background: p.color }"></i>
        <span class="name">{{ p.label }}</span>
        <strong>{{ formatNumber(p.exact, 1) }}%</strong>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.waffle {
  display: flex;
  box-sizing: border-box;
  padding: 0.25rem 0;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  height: 100%;
  flex-wrap: wrap;
}
.grid {
  display: grid;
  grid-template-columns: repeat(10, 1fr);
  grid-template-rows: repeat(10, 1fr);
  gap: 3px;
  height: min(11rem, 100%);
  max-width: 48%;
  aspect-ratio: 1;
}
.grid i {
  border-radius: 2px;
  opacity: 0;
  transform: scale(0.3);
}
.grid.ready i {
  animation: pop 0.28s ease-out forwards;
}
@keyframes pop {
  to {
    opacity: 1;
    transform: scale(1);
  }
}
@media (prefers-reduced-motion: reduce) {
  .grid i,
  .grid.ready i {
    opacity: 1;
    transform: none;
    animation: none;
  }
}
.legend {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  min-width: 8rem;
  max-width: 48%;
  margin: 0;
  padding: 0;
  list-style: none;
  font-size: var(--font-s);
}
.legend li {
  display: grid;
  grid-template-columns: 0.7rem 1fr auto;
  align-items: center;
  gap: 0.4rem;
}
.legend i {
  width: 0.7rem;
  height: 0.7rem;
  border-radius: 2px;
}
.name {
  overflow: hidden;
  color: var(--text-secondary);
  text-overflow: ellipsis;
  white-space: nowrap;
}
.legend strong {
  color: var(--text-primary);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
</style>
