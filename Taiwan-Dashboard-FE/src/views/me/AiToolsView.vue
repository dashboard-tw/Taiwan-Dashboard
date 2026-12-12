<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ask } from '../../lib/ask'
import type { ApexOptions } from 'apexcharts'
import { computed, onMounted, ref } from 'vue'
import { ApiError } from '../../api/client'
import ApexChart from '../../components/charts/ApexChart.vue'
import { getOAuthApps, revokeOAuthApp, type OAuthApp } from '../../api/me'
import { useApiClients } from '../../composables/useApiClients'
import { usePageTitle } from '../../composables/usePageTitle'
import ToolRanking from './ToolRanking.vue'
import StatWave from '../../components/dash/StatWave.vue'
import './me.css'

usePageTitle('AI 工具')
const api = useApiClients()

const apps = ref<OAuthApp[] | null>(null)
const error = ref('')
const busy = ref<number | null>(null)
const notice = ref('')

async function load() {
  try {
    apps.value = await getOAuthApps()
    error.value = ''
  } catch {
    error.value = '無法載入已授權的 AI 工具，請重新整理。'
  }
}
onMounted(() => {
  void load()
  void api.load()
})

const lastUsed = computed(() => {
  const t = (apps.value ?? [])
    .map((a) => a.last_used_at)
    .filter((v): v is string => !!v)
    .sort()
    .at(-1)
  return t ? when(t) : '—'
})

const COLORS = ['#9b7cf0', '#5a9cf8', '#3fb27f', '#f0a43a', '#ed5a5a', '#8a8f98']
const days = computed(() => (api.state.value?.usage ?? []).map((u) => u.day))
const mcpDaily = computed(() => {
  const rows = api.state.value?.mcp_usage ?? []
  return days.value.map((d) => rows.filter((u) => u.day === d).reduce((a, u) => a + u.calls, 0))
})
const monthCalls = computed(() => api.toolTotals.value.reduce((a, t) => a + t.calls, 0))
const activeDays = computed(
  () =>
    new Set((api.state.value?.mcp_usage ?? []).filter((u) => u.calls > 0).map((u) => u.day)).size,
)
const daily = computed(() => {
  const top = api.toolTotals.value.slice(0, 5).map((t) => t.tool)
  const rest = api.toolTotals.value.length > 5
  const rows = api.state.value?.mcp_usage ?? []
  const pick = (match: (tool: string) => boolean) =>
    days.value.map((d) =>
      rows.filter((u) => u.day === d && match(u.tool)).reduce((a, u) => a + u.calls, 0),
    )
  const out = top.map((t) => ({ name: t, data: pick((x) => x === t) }))
  if (rest) out.push({ name: '其他', data: pick((x) => !top.includes(x)) })
  return out
})
const dailyOptions = computed<ApexOptions>(() => ({
  chart: { type: 'bar', stacked: true },
  plotOptions: { bar: { columnWidth: '55%', borderRadius: 3 } },
  colors: COLORS,
  dataLabels: { enabled: false },
  legend: { position: 'top', horizontalAlign: 'right' },
  grid: { strokeDashArray: 4, xaxis: { lines: { show: false } } },
  xaxis: {
    categories: days.value.map((d) => d.slice(5).replace('-', '/')),
    labels: { rotate: 0, hideOverlappingLabels: true },
    tickAmount: 6,
    axisBorder: { show: false },
    axisTicks: { show: false },
  },
  yaxis: { min: 0, tickAmount: 4, labels: { formatter: (v: number) => String(Math.round(v)) } },
  tooltip: { shared: false, intersect: true, y: { formatter: (v: number) => `${v} 次` } },
}))

const fmt = new Intl.DateTimeFormat('zh-TW', {
  timeZone: 'Asia/Taipei',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
})
function when(iso: string | null) {
  return iso ? fmt.format(new Date(iso)) : '—'
}

async function revoke(a: OAuthApp) {
  if (
    !(await ask({
      title: `取消 ${a.name} 的授權？`,
      message: '之後要重新連接才能使用。',
      confirm: '取消授權',
      cancel: '返回',
      danger: true,
    }))
  )
    return
  busy.value = a.id
  notice.value = ''
  try {
    await revokeOAuthApp(a.id)
    notice.value = `已取消 ${a.name} 的授權`
    await load()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '取消失敗，請再試一次。'
  } finally {
    busy.value = null
  }
}
</script>

