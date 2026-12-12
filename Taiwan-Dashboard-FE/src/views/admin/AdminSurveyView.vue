<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  getSurveyNotes,
  getSurveySummary,
  type SurveyNoteFilter,
  type SurveyNotePage,
  type SurveySummary,
} from '../../api/admin'
import AdminPager from '../../components/admin/AdminPager.vue'
import DonutList from '../../components/dash/DonutList.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { STATUS_ICONS, STATUS_LABELS, statusColor } from '../../lib/accountStatus'
import { IDENTITIES, PURPOSES, PUSH, TOPICS, topicNames } from '../../lib/apiSurvey'

usePageTitle('API 使用調查')

const data = ref<SurveySummary | null>(null)
const error = ref('')
onMounted(async () => {
  try {
    data.value = await getSurveySummary()
  } catch {
    error.value = '調查統計暫時無法取得'
  }
})

const groups = computed(() =>
  data.value
    ? [
        { title: '身分類別', rows: data.value.identity, labels: IDENTITIES },
        { title: '資料用途', rows: data.value.purpose, labels: PURPOSES },
        { title: '關注的資料', rows: data.value.topics, labels: TOPICS },
        { title: '希望新增 MQTT 即時推送', rows: data.value.wants_push ?? [], labels: PUSH },
      ]
    : [],
)
const COLORS = ['#5a9cf8', '#3fb27f', '#f0a43a', '#9b7cf0', '#ed5a5a', '#8a8f98', '#4fb3a9']
const donuts = computed(() =>
  data.value
    ? [
        { title: '身分類別', rows: data.value.identity, labels: IDENTITIES },
        { title: '資料用途', rows: data.value.purpose, labels: PURPOSES },
        { title: '希望新增 MQTT 即時推送', rows: data.value.wants_push ?? [], labels: PUSH },
      ].map((g) => ({
        title: g.title,
        items: g.rows.map((r, i) => ({
          label: g.labels[r.value] ?? r.value,
          value: r.count,
          color: COLORS[i % COLORS.length]!,
          note: `仍有 key ${r.active}`,
        })),
      }))
    : [],
)
const topicGroup = computed(() => groups.value.find((g) => g.title === '關注的資料'))
const withApp = computed(() => data.value?.with_app ?? 0)
const withSuggestion = computed(() => data.value?.with_suggestion ?? 0)

const filter = reactive<SurveyNoteFilter>({
  has: '',
  identity: '',
  purpose: '',
  topic: '',
  order: 'new',
  page: 1,
})
const notes = ref<SurveyNotePage | null>(null)
const notesError = ref('')
let seq = 0
async function loadNotes() {
  const n = ++seq
  notesError.value = ''
  try {
    const res = await getSurveyNotes({ ...filter })
    if (n === seq) notes.value = res
  } catch {
    if (n === seq) notesError.value = '留言暫時無法取得'
  }
}
watch(
  () => [filter.has, filter.identity, filter.purpose, filter.topic, filter.order],
  () => {
    filter.page = 1
    void loadNotes()
  },
)
watch(
  () => filter.page,
  () => void loadNotes(),
)
onMounted(loadNotes)
const filtered = computed(() => !!(filter.has || filter.identity || filter.purpose || filter.topic))
function resetFilter() {
  Object.assign(filter, { has: '', identity: '', purpose: '', topic: '', order: 'new' })
}
const activePct = computed(() =>
  data.value?.respondents
    ? Math.round((data.value.active_respondents / data.value.respondents) * 100)
    : 0,
)
const pct = (n: number) =>
  data.value?.respondents ? Math.round((n / data.value.respondents) * 100) : 0

function date(iso: string) {
  return new Date(iso).toLocaleDateString('zh-TW', { timeZone: 'Asia/Taipei' })
}
</script>

