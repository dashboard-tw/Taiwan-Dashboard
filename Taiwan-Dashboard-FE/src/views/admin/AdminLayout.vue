<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ref } from 'vue'
import { useTableLabels } from '../../composables/useTableLabels'
import '../me/me.css'
import './admin.css'

const root = ref<HTMLElement>()
useTableLabels(root)
</script>

<template>
  <div ref="root" class="page admin">
    <RouterView />
  </div>
</template>
