<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
defineProps<{ kind: 'bar' | 'donut' | 'line' | 'map' }>()
</script>

<template>
  <div class="chart-skeleton" aria-hidden="true">
    <span class="spinner"></span>
  </div>
</template>

<style scoped>
.chart-skeleton {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  min-height: 140px;
}
.spinner {
  width: 2rem;
  height: 2rem;
  border: 4px solid var(--border);
  border-top-color: var(--accent);
  border-radius: 50%;
  animation: spin 0.7s ease-in-out infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
@media (prefers-reduced-motion: reduce) {
  .spinner {
    animation: none;
  }
}
</style>
