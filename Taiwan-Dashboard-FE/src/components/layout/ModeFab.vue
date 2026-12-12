<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useViewMode } from '../../composables/useViewMode'

const { t } = useI18n()
const { isMap, onDashboard, overviewTo, mapTo } = useViewMode()
</script>

<template>
  <RouterLink v-if="onDashboard" :to="isMap ? overviewTo : mapTo" class="mode-fab">
    <span class="mi" aria-hidden="true">{{ isMap ? 'dashboard' : 'map' }}</span
    >{{ isMap ? t('header.overview') : t('header.mapMode') }}
  </RouterLink>
</template>

<style scoped>
.mode-fab {
  display: none;
}
@media (max-width: 44.9375em) {
  .mode-fab {
    position: fixed;
    right: 1rem;
    bottom: calc(1rem + env(safe-area-inset-bottom));
    z-index: 41;
    display: inline-flex;
    gap: 0.4rem;
    align-items: center;
    min-height: 3rem;
    padding: 0 1.15rem;
    border-radius: 999px;
    background: #2a6fd0;
    box-shadow: 0 10px 24px -8px rgb(0 0 0 / 70%);
    color: #ffffff;
    font-weight: 600;
    text-decoration: none;
  }
  .mode-fab .mi {
    font-size: 1.25rem;
  }
}
</style>
