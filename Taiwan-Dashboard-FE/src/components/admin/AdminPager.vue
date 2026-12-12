<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ page: number; pages: number; label?: string }>()
const emit = defineEmits<{ go: [number] }>()

const list = computed(() => {
  const start = Math.max(1, Math.min(props.page - 2, props.pages - 4))
  return Array.from({ length: Math.min(5, props.pages) }, (_, i) => start + i)
})
</script>

<template>
  <nav v-if="pages > 1" class="admin-pager" :aria-label="label ?? '分頁'">
    <button
      type="button"
      class="arrow"
      :disabled="page <= 1"
      aria-label="上一頁"
      @click="emit('go', page - 1)"
    >
      <span class="mi" aria-hidden="true">chevron_left</span>
    </button>
    <button
      v-for="p in list"
      :key="p"
      type="button"
      class="num"
      :class="{ on: p === page }"
      :aria-current="p === page ? 'page' : undefined"
      @click="emit('go', p)"
    >
      {{ p }}
    </button>
    <button
      type="button"
      class="arrow"
      :disabled="page >= pages"
      aria-label="下一頁"
      @click="emit('go', page + 1)"
    >
      <span class="mi" aria-hidden="true">chevron_right</span>
    </button>
    <span class="muted small">第 {{ page }} / {{ pages }} 頁</span>
  </nav>
</template>

<style scoped>
.admin-pager {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.35rem;
  margin-top: 0.75rem;
}
.num,
.arrow {
  display: grid;
  place-items: center;
  min-width: 1.75rem;
  height: 1.75rem;
  padding: 0 0.25rem;
  border: 1px solid transparent;
  border-radius: var(--radius);
  background: none;
  color: var(--text-primary);
  font: inherit;
  font-size: 0.875rem;
  cursor: pointer;
}
.num:hover,
.arrow:hover:not(:disabled) {
  color: var(--accent);
}
.num.on {
  border-color: var(--accent);
  color: var(--accent);
  font-weight: 700;
}
.arrow:disabled {
  opacity: 0.4;
  cursor: default;
}
.arrow .mi {
  font-size: 1.1rem;
}
.admin-pager > span {
  margin-left: 0.5rem;
}
</style>
