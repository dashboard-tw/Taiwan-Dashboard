<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import BrandIcon from './BrandIcon.vue'
</script>

<template>
  <a class="line-button" href="https://line.dashboard.tw/" title="在 LINE 也能查你住的縣市">
    <BrandIcon name="line" /><span class="label">用 LINE 查</span>
  </a>
</template>

<style scoped>
.line-button {
  display: inline-flex;
  align-items: center;
  align-self: stretch;
  gap: 0.4rem;
  padding: 0 0.6rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  text-decoration: none;
  white-space: nowrap;
}
.line-button:hover {
  border-color: var(--text-secondary);
}
@media (max-width: 44.9375em) {
  .line-button {
    padding: 0 0.45rem;
  }
  .label {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
    white-space: nowrap;
  }
}
</style>
