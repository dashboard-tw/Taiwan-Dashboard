<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { fontScale, setFontScale, setTheme, themeChoice } from '../../theme'
import type { FontScale, ThemeChoice } from '../../theme'

const { t } = useI18n()
const open = ref(false)
const root = ref<HTMLElement | null>(null)
const button = ref<HTMLButtonElement | null>(null)

const fonts: { value: FontScale; label: string; size: string }[] = [
  { value: 'normal', label: '標準', size: '1rem' },
  { value: 'large', label: '大', size: '1.25rem' },
  { value: 'xlarge', label: '特大', size: '1.5rem' },
]
const themes = computed<{ value: ThemeChoice; label: string }[]>(() => [
  { value: 'system', label: t('theme.system') },
  { value: 'light', label: t('theme.light') },
  { value: 'dark', label: t('theme.dark') },
])

const font = computed({ get: () => fontScale.value, set: setFontScale })
const theme = computed({ get: () => themeChoice.value, set: setTheme })

function close(focus = false) {
  if (!open.value) return
  open.value = false
  if (focus) button.value?.focus()
}
function onDocClick(e: MouseEvent) {
  if (root.value && !root.value.contains(e.target as Node)) close()
}
function onFocusOut(e: FocusEvent) {
  const next = e.relatedTarget as Node | null
  if (next && root.value && !root.value.contains(next)) close()
}
onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))
</script>

<template>
  <div ref="root" class="display" @keydown.esc="close(true)" @focusout="onFocusOut">
    <button
      ref="button"
      type="button"
      class="toggle"
      aria-label="字級與深淺色"
      title="字級與深淺色"
      aria-controls="display-settings"
      :aria-expanded="open ? 'true' : 'false'"
      @click="open = !open"
    >
      <span aria-hidden="true">字</span>
    </button>
    <div v-if="open" id="display-settings" class="panel">
      <fieldset>
        <legend>字級</legend>
        <div class="seg">
          <label v-for="f in fonts" :key="f.value">
            <input v-model="font" type="radio" name="font-scale" :value="f.value" />
            <span class="glyph" :style="{ fontSize: f.size }" aria-hidden="true">字</span>
            <span>{{ f.label }}</span>
          </label>
        </div>
      </fieldset>
      <fieldset>
        <legend>{{ t('theme.label') }}</legend>
        <div class="seg">
          <label v-for="o in themes" :key="o.value">
            <input v-model="theme" type="radio" name="theme-choice" :value="o.value" />
            <span>{{ o.label }}</span>
          </label>
        </div>
      </fieldset>
    </div>
  </div>
</template>

<style scoped>
.display {
  position: relative;
  flex-shrink: 0;
}
.toggle {
  display: grid;
  place-items: center;
  width: min(2.4rem, 44px);
  height: min(2.4rem, 44px);
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: #ffffff;
  font-size: min(1.05rem, 20px);
  font-weight: 700;
  cursor: pointer;
}
.toggle:hover,
.toggle[aria-expanded='true'] {
  background: rgb(255 255 255 / 10%);
}
.panel {
  position: absolute;
  right: 0;
  top: calc(100% + 6px);
  z-index: 60;
  width: 18rem;
  max-width: calc(100vw - 1rem);
  padding: 1rem;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
  color: var(--text-primary);
  box-shadow: 0 6px 24px rgb(0 0 0 / 35%);
}
fieldset {
  margin: 0;
  padding: 0;
  border: 0;
}
fieldset + fieldset {
  margin-top: 1rem;
}
legend {
  margin-bottom: 0.5rem;
  padding: 0;
  color: var(--text-secondary);
  font-size: 0.95rem;
}
.seg {
  display: grid;
  grid-auto-columns: 1fr;
  grid-auto-flow: column;
  gap: 4px;
  padding: 4px;
  border-radius: 8px;
  background: var(--surface-muted);
}
.seg label {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 2px;
  min-height: 2.75rem;
  padding: 0.25rem;
  border-radius: 6px;
  font-size: 0.9rem;
  line-height: 1.2;
  text-align: center;
  cursor: pointer;
}
.seg label:hover {
  background: var(--surface);
}
.seg label:has(input:checked) {
  background: var(--accent);
  color: var(--accent-text);
}
.seg label:has(input:focus-visible) {
  outline: 2px solid var(--focus);
  outline-offset: 2px;
}
.seg input {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
@media (max-width: 44.9375em) {
  .panel {
    position: fixed;
    top: calc(var(--header-base-h) + 6px);
    right: 0.5rem;
  }
}
.glyph {
  font-weight: 700;
  line-height: 1;
}
</style>
