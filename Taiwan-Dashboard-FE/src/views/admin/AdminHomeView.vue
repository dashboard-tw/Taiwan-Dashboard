<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { getAdminOverview, type AdminOverview } from '../../api/admin'
import AreaTrend from '../../components/dash/AreaTrend.vue'
import StatWave from '../../components/dash/StatWave.vue'
import DonutList from '../../components/dash/DonutList.vue'
import RingGauge from '../../components/dash/RingGauge.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { formatNumber } from '../../lib/format'

usePageTitle('後台總覽')

const data = ref<AdminOverview | null>(null)
const error = ref('')

async function load() {
  try {
    data.value = await getAdminOverview()
    error.value = ''
  } catch {
    error.value = '後台數據暫時無法取得'
  }
}
let timer: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  void load()
  timer = setInterval(load, 60_000)
})
onBeforeUnmount(() => clearInterval(timer))

function mb(bytes: number) {
  return formatNumber(bytes / 1024 / 1024, 1)
}

const days = computed(() => data.value?.days ?? [])
const labels = computed(() => days.value.map((d) => d.day.slice(5).replace('-', '/')))
const today = computed(() => days.value.at(-1)?.api_requests ?? data.value?.api.requests_today ?? 0)
const yesterday = computed(() => days.value.at(-2)?.api_requests ?? 0)
const prevWeek = computed(() => days.value.slice(-8, -1).map((d) => d.api_requests))
const weekAvg = computed(() =>
  prevWeek.value.length
    ? Math.round(prevWeek.value.reduce((a, b) => a + b, 0) / prevWeek.value.length)
    : null,
)
const change = computed(() =>
  yesterday.value ? Math.round(((today.value - yesterday.value) / yesterday.value) * 100) : null,
)
const datasetTotal = computed(() => {
  const d = data.value?.datasets
  return d ? d.ok + d.stale + d.error + d.pending + d.processing : 0
})
const okPct = computed(() =>
  datasetTotal.value ? Math.round(((data.value?.datasets.ok ?? 0) / datasetTotal.value) * 100) : 0,
)
const successPct = computed(() => {
  const r = data.value?.runs_24h
  return r && r.total ? Math.round(((r.total - r.failed) / r.total) * 100) : 100
})

const METRICS = [
  { key: 'api', label: 'API 呼叫', unit: '次', color: '#5a9cf8' },
  { key: 'users', label: '新增帳號', unit: '個', color: '#3fb27f' },
  { key: 'fail', label: '管線失敗', unit: '次', color: '#ed5a5a' },
] as const
const metric = ref<(typeof METRICS)[number]['key']>('api')
const current = computed(() => METRICS.find((m) => m.key === metric.value)!)
const trend = computed(() => [
  {
    name: current.value.label,
    data: days.value.map((d) =>
      metric.value === 'api'
        ? d.api_requests
        : metric.value === 'users'
          ? d.new_users
          : d.pipeline_failures,
    ),
  },
])
const trendTotal = computed(() => trend.value[0].data.reduce((a, b) => a + b, 0))
const sources = computed(() => {
  const d = data.value?.datasets
  if (!d) return []
  return [
    { label: '正常', value: d.ok, color: '#3fb27f' },
    { label: '延遲', value: d.stale, color: '#f0a43a' },
    { label: '錯誤', value: d.error, color: '#ed5a5a' },
    { label: '處理中', value: d.processing, color: '#5a9cf8' },
    { label: '等待中', value: d.pending, color: '#8a8f98' },
  ]
})

