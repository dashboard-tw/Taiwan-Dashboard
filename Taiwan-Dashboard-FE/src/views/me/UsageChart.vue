<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { ApexOptions } from 'apexcharts'
import { computed } from 'vue'
import ApexChart from '../../components/charts/ApexChart.vue'
import { MB, mb, useApiClients } from '../../composables/useApiClients'

const props = defineProps<{
  height: string
  mini?: boolean
  metric?: 'requests' | 'bytes' | 'rejected'
}>()

const { state, limits, dev } = useApiClients()

const usage = computed(() => state.value?.usage ?? [])
const metric = computed(() => props.metric ?? 'requests')
const values = computed(() =>
  usage.value.map((u) =>
    metric.value === 'bytes'
      ? Math.round((u.bytes / MB) * 10) / 10
      : metric.value === 'rejected'
        ? (u.rejected ?? 0)
        : u.requests,
  ),
)
const peak = computed(() => Math.max(0, ...values.value))
const limit = computed(() =>
  metric.value === 'requests'
    ? limits.value.PerDay
    : metric.value === 'bytes'
      ? limits.value.BytesPerDay / MB
      : 0,
)
const nearLimit = computed(() => !dev.value && limit.value > 0 && peak.value >= limit.value * 0.5)
const color = computed(() =>
  metric.value === 'bytes' ? '#3fb27f' : metric.value === 'rejected' ? '#ed5a5a' : '#5a9cf8',
)
const unit = computed(() => (metric.value === 'bytes' ? 'MB' : '次'))
const NAMES = { requests: '請求次數', bytes: '流量', rejected: '被擋次數' }

const series = computed(() => [{ name: NAMES[metric.value], data: values.value }])

const gradient = {
  type: 'gradient',
  gradient: { shadeIntensity: 0, opacityFrom: 0.35, opacityTo: 0.02, stops: [0, 95] },
}

const options = computed<ApexOptions>(() =>
  props.mini
    ? {
        chart: { type: 'area', sparkline: { enabled: true } },
        stroke: { curve: 'smooth', width: 2 },
        colors: [color.value],
        fill: gradient,
        tooltip: { enabled: false },
        yaxis: { min: 0, max: Math.max(peak.value, 1) * 1.15 },
      }
    : {
        chart: { type: 'area' },
        stroke: { curve: 'smooth', width: 3 },
        colors: [color.value],
        fill: gradient,
        dataLabels: { enabled: false },
        markers: { size: 0, strokeWidth: 3, hover: { size: 6 } },
        grid: {
          strokeDashArray: 4,
          padding: { left: 8, right: 8 },
          xaxis: { lines: { show: false } },
        },
        xaxis: {
          categories: usage.value.map((u) => u.day.slice(5).replace('-', '/')),
          labels: { rotate: 0, hideOverlappingLabels: true },
          tickAmount: 6,
          axisBorder: { show: false },
          axisTicks: { show: false },
          crosshairs: { stroke: { dashArray: 4 } },
        },
        yaxis: {
          min: 0,
          max: nearLimit.value
            ? limit.value
            : Math.max(metric.value === 'bytes' ? 1 : 10, Math.ceil(peak.value * 1.25)),
          tickAmount: 4,
          labels: {
            formatter: (v: number) =>
              metric.value === 'bytes' ? v.toFixed(1) : String(Math.round(v)),
          },
        },
        annotations: {
          yaxis: nearLimit.value
            ? [
                {
                  y: limit.value,
                  borderColor: '#ed5a5a',
                  strokeDashArray: 4,
                  label: { text: '每日上限' },
                },
              ]
            : [],
        },
        tooltip: {
          y: {
            formatter: (v: number | null, o?: { dataPointIndex: number }) =>
              metric.value === 'requests'
                ? `${v} 次，${mb(usage.value[o?.dataPointIndex ?? -1]?.bytes ?? 0)} MB`
                : `${v} ${unit.value}`,
          },
        },
      },
)
</script>

<template>
  <div :style="{ height }">
    <ApexChart type="area" :options="options" :series="series" height="100%" animated />
  </div>
</template>
