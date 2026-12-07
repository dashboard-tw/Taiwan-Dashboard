<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ref } from 'vue'

const KEY = 'dashboardtw:line-hint-hidden'

function hiddenBefore() {
  try {
    return localStorage.getItem(KEY) === '1'
  } catch {
    return false
  }
}

const hidden = ref(hiddenBefore())

function close() {
  hidden.value = true
  try {
    localStorage.setItem(KEY, '1')
  } catch {}
}
</script>

<template>
  <p v-if="!hidden" class="line-hint">
    <span class="mark" aria-hidden="true"><span class="mi">chat_bubble</span></span>
    <span class="text"
      >在 LINE 也能查你住的縣市。<a href="https://line.dashboard.tw/">加入 LINE 官方帳號</a></span
    >
    <button type="button" class="close" aria-label="關閉 LINE 官方帳號提示" @click="close">
      <span class="mi" aria-hidden="true">close</span>
    </button>
  </p>
</template>

<style scoped>
.line-hint {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  margin: 0 0 var(--font-m);
  padding: 0.4rem 0.4rem 0.4rem 0.6rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  font-size: var(--font-ms);
  color: var(--text-secondary);
}
.mark {
  display: grid;
  place-items: center;
  flex: none;
  width: 1.5rem;
  height: 1.5rem;
  border-radius: 0.375rem;
  background: #06c755;
  color: #ffffff;
}
.mark .mi {
  font-size: 1rem;
}
.text {
  flex: 1;
}
.close {
  display: grid;
  place-items: center;
  flex: none;
  width: 2.75rem;
  height: 2.75rem;
  border: 0;
  border-radius: var(--radius);
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
}
.close:hover {
  color: var(--text-primary);
}
.close .mi {
  font-size: 1.25rem;
}
</style>
