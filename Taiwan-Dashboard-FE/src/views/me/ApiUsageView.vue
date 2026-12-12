<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { MB, mb, time, useApiClients } from '../../composables/useApiClients'
import StatWave from '../../components/dash/StatWave.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import KeyTrend from './KeyTrend.vue'
import RingGauge from '../../components/dash/RingGauge.vue'
import UsageChart from './UsageChart.vue'
import './me.css'

usePageTitle('API 用量')
const { state, error, load, clients, limits, dev, maxClients, totals, keyTotals } = useApiClients()
onMounted(() => void load())

const daySeries = computed(() => state.value?.usage ?? [])
const used = computed(() => state.value?.used_today ?? { requests: 0, bytes: 0 })
function pct(a: number, b: number) {
  return b > 0 ? Math.min(100, Math.round((a / b) * 100)) : 0
}
const reqPct = computed(() => (dev.value ? 0 : pct(used.value.requests, limits.value.PerDay)))
const bytePct = computed(() => (dev.value ? 0 : pct(used.value.bytes, limits.value.BytesPerDay)))
const enabled = computed(() => clients.value.filter((c) => c.enabled).length)
const busiest = computed(() =>
  (state.value?.usage ?? []).reduce((best, u) => (u.requests > best.requests ? u : best), {
    day: '',
    requests: 0,
    bytes: 0,
    rejected: 0,
  }),
)
const average = computed(() => Math.round(totals.value.requests / 30))
const metric = ref<'requests' | 'bytes' | 'rejected'>('requests')
const METRICS = [
  { key: 'requests', label: '次數' },
  { key: 'bytes', label: '流量' },
  { key: 'rejected', label: '被擋' },
] as const
const rows = computed(() => [...keyTotals.value].sort((a, b) => b.requests - a.requests))
const lastUsed = computed(() => new Map(clients.value.map((c) => [c.id, c.last_used_at])))
function share(n: number) {
  return totals.value.requests ? Math.round((n / totals.value.requests) * 100) : 0
}
const partner = computed(() => state.value?.partner_limits)
</script>

