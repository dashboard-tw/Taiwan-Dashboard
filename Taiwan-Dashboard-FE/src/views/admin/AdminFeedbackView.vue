<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { getAdminFeedback, type AdminFeedback } from '../../api/admin'
import { kindLabel, statusLabel } from '../../api/feedback'
import { usePageTitle } from '../../composables/usePageTitle'

usePageTitle('意見交流')

const FILTERS = [
  { value: 'open', label: '未回覆' },
  { value: 'hidden', label: '已隱藏' },
] as const
type Filter = (typeof FILTERS)[number]['value']

const filter = ref<Filter>('open')
const list = ref<AdminFeedback[] | null>(null)
const error = ref('')

onMounted(async () => {
  try {
    list.value = await getAdminFeedback()
  } catch {
    error.value = '無法載入意見。'
  }
})

const count = (f: Filter) =>
  (list.value ?? []).filter((x) =>
    f === 'hidden' ? !!x.hidden_at : x.status === 'open' && !x.hidden_at,
  ).length
const shown = computed(() =>
  (list.value ?? []).filter((x) =>
    filter.value === 'hidden' ? !!x.hidden_at : x.status === 'open' && !x.hidden_at,
  ),
)

const date = (s: string) => new Date(s).toLocaleDateString('zh-TW')
</script>

<template>
  <div>
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">forum</span>意見交流</h1>
      <div class="tools">
        <RouterLink to="/feedback/want" class="muted">查看公開頁面</RouterLink>
      </div>
    </div>
    <p class="muted">點進意見就能回覆、轉交和修改。</p>
    <nav class="filters" aria-label="篩選">
      <button
        v-for="f in FILTERS"
        :key="f.value"
        type="button"
        class="btn"
        :class="{ on: filter === f.value }"
        :aria-pressed="filter === f.value ? 'true' : 'false'"
        @click="filter = f.value"
      >
        {{ f.label }} {{ count(f.value) }}
      </button>
    </nav>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
    <p v-else-if="!list" class="muted">載入中</p>
    <p v-else-if="!shown.length" class="muted">沒有符合的意見</p>
    <ul v-else class="card block todo">
      <li v-for="f in shown" :key="f.id">
        <RouterLink :to="`/feedback/${f.id}`" class="title">#{{ f.id }} {{ f.title }}</RouterLink>
        <span class="small muted"
          >{{ kindLabel(f.kind) }}・{{ statusLabel(f.status, f.kind) }}・我也要 {{ f.votes }}・{{
            date(f.created_at)
          }}<template v-if="f.hidden_note">・{{ f.hidden_note }}</template></span
        >
      </li>
    </ul>
  </div>
</template>

<style scoped>
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-bottom: var(--font-m);
}
.filters .on {
  border-color: var(--accent);
  color: var(--accent);
}
.todo {
  margin: 0;
  padding: 0;
  list-style: none;
}
.todo li {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 0.75rem var(--font-m);
}
.todo li + li {
  border-top: 1px solid var(--border);
}
.title {
  color: var(--text-primary);
  font-weight: 500;
  overflow-wrap: anywhere;
}
</style>