<template>
  <div>
    <h1 class="page-title">
      <span class="mi" aria-hidden="true">poll</span>API 使用調查
      <span v-if="data" class="tools muted"
        >{{ data.respondents }} 人填寫・仍有 key {{ data.active_respondents }} 人</span
      >
    </h1>
    <p class="legend small">
      <span><i :style="{ background: statusColor('active') }"></i>仍有 key</span>
      <span><i :style="{ background: statusColor('revoked') }"></i>已停用 key</span>
    </p>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>

    <div class="grid">
      <section class="panel s8 combo even">
        <div v-for="g in donuts.slice(0, 2)" :key="g.title">
          <div class="panel-head">
            <h2>{{ g.title }}</h2>
          </div>
          <DonutList :items="g.items" total-label="人" />
        </div>
      </section>
      <div class="s4 minis">
        <div class="stat">
          <span class="stat-label"
            ><span class="chip mi" aria-hidden="true">poll</span>填寫人數</span
          >
          <span class="stat-value">{{ data ? data.respondents : '—' }}<small>人</small></span>
        </div>
        <div class="stat">
          <span class="stat-label"
            ><span class="chip mi" aria-hidden="true">key</span>仍有 key</span
          >
          <span class="stat-value"
            >{{ data ? data.active_respondents : '—' }}<small>人，{{ activePct }}%</small></span
          >
          <span class="meter"><span :style="{ width: `${activePct}%` }"></span></span>
        </div>
        <div class="stat">
          <span class="stat-label"
            ><span class="chip mi" aria-hidden="true">apps</span>留下應用</span
          >
          <span class="stat-value">{{ withApp }}<small>人</small></span>
        </div>
        <div class="stat">
          <span class="stat-label"
            ><span class="chip mi" aria-hidden="true">lightbulb</span>留下建議</span
          >
          <span class="stat-value">{{ withSuggestion }}<small>人</small></span>
        </div>
      </div>
      <div class="side s4">
        <section v-for="g in donuts.slice(2)" :key="g.title" class="panel">
          <div class="panel-head">
            <h2>{{ g.title }}</h2>
          </div>
          <DonutList :items="g.items" total-label="人" />
        </section>
        <section v-if="topicGroup" class="card block">
          <h2>{{ topicGroup.title }}</h2>
          <ul class="bars">
            <li v-for="r in topicGroup.rows" :key="r.value">
              <span class="label">{{ topicGroup.labels[r.value] ?? r.value }}</span>
              <span class="bar" :title="`仍有 key ${r.active}・已停用 ${r.count - r.active}`">
                <i :style="{ width: `${pct(r.active)}%`, background: statusColor('active') }"></i>
                <i
                  v-if="r.count > r.active"
                  :style="{
                    width: `${pct(r.count - r.active)}%`,
                    background: statusColor('revoked'),
                  }"
                ></i>
              </span>
              <span class="num">{{ r.count }} 人</span>
            </li>
            <li v-if="topicGroup.rows.length === 0" class="muted">還沒有人填寫</li>
          </ul>
        </section>
      </div>
      <section class="card block s8">
        <h2>
          應用與建議<span v-if="notes" class="muted small">共 {{ notes.total }} 筆</span>
        </h2>
        <div class="note-filters">
          <label>
            <span>內容</span>
            <select v-model="filter.has" class="select">
              <option value="">全部</option>
              <option value="suggestion">有建議</option>
              <option value="app">有應用</option>
            </select>
          </label>
          <label>
            <span>身分</span>
            <select v-model="filter.identity" class="select">
              <option value="">全部</option>
              <option v-for="(label, v) in IDENTITIES" :key="v" :value="v">{{ label }}</option>
            </select>
          </label>
          <label>
            <span>用途</span>
            <select v-model="filter.purpose" class="select">
              <option value="">全部</option>
              <option v-for="(label, v) in PURPOSES" :key="v" :value="v">{{ label }}</option>
            </select>
          </label>
          <label>
            <span>關注</span>
            <select v-model="filter.topic" class="select">
              <option value="">全部</option>
              <option v-for="(label, v) in TOPICS" :key="v" :value="v">{{ label }}</option>
            </select>
          </label>
          <label>
            <span>排序</span>
            <select v-model="filter.order" class="select">
              <option value="new">新到舊</option>
              <option value="old">舊到新</option>
            </select>
          </label>
          <button v-if="filtered" type="button" class="btn" @click="resetFilter">清除篩選</button>
        </div>
        <p v-if="notesError" class="notice bad" role="alert">{{ notesError }}</p>
        <table v-if="notes" class="note-table">
          <thead>
            <tr>
              <th>日期</th>
              <th>key</th>
              <th>身分</th>
              <th>用途</th>
              <th>關注</th>
              <th>應用</th>
              <th>建議</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(n, i) in notes.notes" :key="`${notes.page}-${i}`">
              <td>{{ date(n.updated_at) }}</td>
              <td class="nowrap">
                <span
                  class="mi status"
                  :style="{ color: statusColor(n.active ? 'active' : 'revoked') }"
                  aria-hidden="true"
                  >{{ STATUS_ICONS[n.active ? 'active' : 'revoked'] }}</span
                >
                {{ n.active ? '仍有 key' : STATUS_LABELS.revoked }}
              </td>
              <td>{{ IDENTITIES[n.identity] ?? n.identity }}</td>
              <td>{{ PURPOSES[n.purpose] ?? n.purpose }}</td>
              <td>{{ topicNames(n.topics) }}</td>
              <td>
                {{ n.app_name || '—' }}
                <a
                  v-if="n.app_url"
                  class="sub"
                  :href="n.app_url"
                  target="_blank"
                  rel="noopener nofollow"
                  >{{ n.app_url }}</a
                >
              </td>
              <td class="suggestion">{{ n.suggestion || '—' }}</td>
            </tr>
            <tr v-if="notes.notes.length === 0">
              <td colspan="7" class="muted">{{ filtered ? '沒有符合的留言' : '還沒有留言' }}</td>
            </tr>
          </tbody>
        </table>
        <ul v-if="notes" class="note-cards">
          <li v-for="(n, i) in notes.notes" :key="`${notes.page}-${i}`">
            <div class="nc-meta">
              <span>{{ date(n.updated_at) }}</span>
              <span>{{ IDENTITIES[n.identity] ?? n.identity }}</span>
              <span>{{ PURPOSES[n.purpose] ?? n.purpose }}</span>
              <span class="nc-key" :class="{ off: !n.active }">
                <span
                  class="mi"
                  :style="{ color: statusColor(n.active ? 'active' : 'revoked') }"
                  aria-hidden="true"
                  >{{ STATUS_ICONS[n.active ? 'active' : 'revoked'] }}</span
                >{{ n.active ? '仍有 key' : STATUS_LABELS.revoked }}
              </span>
            </div>
            <p v-if="n.suggestion" class="nc-text">{{ n.suggestion }}</p>
            <p v-if="n.app_name || n.app_url" class="nc-app">
              <span class="mi" aria-hidden="true">apps</span>
              <span>{{ n.app_name || '未命名應用' }}</span>
              <a v-if="n.app_url" :href="n.app_url" target="_blank" rel="noopener nofollow">{{
                n.app_url.replace(/^https?:\/\//, '')
              }}</a>
            </p>
            <div v-if="n.topics.length" class="nc-topics">
              <span v-for="t in n.topics" :key="t">{{ TOPICS[t] ?? t }}</span>
            </div>
          </li>
          <li v-if="notes.notes.length === 0" class="muted">
            {{ filtered ? '沒有符合的留言' : '還沒有留言' }}
          </li>
        </ul>
        <AdminPager
          v-if="notes"
          :page="notes.page"
          :pages="notes.pages"
          label="留言分頁"
          @go="filter.page = $event"
        />
        <span v-else class="skeleton" style="display: block; height: 6rem"></span>
      </section>
    </div>
  </div>
</template>

<style scoped>
.combo.even {
  grid-template-columns: 1fr 1fr;
}
@media (max-width: 47.4375em) {
  .combo.even {
    grid-template-columns: minmax(0, 1fr);
  }
}
.side {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
.side > * {
  margin: 0;
}
.grid > .block {
  margin-bottom: 0;
}
.bars {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
  font-size: 0.875rem;
}
.bars li {
  display: grid;
  grid-template-columns: 7.5rem 1fr 3.5rem;
  align-items: center;
  gap: 8px;
}
.bar {
  display: flex;
  gap: 2px;
  height: 0.6rem;
  border-radius: 3px;
  background: var(--surface-muted);
  overflow: hidden;
}
.bar i {
  display: block;
  height: 100%;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem 1.25rem;
  margin: calc(-1 * var(--font-m) / 2) 0 var(--font-m);
}
.legend span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.legend i {
  width: 0.75rem;
  height: 0.75rem;
  border-radius: 3px;
}
.small {
  font-size: var(--font-s);
}
.nowrap {
  white-space: nowrap;
}
.status {
  font-size: 1rem;
  vertical-align: -3px;
}
.num {
  color: var(--text-muted);
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.suggestion {
  min-width: 16rem;
  white-space: pre-wrap;
}
.note-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 0.75rem 1rem;
  margin-bottom: 0.75rem;
}
.note-filters label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.note-filters .select {
  min-width: 7rem;
}
@media (max-width: 47.4375em) {
  .note-filters {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  }
  .note-filters .select {
    width: 100%;
    min-width: 0;
  }
}
.note-cards {
  display: none;
  margin: 0;
  padding: 0;
  list-style: none;
}
.note-cards > li {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.875rem 0;
  border-bottom: 1px solid var(--border);
}
.note-cards > li:first-child {
  border-top: 1px solid var(--border);
}
.nc-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.25rem 0.75rem;
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.nc-meta > span:first-child {
  color: var(--text-primary);
  font-weight: 600;
}
.nc-key {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  margin-left: auto;
}
.nc-key .mi {
  font-size: 1rem;
}
.nc-text {
  margin: 0;
  padding: 0.5rem 0.75rem;
  border-left: 3px solid var(--accent);
  border-radius: 0 var(--radius) var(--radius) 0;
  background: var(--surface-muted);
  line-height: 1.6;
}
.nc-app {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.25rem 0.5rem;
  margin: 0;
  font-size: 0.875rem;
}
.nc-app .mi {
  color: var(--text-muted);
  font-size: 1.05rem;
}
.nc-app a {
  min-width: 0;
  overflow-wrap: anywhere;
  font-size: 0.8125rem;
}
.nc-topics {
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem;
}
.nc-topics span {
  padding: 0.125rem 0.5rem;
  border: 1px solid var(--border);
  border-radius: 999px;
  color: var(--text-secondary);
  font-size: 0.75rem;
}
@media (max-width: 75em) {
  .note-table {
    display: none;
  }
  .note-cards {
    display: block;
  }
}
</style>
