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
  colors: string[]
  decimals: number
  unit: string
  label: string
}>()

const max = computed(() =>
  Math.max(0, ...props.rows.flatMap((r) => r.data.map((v) => Math.abs(v ?? 0)))),
)
function size(v: number | null): string {
  if (v === null || !max.value) return '0rem'
  return `${(0.35 + Math.sqrt(Math.abs(v) / max.value) * 1.25).toFixed(2)}rem`
}

const root = ref<HTMLElement | null>(null)
const ready = useSeen(root)
</script>

<template>
  <div ref="root" class="bubbles">
    <table :class="{ ready }">
      <caption class="visually-hidden">
        {{
          label
        }}
      </caption>
      <thead>
        <tr>
          <td></td>
          <th v-for="(c, ci) in columns" :key="c" scope="col">
            <i :style="{ background: colors[ci % colors.length] }" aria-hidden="true"></i>{{ c }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(r, ri) in rows" :key="r.name">
          <th scope="row">{{ r.name }}</th>
          <td
            v-for="(v, ci) in r.data"
            :key="ci"
            v-tip="
              `${r.name}・${columns[ci]}：${v === null ? '沒有資料' : formatNumber(v, decimals) + unit}`
            "
          >
            <span
              v-if="v !== null"
              class="bubble"
              :style="{
                width: size(v),
                height: size(v),
                background: colors[ci % colors.length],
                animationDelay: `${(ri + ci) * 20}ms`,
              }"
            ></span>
            <span class="visually-hidden">{{
              v === null ? '沒有資料' : `${formatNumber(v, decimals)}${unit}`
            }}</span>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.bubbles {
  height: 100%;
  overflow-y: auto;
  scrollbar-width: thin;
}
table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  font-size: 0.6875rem;
}
thead th {
  padding-bottom: 0.25rem;
  color: var(--text-secondary);
  font-weight: 400;
  line-height: 1.2;
  vertical-align: bottom;
}
thead th i {
  display: block;
  width: 0.6rem;
  height: 0.6rem;
  margin: 0 auto 0.15rem;
  border-radius: 50%;
}
thead td {
  width: 3.4rem;
}
tbody th {
  padding-right: 0.35rem;
  color: var(--text-secondary);
  font-weight: 400;
  text-align: right;
  white-space: nowrap;
}
tbody td {
  height: 1.8rem;
  text-align: center;
  vertical-align: middle;
}
.bubble {
  display: inline-block;
  border-radius: 50%;
  opacity: 0;
  transform: scale(0);
  vertical-align: middle;
}
.ready .bubble {
  animation: grow 0.35s ease-out forwards;
}
@keyframes grow {
  to {
    opacity: 0.85;
    transform: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .bubble,
  .ready .bubble {
    opacity: 0.85;
    transform: none;
    animation: none;
  }
}
</style>
