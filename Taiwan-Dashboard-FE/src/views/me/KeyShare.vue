<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { ApexOptions } from 'apexcharts'
import { computed } from 'vue'
import ApexChart from '../../components/charts/ApexChart.vue'
import { mb, useApiClients } from '../../composables/useApiClients'

const COLORS = ['#5a9cf8', '#3fb27f', '#f0a43a', '#9b7cf0', '#ed5a5a']
const { keyTotals, totals } = useApiClients()

const rows = computed(() =>
  [...keyTotals.value]
    .sort((a, b) => b.requests - a.requests)
    .map((k, i) => ({ ...k, color: COLORS[i % COLORS.length] })),
)
const hasData = computed(() => rows.value.some((r) => r.requests > 0))
const series = computed(() => rows.value.map((r) => r.requests))
const options = computed<ApexOptions>(() => ({
  labels: rows.value.map((r) => r.name),
  colors: rows.value.map((r) => r.color),
  legend: { show: false },
  dataLabels: { enabled: false },
  stroke: { width: 0 },
  plotOptions: {
    pie: {
      donut: {
        size: '72%',
        labels: {
          show: true,
          value: { fontSize: '1.25rem', fontWeight: 600, offsetY: -2 },
          total: {
            show: true,
            label: '30 天',
            fontSize: '0.75rem',
            formatter: () => totals.value.requests.toLocaleString(),
          },
        },
      },
    },
  },
  tooltip: { y: { formatter: (v: number) => `${v.toLocaleString()} 次` } },
}))
</script>

<template>
  <div class="share">
    <div class="donut">
      <ApexChart
        v-if="hasData"
        type="donut"
        :options="options"
        :series="series"
        height="100%"
        animated
      />
      <p v-else class="muted small">還沒有用量</p>
    </div>
    <ul>
      <li v-for="r in rows" :key="r.id">
        <span class="dot" :style="{ background: r.color }"></span>
        <span class="name">{{ r.name }}</span>
        <span class="num">{{ r.requests.toLocaleString() }}<small> 次</small></span>
        <span class="muted small">{{ mb(r.bytes) }} MB</span>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.share {
  display: grid;
  grid-template-columns: 9rem minmax(0, 1fr);
  gap: 1rem;
  align-items: center;
}
.donut {
  width: 9rem;
  height: 9rem;
  overflow: hidden;
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: grid;
  grid-template-columns: 0.6rem minmax(0, 1fr) auto;
  column-gap: 0.5rem;
  align-items: center;
  padding: 0.45rem 0;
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
li .small {
  grid-column: 2 / 4;
}
</style>
