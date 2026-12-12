<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { ApexOptions } from 'apexcharts'
import { computed } from 'vue'
import ApexChart from '../charts/ApexChart.vue'

const props = defineProps<{
  value: number
  label: string
  color?: string
  warnAt?: number
  height?: string
}>()
const base = computed(() => props.color ?? '#5a9cf8')

const series = computed(() => [Math.min(100, Math.max(0, props.value))])
const options = computed<ApexOptions>(() => ({
  labels: [props.label],
  colors: [props.value >= (props.warnAt ?? 80) ? '#ed5a5a' : base.value],
  plotOptions: {
    radialBar: {
      startAngle: -140,
      endAngle: 140,
      hollow: { size: '58%' },
      track: { background: base.value, opacity: 0.15, strokeWidth: '100%' },
      dataLabels: {
        name: { offsetY: 22, fontSize: '0.8125rem', color: 'var(--text-secondary)' },
        value: {
          offsetY: -14,
          fontSize: '1.5rem',
          fontWeight: 600,
          color: 'var(--text-primary)',
          formatter: (v: number) => `${Math.round(v)}%`,
        },
      },
    },
  },
  fill: {
    type: 'gradient',
    gradient: {
      shade: 'dark',
      shadeIntensity: 0.4,
      type: 'horizontal',
      opacityFrom: 1,
      opacityTo: 0.6,
      stops: [30, 70, 100],
    },
  },
  stroke: { dashArray: 5 },
  states: { hover: { filter: { type: 'none' } }, active: { filter: { type: 'none' } } },
}))
</script>

<template>
  <ApexChart
    type="radialBar"
    :options="options"
    :series="series"
    :height="height ?? '220'"
    animated
  />
</template>