<template>
  <div class="page me">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">bar_chart</span>API 用量</h1>
      <div class="tools">
        <span v-if="state?.tier === 'partner'" class="badge">合作額度</span>
        <span v-else-if="dev" class="badge">開發帳號</span>
        <RouterLink to="/me/api/keys" class="btn"
          ><span class="mi" aria-hidden="true">key</span>管理憑證</RouterLink
        >
      </div>
    </div>
    <p v-if="error" class="warn" role="alert">{{ error }}</p>

    <template v-if="!state">
      <span class="skeleton skeleton-block"></span>
      <span class="skeleton skeleton-block" style="height: 16rem"></span>
    </template>
    <template v-else>
      <div class="grid">
        <section class="panel s8 combo side-first">
          <div>
            <div class="panel-head">
              <h2>近 30 天</h2>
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
            <UsageChart :metric="metric" height="16rem" />
          </div>
          <div>
            <div class="panel-head"><h2>今日額度</h2></div>
            <RingGauge v-if="!dev" :value="reqPct" label="已用次數" />
            <p v-else class="muted">開發帳號沒有額度限制。</p>
            <ul class="quota-pairs">
              <li>
                <span class="chip mi" aria-hidden="true">swap_vert</span>
                <span
                  ><span class="muted small">剩餘次數</span
                  ><strong>{{
                    dev ? '不限' : Math.max(0, limits.PerDay - used.requests).toLocaleString()
                  }}</strong></span
                >
              </li>
              <li>
                <span class="chip mi tone-2" aria-hidden="true">data_usage</span>
                <span
                  ><span class="muted small">剩餘流量</span
                  ><strong>{{
                    dev ? '不限' : `${mb(Math.max(0, limits.BytesPerDay - used.bytes))} MB`
                  }}</strong></span
                >
              </li>
            </ul>
          </div>
        </section>
        <div class="s4 minis">
          <div class="stat">
            <span class="stat-label"
              ><span class="mi" aria-hidden="true">swap_vert</span>今日次數</span
            >
            <span class="stat-value"
              >{{ used.requests.toLocaleString()
              }}<small>/ {{ dev ? '不限' : limits.PerDay.toLocaleString() }} 次</small></span
            >
            <span class="meter"
              ><span :style="{ width: `${reqPct}%` }" :class="{ high: reqPct >= 80 }"></span
            ></span>
            <StatWave :data="daySeries.map((u) => u.requests)" />
          </div>
          <div class="stat">
            <span class="stat-label"
              ><span class="mi" aria-hidden="true">data_usage</span>今日流量</span
            >
            <span class="stat-value"
              >{{ mb(used.bytes)
              }}<small>/ {{ dev ? '不限' : mb(limits.BytesPerDay) }} MB</small></span
            >
            <span class="meter"
              ><span :style="{ width: `${bytePct}%` }" :class="{ high: bytePct >= 80 }"></span
            ></span>
            <StatWave :data="daySeries.map((u) => u.bytes)" />
          </div>
          <div class="stat">
            <span class="stat-label"
              ><span class="mi" aria-hidden="true">insights</span>每日平均</span
            >
            <span class="stat-value">{{ average.toLocaleString() }}<small>次</small></span>
            <span class="stat-note"
              >最高 {{ busiest.requests.toLocaleString() }} 次{{
                busiest.day ? `，${busiest.day.slice(5).replace('-', '/')}` : ''
              }}</span
            >
            <StatWave :data="daySeries.map((u) => u.requests)" />
          </div>
          <div class="stat rejected">
            <span class="stat-label"
              ><span class="mi" aria-hidden="true">block</span>30 天被擋</span
            >
            <span class="stat-value">{{ totals.rejected.toLocaleString() }}<small>次</small></span>
            <span class="stat-note">超過每分鐘或每天上限</span>
            <StatWave :data="daySeries.map((u) => u.rejected)" />
          </div>
        </div>

        <section class="panel s12 combo">
          <div>
            <div class="panel-head">
              <h2>各憑證每日次數</h2>
              <span class="muted small"
                >{{ enabled }} 組啟用中，共 {{ clients.length }} / {{ maxClients }} 組</span
              >
            </div>
            <KeyTrend v-if="clients.length" height="15rem" />
            <p v-else class="muted">
              還沒有憑證。<RouterLink to="/me/api/keys">建立憑證</RouterLink>
            </p>
          </div>
          <div>
            <div class="panel-head"><h2>額度</h2></div>
            <table class="list">
              <thead>
                <tr>
                  <th>項目</th>
                  <th class="num">目前</th>
                  <th v-if="partner && state.tier === 'free'" class="num">合作額度</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td>每天次數</td>
                  <td class="num">{{ dev ? '不限' : limits.PerDay.toLocaleString() }}</td>
                  <td v-if="partner && state.tier === 'free'" class="num">
                    {{ partner.PerDay.toLocaleString() }}
                  </td>
                </tr>
                <tr>
                  <td>每分鐘次數</td>
                  <td class="num">{{ dev ? '不限' : limits.PerMinute }}</td>
                  <td v-if="partner && state.tier === 'free'" class="num">
                    {{ partner.PerMinute }}
                  </td>
                </tr>
                <tr>
                  <td>每天流量</td>
                  <td class="num">
                    {{ dev ? '不限' : `${Math.round(limits.BytesPerDay / MB)} MB` }}
                  </td>
                  <td v-if="partner && state.tier === 'free'" class="num">
                    {{ Math.round(partner.BytesPerDay / MB) }} MB
                  </td>
                </tr>
              </tbody>
            </table>
            <p v-if="state.tier === 'free'" class="muted small">
              上架應用活化後可提高額度，請見<RouterLink to="/me/showcase">我的應用</RouterLink>。
            </p>
          </div>
        </section>

        <section v-if="rows.length" class="panel s12">
          <div class="panel-head">
            <h2>憑證明細</h2>
            <span class="muted small">近 30 天</span>
          </div>
          <table class="list">
            <thead>
              <tr>
                <th>名稱</th>
                <th>狀態</th>
                <th class="num">次數</th>
                <th class="num wide">流量</th>
                <th class="num wide">被擋</th>
                <th class="wide">佔比</th>
                <th class="num">最後使用</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="r in rows" :key="r.id" :class="{ off: !r.enabled }">
                <td>{{ r.name }}</td>
                <td>
                  <span class="badge" :class="{ off: !r.enabled }">{{
                    r.enabled ? '啟用中' : '已停用'
                  }}</span>
                </td>
                <td class="num">{{ r.requests.toLocaleString() }}</td>
                <td class="num wide">{{ mb(r.bytes) }} MB</td>
                <td class="num wide">{{ r.rejected.toLocaleString() }}</td>
                <td class="wide">
                  <span class="share"
                    ><span class="meter"
                      ><span :style="{ width: `${share(r.requests)}%` }"></span></span
                    >{{ share(r.requests) }}%</span
                  >
                </td>
                <td class="num">{{ time(lastUsed.get(r.id)) }}</td>
              </tr>
            </tbody>
          </table>
        </section>
      </div>
    </template>
  </div>
</template>

<style scoped>
.rejected {
  --tone: #ed5a5a;
}
.gauge {
  display: flex;
  flex-direction: column;
}
.share {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}
.share .meter {
  flex: 1;
  max-width: 14rem;
  margin: 0;
}
</style>
