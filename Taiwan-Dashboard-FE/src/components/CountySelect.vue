<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { useCatalog } from '../stores/catalog'

defineProps<{
  modelValue: string | null
  nationalLabel?: string
  label?: string
  noNational?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [code: string | null] }>()
const catalog = useCatalog()
</script>

<template>
  <label>
    <span class="visually-hidden">{{ label ?? '選擇縣市' }}</span>
    <select
      class="select"
      :value="modelValue ?? ''"
      @change="emit('update:modelValue', ($event.target as HTMLSelectElement).value || null)"
    >
      <option v-if="!noNational" value="">{{ nationalLabel ?? '全國' }}</option>
      <option v-for="c in catalog.counties" :key="c.code" :value="c.code">{{ c.name }}</option>
    </select>
  </label>
</template>
