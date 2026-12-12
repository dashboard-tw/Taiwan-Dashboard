<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AreaTrend from './AreaTrend.vue'

const props = defineProps<{ data: number[]; color?: string }>()

const root = ref<HTMLElement | null>(null)
const tone = ref('')
onMounted(() => {
  const card = root.value?.parentElement
  if (card) tone.value = getComputedStyle(card).getPropertyValue('--tone').trim()
})

const smooth = computed(() =>
  props.data.map((_, i) => {
    const part = props.data.slice(Math.max(0, i - 6), i + 1)
    return part.reduce((a, b) => a + b, 0) / part.length
  }),
)
const labels = computed(() => props.data.map((_, i) => String(i)))
const color = computed(() => props.color ?? (tone.value || '#5a9cf8'))
</script>

<template>
  <div ref="root" class="stat-wave" aria-hidden="true">
    <AreaTrend
      v-if="data.length > 1 && (color || tone)"
      :key="color"
      mini
      :wave="0.2"
      :wave-top="0.4"
      :labels="labels"
      :series="[{ name: '', data: smooth }]"
      :colors="[color]"
      height="100%"
    />
  </div>
</template>
