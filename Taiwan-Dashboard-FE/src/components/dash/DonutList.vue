<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { ApexOptions } from 'apexcharts'
import { computed, ref } from 'vue'
import ApexChart from '../charts/ApexChart.vue'

const props = defineProps<{
  items: { label: string; value: number; color: string; note?: string }[]
  totalLabel: string
  unit?: string
}>()

const box = ref<HTMLElement | null>(null)
function reset() {
  box.value
    ?.querySelectorAll('.apexcharts-pie-area')
    .forEach((p) => p.dispatchEvent(new MouseEvent('mouseleave')))
}

const total = computed(() => props.items.reduce((a, i) => a + i.value, 0))
const series = computed(() => props.items.map((i) => i.value))
const options = computed<ApexOptions>(() => ({
  labels: props.items.map((i) => i.label),
  colors: props.items.map((i) => i.color),
  legend: { show: false },
  dataLabels: { enabled: false },
  stroke: { width: 0 },
  plotOptions: {
    pie: {
      expandOnClick: false,
      donut: {
        size: '72%',
        labels: {
          show: true,
          value: { fontSize: '1.25rem', fontWeight: 600, offsetY: -2 },
          total: {
            show: true,
            label: props.totalLabel,
            fontSize: '0.75rem',
            formatter: () => total.value.toLocaleString(),
          },
        },
      },
    },
  },
  tooltip: { enabled: false },
  states: { active: { filter: { type: 'none' } } },
}))
</script>

<template>
  <div class="donut-list">
    <div ref="box" class="donut" @mouseleave="reset">
      <ApexChart
        v-if="total > 0"
        type="donut"
        :options="options"
        :series="series"
        height="100%"
        animated
      />
      <p v-else class="muted small">沒有資料</p>
    </div>
    <ul>
      <li v-for="i in items" :key="i.label">
        <span class="dot" :style="{ background: i.color }"></span>
        <span class="name">{{ i.label }}</span>
        <span class="num"
          >{{ i.value.toLocaleString() }}<small v-if="unit"> {{ unit }}</small></span
        >
        <span v-if="i.note" class="muted small note">{{ i.note }}</span>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.donut-list {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 1rem;
  align-items: center;
}
.donut {
  flex: 0 0 9rem;
  width: 9rem;
  height: 9rem;
  overflow: hidden;
}
ul {
  flex: 1 1 8rem;
  min-width: 0;
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: grid;
  grid-template-columns: 0.6rem minmax(0, 1fr) auto;
  column-gap: 0.5rem;
  align-items: center;
  padding: 0.4rem 0;
  border-bottom: 1px solid var(--border);
}
li:last-child {
  border-bottom: 0;
}
.dot {
  width: 0.6rem;
  height: 0.6rem;
  border-radius: 50%;
}
.name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.num {
  font-variant-numeric: tabular-nums;
}
.note {
  grid-column: 2 / 4;
}
</style>
