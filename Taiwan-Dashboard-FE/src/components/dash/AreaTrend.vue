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
  labels: string[]
  series: { name: string; data: number[] }[]
  height: string
  colors?: string[]
  unit?: string
  mini?: boolean
  wave?: boolean | number
  waveTop?: number
  type?: 'area' | 'bar'
  stacked?: boolean
  noLegend?: boolean
  ticks?: number
}>()

const COLORS = ['#5a9cf8', '#3fb27f', '#f0a43a', '#9b7cf0', '#ed5a5a', '#8a8f98']
const colors = computed(() => props.colors ?? COLORS)
const peak = computed(() => Math.max(1, ...props.series.flatMap((s) => s.data)))
const low = computed(() => Math.min(...props.series.flatMap((s) => s.data)))
const span = computed(() => Math.max(peak.value - low.value, peak.value * 0.05, 1))
const fmt = (v: number) => Math.round(v).toLocaleString()

const options = computed<ApexOptions>(() =>
  props.mini
    ? {
        chart: { type: 'area', sparkline: { enabled: true } },
        stroke: { curve: 'smooth', width: 2 },
        colors: colors.value,
        fill: {
          type: 'gradient',
          gradient: { shadeIntensity: 0, opacityFrom: 0.35, opacityTo: 0.02, stops: [0, 95] },
        },
        tooltip: { enabled: false },
        yaxis: props.wave
          ? {
              show: false,
              min: low.value - span.value * (typeof props.wave === 'number' ? props.wave : 1.4),
              max: peak.value + span.value * (props.waveTop ?? 1.2),
            }
          : { show: false, min: 0, max: peak.value * 1.15 },
        xaxis: { labels: { show: false }, axisBorder: { show: false }, axisTicks: { show: false } },
        grid: { show: false, padding: { left: 0, right: 0, top: 0, bottom: 0 } },
      }
    : {
        chart: { type: props.type ?? 'area', stacked: props.stacked },
        stroke: props.type === 'bar' ? { width: 0 } : { curve: 'smooth', width: 3 },
        colors: colors.value,
        fill:
          props.type === 'bar'
            ? { opacity: 1 }
            : {
                type: 'gradient',
                gradient: {
                  shadeIntensity: 0,
                  opacityFrom: props.series.length > 1 ? 0.2 : 0.35,
                  opacityTo: 0.02,
                  stops: [0, 95],
                },
              },
        plotOptions: { bar: { columnWidth: '55%', borderRadius: 3 } },
        dataLabels: { enabled: false },
        markers: { size: 0, strokeWidth: 3, hover: { size: 6 } },
        legend: {
          show: !props.noLegend && props.series.length > 1,
          position: 'top',
          horizontalAlign: 'right',
        },
        grid: {
          strokeDashArray: 4,
          padding: { left: 8, right: 8 },
          xaxis: { lines: { show: false } },
        },
        xaxis: {
          categories: props.labels,
          labels: { rotate: 0, hideOverlappingLabels: true },
          tickAmount: Math.min(props.ticks ?? 8, props.labels.length),
          axisBorder: { show: false },
          axisTicks: { show: false },
          crosshairs: { stroke: { dashArray: 4 } },
        },
        yaxis: {
          min: 0,
          forceNiceScale: true,
          tickAmount: 4,
          labels: { formatter: fmt },
        },
        tooltip: {
          shared: props.type !== 'bar',
          intersect: props.type === 'bar',
          y: { formatter: (v: number) => `${fmt(v)}${props.unit ? ` ${props.unit}` : ''}` },
        },
      },
)
</script>

<template>
  <div :style="{ height }">
    <ApexChart
      :type="mini ? 'area' : (type ?? 'area')"
      :options="options"
      :series="series"
      height="100%"
      animated
    />
  </div>
</template>