<template>
  <div class="page me">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">smart_toy</span>AI 工具</h1>
      <div class="tools">
        <RouterLink to="/developers/mcp" class="btn"
          ><span class="mi" aria-hidden="true">description</span>連接說明</RouterLink
        >
      </div>
    </div>
    <p class="lead">透過 MCP 連接的工具，若使用 API 獲取資料將照常計算資源用量。</p>
    <p v-if="error" class="warn" role="alert">{{ error }}</p>
    <p v-if="notice" class="notice" role="status">{{ notice }}</p>

    <div class="grid">
      <section class="panel s8 combo">
        <div>
          <div class="panel-head">
            <h2>每日 MCP 呼叫</h2>
            <span class="muted small">近 30 天</span>
          </div>
          <div v-if="monthCalls" style="height: 16rem">
            <ApexChart type="bar" :options="dailyOptions" :series="daily" height="100%" animated />
          </div>
          <p v-else-if="api.state.value" class="muted">近 30 天沒有 MCP 呼叫。</p>
          <span v-else class="skeleton skeleton-block" style="height: 16rem"></span>
        </div>
        <div>
          <div class="panel-head">
            <h2>工具排行</h2>
            <span class="muted small">30 天</span>
          </div>
          <ToolRanking v-if="api.state.value" :limit="8" height="16rem" />
        </div>
      </section>
      <div class="s4 minis">
        <div class="stat">
          <span class="stat-label"><span class="mi" aria-hidden="true">link</span>已授權</span>
          <span class="stat-value">{{ apps ? apps.length : '—' }}<small>個工具</small></span>
        </div>
        <div class="stat">
          <span class="stat-label"
            ><span class="mi" aria-hidden="true">swap_vert</span>今日 MCP 呼叫</span
          >
          <span class="stat-value">{{ api.state.value?.mcp_calls_today ?? '—' }}</span>
          <StatWave :data="mcpDaily" />
        </div>
        <div class="stat">
          <span class="stat-label"
            ><span class="mi" aria-hidden="true">insights</span>30 天呼叫</span
          >
          <span class="stat-value">{{ monthCalls.toLocaleString() }}<small>次</small></span>
          <span class="stat-note">有使用的天數 {{ activeDays }} 天</span>
          <StatWave :data="mcpDaily" />
        </div>
        <div class="stat">
          <span class="stat-label"
            ><span class="mi" aria-hidden="true">schedule</span>最後使用</span
          >
          <span class="stat-value small-value">{{ lastUsed }}</span>
        </div>
      </div>
      <section class="panel s12 granted">
        <div class="panel-head"><h2>已授權的工具</h2></div>
        <ul v-if="apps && apps.length" class="apps">
          <li v-for="a in apps" :key="a.id" class="app">
            <p class="name">{{ a.name }}</p>
            <dl>
              <dt>最後使用</dt>
              <dd>{{ when(a.last_used_at) }}</dd>
              <dt>授權時間</dt>
              <dd>{{ when(a.created_at) }}</dd>
              <template v-if="a.client_uri">
                <dt>網站</dt>
                <dd>
                  <a :href="a.client_uri" target="_blank" rel="noopener noreferrer">{{
                    a.client_uri
                  }}</a>
                </dd>
              </template>
            </dl>
            <button type="button" class="btn danger" :disabled="busy !== null" @click="revoke(a)">
              <span class="mi" aria-hidden="true">link_off</span
              >{{ busy === a.id ? '處理中' : '取消授權' }}
            </button>
          </li>
        </ul>
        <p v-else-if="apps" class="muted">
          還沒有授權任何 AI 工具。<RouterLink to="/developers/mcp">查看連接說明</RouterLink>
        </p>
        <span v-else class="skeleton skeleton-block"></span>
      </section>
    </div>
  </div>
</template>

<style scoped>
@media (max-width: 75em) {
  .grid > .combo {
    order: 1;
  }
}
.small-value {
  font-size: 1.1rem;
}
.apps {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 22rem), 1fr));
  gap: 0.75rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.app {
  display: grid;
  grid-template-columns: 1fr auto;
  grid-template-areas: 'name btn' 'info info';
  gap: 0.6rem 1rem;
  padding: 1rem;
  border: 1px solid var(--border);
  border-radius: 8px;
}
.name {
  grid-area: name;
  margin: 0;
  font-weight: 600;
  overflow-wrap: anywhere;
}
.app .btn {
  grid-area: btn;
}
dl {
  grid-area: info;
  display: grid;
  grid-template-columns: 5rem 1fr;
  gap: 0.25rem 0.75rem;
  margin: 0;
  font-size: 0.875rem;
}
dt {
  color: var(--text-muted);
}
dd {
  margin: 0;
  overflow-wrap: anywhere;
}
dd a {
  color: var(--accent);
}
.notice {
  color: var(--accent);
}
</style>
