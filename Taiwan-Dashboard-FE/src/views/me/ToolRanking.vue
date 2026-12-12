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

const props = defineProps<{ limit?: number; height: string }>()
const { toolTotals } = useApiClients()

const top = computed(() => toolTotals.value.slice(0, props.limit ?? 6))
const series = computed(() => [{ name: '呼叫次數', data: top.value.map((t) => t.calls) }])
const options = computed<ApexOptions>(() => ({
  chart: { type: 'bar' },
  plotOptions: {
    bar: { horizontal: true, borderRadius: 4, barHeight: '55%', distributed: true },
  },
  colors: ['#9b7cf0', '#5a9cf8', '#3fb27f', '#f0a43a', '#ed5a5a', '#8a8f98'],
  legend: { show: false },
  dataLabels: { enabled: false },
  grid: { strokeDashArray: 4, yaxis: { lines: { show: false } } },
  xaxis: {
    categories: top.value.map((t) => t.tool),
    axisBorder: { show: false },
    axisTicks: { show: false },
    labels: { formatter: (v: string) => String(Math.round(Number(v))) },
  },
  tooltip: { y: { formatter: (v: number) => `${v} 次` } },
}))
</script>

<template>
  <div :style="{ height }">
    <ApexChart
      v-if="top.length"
      type="bar"
      :options="options"
      :series="series"
      height="100%"
      animated
    />
    <p v-else class="muted empty">
      還沒有 MCP 呼叫。<RouterLink to="/developers/mcp">查看連接說明</RouterLink>
    </p>
  </div>
</template>

<style scoped>
.empty {
  margin: 0;
}
</style>
