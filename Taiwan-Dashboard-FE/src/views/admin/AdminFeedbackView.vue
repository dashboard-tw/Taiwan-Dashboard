<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { getAdminFeedback, type AdminFeedback } from '../../api/admin'
import { kindLabel, statusLabel } from '../../api/feedback'
import BarRank from '../../components/dash/BarRank.vue'
import DonutList from '../../components/dash/DonutList.vue'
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

const items = computed(() => (list.value ?? []).filter((x) => !x.hidden_at))
const votes = computed(() => items.value.reduce((a, x) => a + x.votes, 0))
const handled = computed(() => items.value.filter((x) => x.status !== 'open').length)
const handledPct = computed(() =>
  items.value.length ? Math.round((handled.value / items.value.length) * 100) : 0,
)
const STATUS_COLORS: Record<string, string> = {
  open: '#f0a43a',
  forwarded: '#9b7cf0',
  replied: '#5a9cf8',
  done: '#3fb27f',
  declined: '#8a8f98',
}
const STATUS_NAMES: Record<string, string> = {
  open: '未回覆',
  forwarded: '已轉交機關',
  replied: '已回覆',
  done: '已上線或已修正',
  declined: '暫不處理',
}
const statusItems = computed(() =>
  Object.keys(STATUS_NAMES).map((k) => ({
    label: STATUS_NAMES[k]!,
    value: items.value.filter((x) => x.status === k).length,
    color: STATUS_COLORS[k]!,
  })),
)
const topVoted = computed(() =>
  [...items.value]
    .sort((a, b) => b.votes - a.votes)
    .slice(0, 6)
    .map((x) => ({ label: `#${x.id} ${x.title}`, value: x.votes })),
)
const agencies = computed(() => {
  const m = new Map<string, number>()
  for (const x of items.value) for (const a of x.forwarded_to ?? []) m.set(a, (m.get(a) ?? 0) + 1)
  return [...m]
    .map(([label, value]) => ({ label, value }))
    .sort((a, b) => b.value - a.value)
    .slice(0, 6)
})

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
    <div class="grid">
      <div class="stat s3">
        <span class="stat-label"><span class="chip mi" aria-hidden="true">forum</span>意見</span>
        <span class="stat-value">{{ list ? items.length : '—' }}<small>則</small></span>
        <span class="stat-note"
          >想要的資料 {{ items.filter((x) => x.kind === 'want').length }}，資料有問題
          {{ items.filter((x) => x.kind === 'issue').length }}</span
        >
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">task_alt</span>已處理</span
        >
        <span class="stat-value"
          >{{ handled }}<small>則，{{ handledPct }}%</small></span
        >
        <span class="meter"><span :style="{ width: `${handledPct}%` }"></span></span>
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">mark_chat_unread</span>未回覆</span
        >
        <span class="stat-value">{{ count('open') }}<small>則</small></span>
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">thumb_up</span>我也要</span
        >
        <span class="stat-value">{{ votes }}<small>票</small></span>
        <span class="stat-note">已隱藏 {{ count('hidden') }} 則</span>
      </div>
    </div>

    <div class="grid">
      <div class="main-col s8">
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
            <RouterLink :to="`/feedback/${f.id}`" class="title"
              >#{{ f.id }} {{ f.title }}</RouterLink
            >
            <span class="small muted"
              >{{ kindLabel(f.kind) }}・{{ statusLabel(f.status, f.kind) }}・我也要
              {{ f.votes }}・{{ date(f.created_at)
              }}<template v-if="f.hidden_note">・{{ f.hidden_note }}</template></span
            >
          </li>
        </ul>
      </div>
      <div class="side s4">
        <section class="panel">
          <div class="panel-head"><h2>處理狀態</h2></div>
          <DonutList :items="statusItems" total-label="則" />
        </section>
        <section class="panel">
          <div class="panel-head"><h2>最多人要</h2></div>
          <BarRank :items="topVoted" unit="票" />
        </section>
        <section v-if="agencies.length" class="panel">
          <div class="panel-head"><h2>轉交最多的機關</h2></div>
          <BarRank :items="agencies" unit="則" />
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.main-col > p:first-child {
  margin-top: 0;
}
.side {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
.side .panel {
  margin: 0;
}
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
