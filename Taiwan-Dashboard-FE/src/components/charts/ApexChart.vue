<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { ApexOptions } from 'apexcharts'
import { computed, ref } from 'vue'
import 'apexcharts/bar'
import 'apexcharts/line'
import 'apexcharts/donut'
import 'apexcharts/area'
import 'apexcharts/treemap'
import 'apexcharts/radialBar'
import 'apexcharts/heatmap'
import 'apexcharts/features/legend'
import 'apexcharts/features/exports'
import VueApexCharts from 'vue3-apexcharts/core'
import 'apexcharts/dist/apexcharts.css'
import 'apexcharts/dist/apexcharts-legend.css'
import { resolvedTheme } from '../../theme'

if (typeof window !== 'undefined') {
  const label = { style: { fontSize: '0.6875rem' } }
  ;(window as unknown as { Apex: ApexOptions }).Apex = {
    xaxis: { labels: label },
    yaxis: { labels: label },
    dataLabels: { style: { fontSize: '12px' } },
  }
}

const props = defineProps<{
  type: 'bar' | 'donut' | 'line' | 'area' | 'treemap' | 'radialBar' | 'heatmap'
  series: ApexOptions['series']
  options: ApexOptions
  height?: number | string
  animated?: boolean
}>()

const reducedMotion =
  typeof window !== 'undefined' && !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches

const chart = ref<{
  chart?: { dataURI: () => Promise<{ imgURI: string } | { blob: Blob }> }
} | null>(null)

const themed = computed<ApexOptions>(() => {
  const dark = resolvedTheme.value === 'dark'
  return {
    ...props.options,
    chart: {
      fontFamily: 'inherit',
      background: 'transparent',
      injectStyleSheet: false,
      foreColor: dark ? '#c3c3c3' : '#4a4d52',
      toolbar: { show: false },
      animations:
        props.animated && !reducedMotion
          ? {
              enabled: true,
              speed: 700,
              animateGradually: { enabled: false },
              dynamicAnimation: { enabled: true, speed: 600 },
            }
          : { enabled: false },
      zoom: { enabled: false },
      ...props.options.chart,
    },
    theme: { mode: dark ? 'dark' : 'light' },
    grid: { borderColor: dark ? '#3a3c3f' : '#e1e3e7', ...props.options.grid },
    legend: { fontSize: '0.75rem', ...props.options.legend },
    tooltip: {
      theme: dark ? 'dark' : 'light',
      ...props.options.tooltip,
      style: { fontSize: '0.75rem', ...props.options.tooltip?.style },
    },
  }
})

async function pngDataUrl(): Promise<string | null> {
  const res = await chart.value?.chart?.dataURI()
  return res && 'imgURI' in res ? res.imgURI : null
}

defineExpose({ pngDataUrl })
</script>

<template>
  <VueApexCharts
    ref="chart"
    :type="type"
    :series="series"
    :options="themed"
    :height="height ?? '100%'"
    width="100%"
  />
</template>
