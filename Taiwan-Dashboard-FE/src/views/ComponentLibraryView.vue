<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getComponents, peekComponents } from '../api/client'
import type { ComponentInfo, Topic } from '../api/types'
import ComponentCard from '../components/ComponentCard.vue'
import CardSkeleton from '../components/skeleton/CardSkeleton.vue'
import { usePageTitle } from '../composables/usePageTitle'
import { slotOf, UNKNOWN_SLOTS } from '../lib/layoutHints'
import { TOPICS as TOPIC_LIST } from '../lib/topics'

usePageTitle('元件庫')

const TOPICS: { id: Topic | ''; label: string }[] = [
  { id: '', label: '全部' },
  ...TOPIC_LIST.map((t) => ({ id: t.slug, label: t.title })),
]

const list = ref<ComponentInfo[] | null>(peekComponents())
const error = ref(false)
getComponents()
  .then((l) => (list.value = l))
  .catch(() => (error.value = !list.value))

const route = useRoute()
const router = useRouter()
const q = ref(typeof route.query.q === 'string' ? route.query.q : '')
const searchBox = ref<HTMLInputElement | null>(null)
function focusSearch() {
  if (route.query.focus === '1') void nextTick(() => searchBox.value?.focus())
}
onMounted(focusSearch)
watch(() => route.query.focus, focusSearch)
watch(q, (v) => {
  void router.replace({ query: v.trim() ? { q: v.trim() } : {} })
})
const topic = ref<Topic | ''>('')
const TOPIC_TITLE = new Map<string, string>(TOPIC_LIST.map((t) => [t.slug, t.title]))
const SYNONYMS: Record<string, string[]> = {
  長輩: ['長者', '老人', '長照'],
  老人: ['長者', '長照'],
  小孩: ['兒少', '幼兒', '兒童', '出生'],
  育兒: ['幼兒', '兒少', '育嬰', '出生'],
  托育: ['幼兒園', '托嬰', '育嬰'],
  酒駕: ['酒後'],
  外勞: ['移工'],
  長照: ['長者', '老人', '照顧', '護理之家'],
  高齡: ['長者', '老人', '老化', '長照'],
  失能: ['長照', '照顧', '身心障礙'],
}
const searching = computed(() => q.value.trim() !== '')
const shown = computed(() => {
  const s = q.value.trim()
  const words = [s, ...(SYNONYMS[s] ?? [])]
  return (list.value ?? []).filter((c) => {
    if (!s) return !topic.value || c.topic === topic.value
    const text = [c.name, c.short_desc, c.long_desc, c.slug, TOPIC_TITLE.get(c.topic) ?? ''].join(
      ' ',
    )
    return words.some((w) => text.includes(w))
  })
})
const skeleton = computed(() => (list.value ? list.value.map(slotOf) : UNKNOWN_SLOTS))
</script>

<template>
  <div class="page">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">apps</span>元件庫</h1>
      <span class="tools">
        <input
          ref="searchBox"
          v-model="q"
          class="search"
          type="search"
          placeholder="搜尋元件"
          aria-label="搜尋元件"
        />
      </span>
    </div>
    <div v-if="!searching" class="filters" role="group" aria-label="依主題篩選">
      <button
        v-for="t in TOPICS"
        :key="t.id"
        type="button"
        :class="{ active: topic === t.id }"
        :aria-pressed="topic === t.id"
        @click="topic = t.id"
      >
        {{ t.label }}
      </button>
    </div>

    <div v-if="error" class="placeholder">
      <span class="mi" aria-hidden="true">error</span>
      <p>元件庫載入失敗</p>
    </div>
    <div v-else-if="!list" class="component-grid">
      <CardSkeleton
        v-for="(s, i) in skeleton"
        :key="i"
        :class="{ wide: s.wide }"
        :kind="s.kind"
        :pills="s.pills"
      />
    </div>
    <div v-else class="component-grid">
      <ComponentCard v-for="c in shown" :key="c.slug" :component="c" />
      <p v-if="shown.length === 0" class="muted">沒有符合的元件</p>
    </div>
  </div>
</template>

<style scoped>
.search {
  width: 12rem;
  padding: 3px 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
  font-size: 0.875rem;
}
.filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: calc(-1 * var(--font-m) / 2) 0 var(--font-m);
}
.filters button {
  padding: 2px 10px;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: none;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.875rem;
  cursor: pointer;
}
.filters button.active {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}
.placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 50vh;
  color: var(--text-muted);
}
.placeholder .mi {
  font-size: 2.5rem;
  margin-bottom: 0.5rem;
}
@media (max-width: 47.4375em) {
  .search {
    width: 8rem;
  }
}
</style>
