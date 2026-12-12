<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ref } from 'vue'
import { useTableLabels } from '../../composables/useTableLabels'
import DialogContainer from '../dialogs/DialogContainer.vue'

defineProps<{ open: boolean; title: string; wide?: boolean }>()
const emit = defineEmits<{ close: [] }>()
const body = ref<HTMLElement | null>(null)
useTableLabels(body)
</script>

<template>
  <DialogContainer
    :open="open"
    :label="title"
    :panel-class="wide ? 'admin afd wide' : 'admin afd'"
    @close="emit('close')"
  >
    <header class="afd-head">
      <h2>{{ title }}</h2>
      <button type="button" class="afd-close" aria-label="關閉" @click="emit('close')">
        <span class="mi" aria-hidden="true">close</span>
      </button>
    </header>
    <div ref="body" class="afd-body">
      <slot />
    </div>
    <footer v-if="$slots.actions" class="afd-foot">
      <slot name="actions" />
    </footer>
  </DialogContainer>
</template>

<style>
.dialog-panel.afd {
  display: flex;
  flex-direction: column;
  width: min(42rem, calc(100vw - 2rem));
  max-height: min(90vh, calc(100vh - 2rem));
  overflow: hidden;
  padding: 0;
}
.dialog-panel.afd.wide {
  width: min(60rem, calc(100vw - 2rem));
}
.afd-head {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.875rem 1.25rem;
  border-bottom: 1px solid var(--border);
}
.afd-head h2 {
  margin: 0;
  font-size: 1.0625rem;
}
.afd-close {
  display: grid;
  place-items: center;
  width: 2rem;
  height: 2rem;
  border: 0;
  border-radius: var(--radius);
  background: none;
  color: var(--text-secondary);
  cursor: pointer;
}
.afd-close:hover {
  background: var(--surface-hover, rgba(127, 127, 127, 0.15));
  color: var(--text-primary);
}
.afd-body {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
  padding: 1rem 1.25rem;
}
.afd-foot {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 0.5rem;
  padding: 0.75rem 1.25rem;
  border-top: 1px solid var(--border);
}
@media (max-width: 47.4375em) {
  .dialog-panel.afd,
  .dialog-panel.afd.wide {
    width: calc(100vw - 1rem);
    max-height: calc(100vh - 1rem);
  }
  .afd-body {
    padding: 1rem;
  }
}
</style>
