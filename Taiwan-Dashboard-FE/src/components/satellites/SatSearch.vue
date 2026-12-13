<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ORBITS, displayName, type Meta } from '../../lib/satellites'

const props = defineProps<{ meta: Meta | null }>()
const emit = defineEmits<{ select: [i: number] }>()

const q = ref('')
const open = ref(false)
const active = ref(0)
const input = ref<HTMLInputElement | null>(null)

const results = computed(() => {
  const m = props.meta
  const s = q.value.trim().toUpperCase()
  if (!m || !s) return []
  const out: { i: number; name: string; raw: string; orbit: string }[] = []
  const isNum = /^\d+$/.test(s)
  for (let i = 0; i < m.names.length && out.length < 8; i++) {
    const raw = m.names[i]!
    const name = displayName(raw)
    const hit = isNum
      ? String(m.norad[i]).startsWith(s)
      : raw.includes(s) || (name !== raw && name.toUpperCase().includes(s))
    if (hit) out.push({ i, name, raw, orbit: ORBITS[m.orbit[i]!]!.label })
  }
  return out
})

function choose(i: number) {
  emit('select', i)
  q.value = ''
  open.value = false
  input.value?.blur()
}

function onKey(e: KeyboardEvent) {
  const n = results.value.length
  if (e.key === 'ArrowDown' && n) {
    e.preventDefault()
    open.value = true
    active.value = (active.value + 1) % n
  } else if (e.key === 'ArrowUp' && n) {
    e.preventDefault()
    active.value = (active.value - 1 + n) % n
  } else if (e.key === 'Enter') {
    e.preventDefault()
    const r = results.value[active.value]
    if (r) choose(r.i)
  } else if (e.key === 'Escape') {
    if (q.value || open.value) e.stopPropagation()
    q.value = ''
    open.value = false
  }
}

function onInput() {
  open.value = true
  active.value = 0
}

defineExpose({ focus: () => input.value?.focus() })
</script>

<template>
  <div class="search" role="search">
    <label for="sat-q" class="visually-hidden">搜尋衛星</label>
    <span class="mi" aria-hidden="true">search</span>
    <input
      id="sat-q"
      ref="input"
      v-model="q"
      type="text"
      role="combobox"
      autocomplete="off"
      spellcheck="false"
      placeholder="搜尋名稱或編號"
      maxlength="40"
      aria-autocomplete="list"
      aria-controls="sat-q-list"
      :aria-expanded="open && results.length > 0"
      :aria-activedescendant="open && results.length ? `sat-q-${active}` : undefined"
      @input="onInput"
      @keydown="onKey"
      @focus="open = true"
      @blur="open = false"
    />
    <kbd aria-hidden="true">/</kbd>
    <ul v-show="open && results.length" id="sat-q-list" role="listbox" aria-label="搜尋結果">
      <li
        v-for="(r, k) in results"
        :id="`sat-q-${k}`"
        :key="r.i"
        role="option"
        :aria-selected="k === active"
        @mousedown.prevent="choose(r.i)"
        @mouseenter="active = k"
      >
        <span class="name">{{ r.name }}</span>
        <span class="sub">{{ r.name === r.raw ? '' : r.raw + '・' }}{{ r.orbit }}</span>
      </li>
    </ul>
    <p v-if="open && q.trim() && meta && !results.length" class="empty" role="status">
      找不到這顆衛星
    </p>
  </div>
</template>

<style scoped>
.search {
  position: relative;
  display: flex;
  align-items: center;
  flex: 0 1 22rem;
  gap: 0.45rem;
  min-width: 0;
  height: 2.5rem;
  padding: 0 0.75rem;
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 0.75rem;
  background: rgba(15, 23, 42, 0.7);
  color: #94a3b8;
  transition:
    border-color 0.15s,
    background 0.15s;
}
.search:focus-within {
  border-color: rgba(34, 211, 238, 0.6);
  background: rgba(15, 23, 42, 0.92);
  box-shadow: 0 0 0 3px rgba(34, 211, 238, 0.15);
}
input {
  flex: 1;
  min-width: 0;
  border: 0;
  background: transparent;
  color: #f1f5f9;
  font: inherit;
  font-size: 0.9375rem;
}
input::placeholder {
  color: #64748b;
}
input:focus {
  outline: none;
}
kbd {
  padding: 0 0.4rem;
  border: 1px solid rgba(148, 163, 184, 0.25);
  border-radius: 0.3rem;
  color: #64748b;
  font: inherit;
  font-size: 0.75rem;
}
.search:focus-within kbd {
  display: none;
}
@media (max-width: 48em) {
  kbd {
    display: none;
  }
  ul,
  .empty {
    position: fixed;
    top: 3.75rem;
    left: 0.5rem;
    right: 0.5rem;
  }
}
ul,
.empty {
  position: absolute;
  top: calc(100% + 0.4rem);
  left: 0;
  right: 0;
  z-index: 30;
  margin: 0;
  padding: 0.3rem;
  border: 1px solid rgba(148, 163, 184, 0.18);
  border-radius: 0.75rem;
  background: rgba(10, 15, 28, 0.97);
  box-shadow: 0 1rem 2.5rem rgba(0, 0, 0, 0.5);
  list-style: none;
}
.empty {
  padding: 0.75rem;
  color: #94a3b8;
  font-size: 0.875rem;
}
li {
  display: flex;
  flex-direction: column;
  padding: 0.45rem 0.6rem;
  border-radius: 0.5rem;
  cursor: pointer;
}
li[aria-selected='true'] {
  background: rgba(34, 211, 238, 0.12);
}
.name {
  color: #f1f5f9;
  font-size: 0.9375rem;
}
.sub {
  color: #64748b;
  font-size: 0.75rem;
}
</style>
