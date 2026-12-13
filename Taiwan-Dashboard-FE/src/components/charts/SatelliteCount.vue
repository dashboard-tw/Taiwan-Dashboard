<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed } from 'vue'
import { GROUPS } from '../../lib/satellites'
import { useSatSky } from '../../lib/useSatSky'
import AnimatedNumber from './AnimatedNumber.vue'

const { list, failed } = useSatSky()

const parts = computed(() => {
  const counts = new Map<number, number>()
  for (const s of list.value ?? []) counts.set(s.group, (counts.get(s.group) ?? 0) + 1)
  return [...counts.entries()]
    .sort((a, b) => (a[0] === 10 ? 1 : b[0] === 10 ? -1 : b[1] - a[1]))
    .slice(0, 4)
    .map(([g, n]) => `${GROUPS[g]!.label} ${n}`)
})
</script>

<template>
  <div class="sat-count" aria-live="off">
    <p v-if="failed && !list" class="muted">暫時無法取得資料</p>
    <template v-else>
      <strong class="value"
        ><AnimatedNumber :value="list ? list.length : null" :decimals="0" /><small>
          顆</small
        ></strong
      >
      <p class="muted">仰角 10 度以上，每 5 秒更新</p>
      <p v-if="parts.length" class="parts">{{ parts.join('　') }}</p>
    </template>
  </div>
</template>

<style scoped>
.sat-count {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 100%;
  text-align: center;
}
.value {
  color: var(--text-primary);
  font-size: 2.75rem;
  font-weight: 600;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
}
.value small {
  margin-left: 2px;
  color: var(--text-muted);
  font-size: var(--font-ms);
  font-weight: 400;
}
.muted {
  margin: 0;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.parts {
  margin: 0;
  color: var(--text-secondary);
  font-size: var(--font-s);
  font-variant-numeric: tabular-nums;
}
</style>