function time(iso: string | null) {
  if (!iso) return '—'
  return new Date(iso).toLocaleString('zh-TW', {
    timeZone: 'Asia/Taipei',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}
</script>

<template>
  <div>
    <h1 class="page-title"><span class="mi" aria-hidden="true">space_dashboard</span>後台總覽</h1>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>

    <template v-if="data">
      <div class="grid">
        <section class="panel s8 hero">
          <div class="hero-text">
            <h2 class="hero-title">今日 API 呼叫</h2>
            <p class="big">
              {{ formatNumber(today) }}<small> 次</small>
              <span v-if="change !== null" class="trend" :class="change >= 0 ? 'up' : 'down'"
                ><span class="mi" aria-hidden="true">{{
                  change >= 0 ? 'arrow_upward' : 'arrow_downward'
                }}</span
                >{{ Math.abs(change) }}%</span
              >
            </p>
            <p class="muted small">
              近 7 天 {{ formatNumber(data.api.requests_7d) }} 次，流量
              {{ mb(data.api.bytes_today) }} MB
            </p>
            <p class="tags">
              <span class="pill">憑證 {{ data.api.clients }}</span>
              <span class="pill">使用中帳號 {{ data.api.accounts }}</span>
              <span class="pill" :class="{ hot: data.api.rejected_today > 0 }"
                >今日被拒絕 {{ data.api.rejected_today }}</span
              >
            </p>
          </div>
          <dl v-if="days.length > 1" class="hero-side">
            <div>
              <dt>昨天</dt>
              <dd>{{ formatNumber(yesterday) }}<small> 次</small></dd>
            </div>
            <div v-if="weekAvg !== null">
              <dt>近 7 天平均</dt>
              <dd>{{ formatNumber(weekAvg) }}<small> 次</small></dd>
            </div>
          </dl>
          <AreaTrend
            class="hero-wave"
            mini
            wave
            :labels="labels"
            :series="[{ name: 'API', data: days.map((d) => d.api_requests) }]"
            height="100%"
            aria-hidden="true"
          />
        </section>
        <div class="s4 minis">
          <RouterLink to="/admin/users" class="stat">
            <span class="stat-label"
              ><span class="chip mi" aria-hidden="true">group</span>帳號</span
            >
            <span class="stat-value">{{ formatNumber(data.users.total) }}</span>
            <span class="stat-note"
              >近 7 天新增 {{ data.users.new_7d }}，登入 {{ data.users.active_7d }}</span
            >
          </RouterLink>
          <RouterLink to="/admin/pipeline" class="stat">
            <span class="stat-label"
              ><span class="chip mi" aria-hidden="true">database</span>資料來源</span
            >
            <span class="stat-value"
              >{{ data.datasets.ok }}<small>/ {{ datasetTotal }}</small></span
            >
            <span class="meter"><span :style="{ width: `${okPct}%` }"></span></span>
          </RouterLink>
        </div>

        <section class="panel s8 combo">
          <div>
            <div class="panel-head">
              <h2>近 14 天</h2>
              <span class="muted small">共 {{ formatNumber(trendTotal) }} {{ current.unit }}</span>
              <div class="actions seg" role="group" aria-label="切換數據">
                <button
                  v-for="m in METRICS"
                  :key="m.key"
                  type="button"
                  :aria-pressed="metric === m.key"
                  @click="metric = m.key"
                >
                  {{ m.label }}
                </button>
              </div>
            </div>
            <AreaTrend
              :labels="labels"
              :series="trend"
              :colors="[current.color]"
              :unit="current.unit"
              height="16rem"
            />
          </div>
          <div>
            <div class="panel-head"><h2>近 24 小時執行</h2></div>
            <RingGauge :value="successPct" label="成功率" color="#3fb27f" :warn-at="101" />
            <ul class="pairs">
              <li>
                <span class="chip mi" aria-hidden="true">play_circle</span>
                <span
                  ><span class="muted small">執行</span
                  ><strong>{{ formatNumber(data.runs_24h.total) }} 次</strong></span
                >
              </li>
              <li>
                <span class="chip mi tone-red" aria-hidden="true">error</span>
                <span
                  ><span class="muted small">失敗</span
                  ><strong>{{ formatNumber(data.runs_24h.failed) }} 次</strong></span
                >
              </li>
              <li>
                <span class="chip mi tone-4" aria-hidden="true">devices</span>
                <span
                  ><span class="muted small">登入中裝置</span
                  ><strong>{{ formatNumber(data.users.sessions) }}</strong></span
                >
              </li>
              <li>
                <span class="chip mi tone-3" aria-hidden="true">admin_panel_settings</span>
                <span
                  ><span class="muted small">管理員 / 停用</span
                  ><strong>{{ data.users.admins }} / {{ data.users.disabled }}</strong></span
                >
              </li>
            </ul>
          </div>
        </section>
        <div class="s4 stack">
          <div class="minis">
            <RouterLink to="/admin/components" class="stat">
              <span class="stat-label"
                ><span class="chip mi" aria-hidden="true">widgets</span>元件</span
              >
              <span class="stat-value">{{ formatNumber(data.components.published) }}</span>
              <span class="stat-note"
                >草稿 {{ data.components.draft }}，儀表板 {{ data.components.dashboards }}</span
              >
            </RouterLink>
            <RouterLink
              to="/admin/pipeline"
              class="stat"
              :class="{ hot: data.runs_24h.failed > 0 }"
            >
              <span class="stat-label"
                ><span class="chip mi" aria-hidden="true">error</span>近 24 小時失敗</span
              >
              <span class="stat-value"
                >{{ formatNumber(data.runs_24h.failed) }}<small>次</small></span
              >
              <span class="stat-note">共執行 {{ formatNumber(data.runs_24h.total) }} 次</span>
              <StatWave :data="days.map((d) => d.pipeline_failures)" />
            </RouterLink>
          </div>
          <section class="panel">
            <div class="panel-head">
              <h2>資料來源狀態</h2>
              <div class="actions"><RouterLink to="/admin/pipeline">資料管線</RouterLink></div>
            </div>
            <DonutList :items="sources" total-label="資料集" />
          </section>
        </div>

        <section class="panel s6">
          <div class="panel-head">
            <h2>需要處理的資料來源</h2>
            <span class="muted small">{{ data.problems.length }} 個</span>
          </div>
          <p v-if="!data.problems.length" class="ok">所有資料來源都正常更新。</p>
          <ul v-else class="feed">
            <li v-for="p in data.problems" :key="p.id">
              <span class="dot" :class="p.status"></span>
              <span class="feed-body"
                >{{ p.name }}<span class="sub">{{ p.id }} · {{ time(p.last_ingested_at) }}</span
                ><span v-if="p.last_error" class="error-cell">{{ p.last_error }}</span></span
              >
              <span :class="p.status === 'error' ? 'bad' : 'warn'">{{
                p.status === 'error' ? '錯誤' : '延遲'
              }}</span>
            </li>
          </ul>
        </section>
        <section class="panel s6">
          <div class="panel-head">
            <h2>最近失敗的執行</h2>
            <span class="muted small">{{ data.failures.length }} 筆</span>
          </div>
          <p v-if="!data.failures.length" class="ok">沒有失敗紀錄。</p>
          <ul v-else class="feed">
            <li v-for="(f, i) in data.failures" :key="i">
              <span class="dot error"></span>
              <span class="feed-body"
                >{{ f.dataset }}<span v-if="f.error" class="error-cell">{{ f.error }}</span></span
              >
              <span class="muted small nowrap">{{ time(f.started_at) }}</span>
            </li>
          </ul>
        </section>
      </div>
    </template>
    <div v-else class="grid">
      <span class="skeleton s6" style="height: 11rem"></span>
      <span v-for="i in 3" :key="i" class="skeleton s2" style="height: 11rem"></span>
      <span class="skeleton s8" style="height: 20rem"></span>
      <span class="skeleton s4" style="height: 20rem"></span>
    </div>
  </div>
</template>

<style scoped>
.hero {
  position: relative;
  overflow: hidden;
  isolation: isolate;
}
.hero {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1rem 2rem;
}
.hero-text,
.hero-side {
  position: relative;
  z-index: 1;
}
.hero-side {
  display: flex;
  gap: 2.5rem;
  margin: 0;
}
.hero-side dt {
  color: var(--text-muted);
  font-size: 0.85rem;
}
.hero-side dd {
  margin: 0.15rem 0 0;
  font-size: 1.5rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.hero-side dd small {
  color: var(--text-muted);
  font-size: 0.8rem;
  font-weight: 400;
}
.hero-wave {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  mask-image: linear-gradient(to right, rgb(0 0 0 / 35%), #000 45%, #000 60%, rgb(0 0 0 / 40%) 80%);
}
.hero p {
  margin: 0;
}
.hero-title {
  margin: 0 0 0.5rem;
  color: var(--accent);
  font-size: 1.05rem;
}
.big {
  display: flex;
  align-items: baseline;
  gap: 0.5rem;
  font-size: 2.25rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.big small {
  font-size: 0.9rem;
  font-weight: 400;
  color: var(--text-muted);
}
.tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  margin-top: 0.75rem !important;
}
.pill {
  padding: 1px 10px;
  border-radius: 999px;
  background: var(--surface-muted);
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.pill.hot {
  background: color-mix(in srgb, #ed5a5a 18%, transparent);
  color: var(--danger-text);
}
.gauge {
  display: flex;
  flex-direction: column;
}
.tone-red {
  --tone: #ed5a5a;
}
.pairs {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.9rem 0.75rem;
  margin: auto 0 0;
  padding: 0;
  list-style: none;
}
.pairs li {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}
.pairs li > span:last-child {
  display: flex;
  flex-direction: column;
}
.feed {
  margin: 0;
  padding: 0;
  list-style: none;
}
.feed li {
  display: grid;
  grid-template-columns: 0.6rem minmax(0, 1fr) auto;
  gap: 0.75rem;
  align-items: start;
  padding: 0.55rem 0;
  border-bottom: 1px solid var(--border);
  font-size: 0.875rem;
}
.feed li:last-child {
  border-bottom: 0;
}
.dot {
  width: 0.6rem;
  height: 0.6rem;
  margin-top: 0.4rem;
  border-radius: 50%;
  background: #f0a43a;
}
.dot.error {
  background: #ed5a5a;
}
.feed-body {
  min-width: 0;
  overflow-wrap: anywhere;
}
.nowrap {
  white-space: nowrap;
}
.error-cell {
  display: block;
  margin-top: 2px;
}
@media (max-width: 47.4375em) {
  .hero {
    padding-bottom: 4.5rem;
  }
  .hero-side {
    display: grid;
    grid-template-columns: 1fr 1fr;
    width: 100%;
    padding-top: 0.75rem;
    border-top: 1px solid var(--border);
  }
  .hero-wave {
    top: auto;
    height: 4.5rem !important;
    mask-image: none;
  }
}
</style>
