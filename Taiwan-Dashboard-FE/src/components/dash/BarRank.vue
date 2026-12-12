<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
const props = defineProps<{
  items: { label: string; value: number; note?: string }[]
  unit?: string
  colors?: string[]
}>()
const COLORS = ['#9b7cf0', '#5a9cf8', '#3fb27f', '#f0a43a', '#ed5a5a', '#8a8f98']
function color(i: number) {
  const c = props.colors ?? COLORS
  return c[i % c.length]
}
function width(v: number) {
  const max = Math.max(1, ...props.items.map((i) => i.value))
  return `${(v / max) * 100}%`
}
</script>

<template>
  <ul class="rank">
    <li v-for="(it, i) in items" :key="it.label" :style="{ '--tone': color(i) }">
      <span class="label"
        ><span class="name">{{ it.label }}</span
        ><span class="num"
          >{{ it.value.toLocaleString() }}<small v-if="unit"> {{ unit }}</small></span
        ></span
      >
      <span class="meter"><span :style="{ width: width(it.value) }"></span></span>
      <span v-if="it.note" class="muted small">{{ it.note }}</span>
    </li>
    <li v-if="!items.length" class="muted">沒有資料</li>
  </ul>
</template>

<style scoped>
.rank {
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
}
.label {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  font-size: 0.875rem;
}
.name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.num {
  font-variant-numeric: tabular-nums;
}
.meter {
  height: 6px;
  border-radius: 3px;
  background: var(--surface-muted);
  overflow: hidden;
}
.meter span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: var(--tone);
  transition: width 0.8s ease-out;
}
</style>
