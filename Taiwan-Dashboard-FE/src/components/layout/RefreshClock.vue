<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref } from 'vue'
import { MANUAL_COOLDOWN_MS, refreshNow, useRefreshClock } from '../../composables/useRefreshClock'

defineProps<{ raised?: boolean }>()

const { nextAt, now, refreshing, active } = useRefreshClock()

const remaining = computed(() => {
  const s = Math.max(0, Math.ceil((nextAt.value - now.value) / 1000))
  const m = Math.floor(s / 60)
  return m > 0 ? `${m} 分 ${String(s % 60).padStart(2, '0')} 秒後更新` : `${s} 秒後更新`
})
const short = computed(() => {
  const s = Math.max(0, Math.ceil((nextAt.value - now.value) / 1000))
  return s >= 60 ? `${Math.ceil(s / 60)} 分後更新` : `${s} 秒後更新`
})

const coolUntil = ref(0)
const cooling = computed(() => now.value < coolUntil.value)

function click() {
  if (refreshNow()) coolUntil.value = Date.now() + MANUAL_COOLDOWN_MS
}
</script>

<template>
  <button
    v-if="active > 0"
    type="button"
    :class="['refresh-clock', { raised, cooling }]"
    :aria-disabled="refreshing || cooling"
    :title="cooling ? '剛更新過，請稍候再試' : '按一下馬上更新資料'"
    @click="click"
  >
    <span aria-live="off" class="long">{{ refreshing ? '更新中…' : remaining }}</span>
    <span aria-live="off" class="short">{{ refreshing ? '更新中…' : short }}</span>
  </button>
</template>

<style scoped>
.refresh-clock {
  position: fixed;
  right: 14px;
  bottom: 10px;
  z-index: 40;
  margin: 0;
  padding: 2px 10px;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: color-mix(in srgb, var(--surface) 92%, transparent);
  box-shadow: 0 1px 4px rgb(0 0 0 / 12%);
  color: var(--text-muted);
  font: inherit;
  font-size: var(--font-s);
  font-variant-numeric: tabular-nums;
  cursor: pointer;
  transition: color 0.15s;
}
.refresh-clock:hover,
.refresh-clock:focus-visible {
  color: var(--text-primary);
}
.refresh-clock.cooling {
  cursor: default;
}
.refresh-clock.cooling:hover {
  color: var(--text-muted);
}
.refresh-clock.raised {
  bottom: 80px;
}
.short {
  display: none;
}
@media (max-width: 44.9375em) {
  .refresh-clock {
    right: auto;
    left: 8px;
  }
  .refresh-clock.raised {
    bottom: calc(1.75rem + env(safe-area-inset-bottom));
  }
}
@media (max-width: 40em) {
  .refresh-clock {
    bottom: 8px;
    padding: 1px 8px;
  }

  .long {
    display: none;
  }
  .short {
    display: inline;
  }
}
</style>
