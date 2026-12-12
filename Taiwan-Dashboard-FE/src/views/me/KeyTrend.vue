<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { ApexOptions } from 'apexcharts'
import { computed } from 'vue'
import ApexChart from '../../components/charts/ApexChart.vue'
import { useApiClients } from '../../composables/useApiClients'

defineProps<{ height: string }>()
const COLORS = ['#5a9cf8', '#3fb27f', '#f0a43a', '#9b7cf0', '#ed5a5a']
const { state, clients } = useApiClients()

const days = computed(() => (state.value?.usage ?? []).map((u) => u.day))
const series = computed(() =>
  clients.value.map((c) => {
    const byDay = new Map(
      (state.value?.usage_by_key ?? [])
        .filter((u) => u.key_id === c.id)
        .map((u) => [u.day, u.requests]),
    )
    return { name: c.name, data: days.value.map((d) => byDay.get(d) ?? 0) }
  }),
)
const options = computed<ApexOptions>(() => ({
  chart: { type: 'line' },
  stroke: { curve: 'smooth', width: 2.5 },
  colors: COLORS,
  dataLabels: { enabled: false },
  markers: { size: 0, hover: { size: 5 } },
  legend: { position: 'top', horizontalAlign: 'right' },
  grid: { strokeDashArray: 4, xaxis: { lines: { show: false } } },
  xaxis: {
    categories: days.value.map((d) => d.slice(5).replace('-', '/')),
    labels: { rotate: 0, hideOverlappingLabels: true },
    tickAmount: 6,
    axisBorder: { show: false },
    axisTicks: { show: false },
  },
  yaxis: { min: 0, tickAmount: 4, labels: { formatter: (v: number) => String(Math.round(v)) } },
  tooltip: { shared: true, y: { formatter: (v: number) => `${v} 次` } },
}))
</script>

<template>
  <div :style="{ height }">
    <ApexChart type="line" :options="options" :series="series" height="100%" animated />
  </div>
</template>
