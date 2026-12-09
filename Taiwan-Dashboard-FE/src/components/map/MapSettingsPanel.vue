<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useId } from 'vue'
import { BASEMAPS, mapSettings, OVERLAYS, type OverlayId } from '../../lib/mapSettings'

withDefaults(defineProps<{ threeD?: boolean }>(), { threeD: true })

const id = useId()
const open = ref(false)
const root = ref<HTMLElement | null>(null)
const button = ref<HTMLButtonElement | null>(null)

function toggle() {
  open.value = !open.value
  if (open.value)
    void nextTick(() => root.value?.querySelector<HTMLInputElement>('input:checked')?.focus())
}

function close(refocus = false) {
  if (!open.value) return
  open.value = false
  if (refocus) button.value?.focus()
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && open.value) {
    e.stopPropagation()
    close(true)
  }
}

function onFocusOut(e: FocusEvent) {
  const next = e.relatedTarget as Node | null
  if (next && !root.value?.contains(next)) close()
}

function onDocClick(e: MouseEvent) {
  if (open.value && !root.value?.contains(e.target as Node)) close()
}
document.addEventListener('pointerdown', onDocClick)
onBeforeUnmount(() => document.removeEventListener('pointerdown', onDocClick))

function setOverlay(o: OverlayId, on: boolean) {
  const rest = mapSettings.overlays.filter((x) => x !== o)
  mapSettings.overlays = on ? [...rest, o] : rest
}
</script>

<template>
  <div ref="root" class="map-settings" @keydown="onKey" @focusout="onFocusOut">
    <button
      ref="button"
      type="button"
      class="toggle"
      :aria-expanded="open"
      :aria-controls="id"
      @click="toggle"
    >
      <span class="mi" aria-hidden="true">layers</span>地圖設定
    </button>
    <div v-show="open" :id="id" class="panel" tabindex="-1">
      <fieldset>
        <legend>底圖</legend>
        <div class="grid">
          <label v-for="b in BASEMAPS" :key="b.id">
            <input
              v-model="mapSettings.basemap"
              type="radio"
              :name="`${id}-basemap`"
              :value="b.id"
            />
            {{ b.label }}
          </label>
        </div>
      </fieldset>
      <fieldset>
        <legend>疊加圖層</legend>
        <div class="grid">
          <label v-for="o in OVERLAYS" :key="o.id">
            <input
              type="checkbox"
              :checked="mapSettings.overlays.includes(o.id)"
              @change="setOverlay(o.id, ($event.target as HTMLInputElement).checked)"
            />
            {{ o.label }}
          </label>
        </div>
      </fieldset>
      <fieldset v-if="threeD">
        <legend>立體</legend>
        <div class="grid">
          <label><input v-model="mapSettings.buildings" type="checkbox" /> 3D 建物</label>
          <label><input v-model="mapSettings.terrain" type="checkbox" /> 3D 地形</label>
        </div>
      </fieldset>
    </div>
  </div>
</template>

<style scoped>
.map-settings {
  position: absolute;
  top: 10px;
  left: 10px;
  z-index: 2;
}
.toggle {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 2rem;
  padding: 0 10px 0 8px;
  border: 0;
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  font-size: var(--font-s);
  box-shadow: 0 0 4px rgb(0 0 0 / 40%);
  cursor: pointer;
}
.toggle .mi {
  font-size: 1.1rem;
}
.toggle:focus-visible {
  outline: 2px solid var(--focus);
  outline-offset: 2px;
}
.panel {
  margin-top: 6px;
  padding: 8px 12px;
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  font-size: var(--font-s);
  box-shadow: 0 0 6px rgb(0 0 0 / 45%);
  max-height: calc(100vh - var(--header-h) - 6rem);
  overflow-y: auto;
  outline: none;
}
fieldset {
  margin: 0;
  padding: 0;
  border: 0;
}
fieldset + fieldset {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--border);
}
legend {
  margin-bottom: 2px;
  padding: 0;
  color: var(--text-muted);
}
.grid {
  display: grid;
  grid-template-columns: repeat(2, auto);
  column-gap: 1em;
}
label {
  display: flex;
  white-space: nowrap;
  align-items: center;
  gap: 6px;
  min-height: 2rem;
  cursor: pointer;
}
input {
  margin: 0;
  accent-color: var(--accent);
}
@media (pointer: coarse) {
  label {
    min-height: 2.75rem;
    font-size: 1rem;
  }
  input {
    width: 1.15rem;
    height: 1.15rem;
  }
}
@media (max-width: 47.4375em) {
  .map-settings {
    z-index: 6;
  }
}
</style>
