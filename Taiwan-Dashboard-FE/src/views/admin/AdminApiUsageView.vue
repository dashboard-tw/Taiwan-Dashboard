<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ask } from '../../lib/ask'
import { computed, onMounted, ref, watch } from 'vue'
import { getApiUsage, revokeUserKey, type AccountStatus, type ApiUsage } from '../../api/admin'
import { ApiError } from '../../api/client'
import AreaTrend from '../../components/dash/AreaTrend.vue'
import StatWave from '../../components/dash/StatWave.vue'
import BarRank from '../../components/dash/BarRank.vue'
import DonutList from '../../components/dash/DonutList.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { STATUS_ICONS, STATUS_LABELS, statusColor } from '../../lib/accountStatus'
import { useDatasets } from '../../lib/datasets'
import { formatNumber } from '../../lib/format'

usePageTitle('API 用量')
const { datasetName } = useDatasets()

const RANGES = [7, 30, 90]
const days = ref(30)
const data = ref<ApiUsage | null>(null)
const error = ref('')
const statusFilter = ref<AccountStatus | ''>('')

async function load() {
  try {
    data.value = await getApiUsage(days.value)
    error.value = ''
  } catch {
    error.value = 'API 用量暫時無法取得'
  }
}
onMounted(load)
watch(days, () => {
  data.value = null
  void load()
})

const STATUSES: AccountStatus[] = ['active', 'idle', 'revoked']
const accountTotal = computed(() =>
  data.value ? STATUSES.reduce((n, s) => n + data.value!.accounts[s], 0) : 0,
)
const share = (n: number, of: number) => (of ? Math.round((n / of) * 100) : 0)

const labels = computed(() =>
  (data.value?.daily ?? []).map((d) => d.day.slice(5).replace('-', '/')),
)
const metric = ref<'requests' | 'accounts'>('requests')
const trend = computed(() => [
  {
    name: metric.value === 'requests' ? '呼叫次數' : '有呼叫的帳號',
    data: (data.value?.daily ?? []).map((d) =>
      metric.value === 'requests' ? d.requests : d.accounts,
    ),
  },
])
const statusItems = computed(() =>
  STATUSES.map((s) => ({
    label: STATUS_LABELS[s],
    value: data.value?.accounts[s] ?? 0,
    color: statusColor(s),
    note: `${share(data.value?.accounts[s] ?? 0, accountTotal.value)}%`,
  })),
)
const datasetRank = computed(() =>
  (data.value?.datasets ?? [])
    .slice(0, 10)
    .map((d) => ({ label: datasetName(d.dataset), value: d.requests })),
)
const rejectPct = computed(() => {
  const t = data.value?.totals
  return t && t.requests ? Math.round((t.rejected / (t.requests + t.rejected)) * 1000) / 10 : 0
})

const shown = computed(() =>
  (data.value?.top ?? []).filter((a) => !statusFilter.value || a.status === statusFilter.value),
)

const message = ref<{ ok: boolean; text: string } | null>(null)
async function revoke(userId: number, name: string) {
  const ok = await ask({
    title: `停用「${name}」的所有 API 憑證？`,
    message: '使用中的程式會立即失效。對方之後可以重新建立。',
    confirm: '停用',
    danger: true,
  })
  if (!ok) return
  try {
    await revokeUserKey(userId)
    message.value = { ok: true, text: `已停用「${name}」的 API 憑證` }
    await load()
  } catch (e) {
    message.value = { ok: false, text: e instanceof ApiError ? e.message : '停用失敗' }
  }
}

function time(iso: string | null) {
  if (!iso) return '從未使用'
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
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">query_stats</span>API 用量</h1>
      <span class="tools">
        <span class="range" role="group" aria-label="期間">
          <button
            v-for="r in RANGES"
            :key="r"
            type="button"
            :class="{ on: days === r }"
            :aria-pressed="days === r"
            @click="days = r"
          >
            {{ r }} 天
          </button>
        </span>
      </span>
    </div>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
    <p v-if="message" :class="['notice', { bad: !message.ok }]" role="status">{{ message.text }}</p>

    <div v-if="data" class="grid">
      <section class="panel s8 hero">
        <div>
          <h2 class="hero-title">近 {{ days }} 天呼叫</h2>
          <p class="big">{{ formatNumber(data.totals.requests) }}<small> 次</small></p>
          <p class="muted small">
            平均每天 {{ formatNumber(data.totals.avg_per_day, 1) }} 次，每個帳號
            {{ formatNumber(data.totals.avg_per_account, 1) }} 次
          </p>
        </div>
        <AreaTrend
          mini
          :labels="labels"
          :series="[{ name: '呼叫', data: data.daily.map((d) => d.requests) }]"
          height="7rem"
        />
      </section>
      <div class="s4 minis">
        <div class="stat">
          <span class="stat-label"
            ><span class="chip mi" aria-hidden="true">group</span>有呼叫的帳號</span
          >
          <span class="stat-value"
            >{{ data.totals.accounts }}<small>/ {{ accountTotal }}</small></span
          >
          <span class="meter"
            ><span :style="{ width: `${share(data.totals.accounts, accountTotal)}%` }"></span
          ></span>
          <StatWave :data="data.daily.map((d) => d.accounts)" />
        </div>
        <div class="stat hot">
          <span class="stat-label"
            ><span class="chip mi" aria-hidden="true">block</span>被拒絕</span
          >
          <span class="stat-value"
            >{{ formatNumber(data.totals.rejected) }}<small>{{ rejectPct }}%</small></span
          >
          <span class="stat-note">超過每分鐘或每天額度</span>
          <StatWave :data="data.daily.map((d) => d.rejected)" />
        </div>
      </div>

      <section class="panel s8 combo">
        <div>
          <div class="panel-head">
            <h2>每天</h2>
            <div class="actions seg" role="group" aria-label="切換數據">
              <button
                type="button"
                :aria-pressed="metric === 'requests'"
                @click="metric = 'requests'"
              >
                呼叫次數
              </button>
              <button
                type="button"
                :aria-pressed="metric === 'accounts'"
                @click="metric = 'accounts'"
              >
                有呼叫的帳號
              </button>
            </div>
          </div>
          <AreaTrend
            :labels="labels"
            :series="trend"
            :colors="[metric === 'requests' ? '#5a9cf8' : '#3fb27f']"
            :unit="metric === 'requests' ? '次' : '個帳號'"
            height="16rem"
          />
        </div>
        <div>
          <div class="panel-head">
            <h2>帳號狀態</h2>
            <span class="muted small">建立過憑證的帳號</span>
          </div>
          <DonutList :items="statusItems" total-label="帳號" />
          <p class="muted small">
            閒置：{{ data.idle_days }} 天沒呼叫。從沒用過：{{ data.accounts.never_used }} 個。
          </p>
        </div>
      </section>
      <div class="s4 stack">
        <div class="minis">
          <div class="stat">
            <span class="stat-label"
              ><span class="chip mi" aria-hidden="true">battery_alert</span>用完每日額度</span
            >
            <span class="stat-value">{{ formatNumber(data.totals.quota_hits) }}</span>
            <span class="stat-note">帳號×天，上限 {{ data.daily_limit }} 次</span>
          </div>
          <div class="stat">
            <span class="stat-label"
              ><span class="chip mi" aria-hidden="true">key_off</span>從沒用過</span
            >
            <span class="stat-value"
              >{{ formatNumber(data.accounts.never_used) }}<small>個帳號</small></span
            >
            <span class="stat-note">建立憑證後沒有呼叫</span>
          </div>
        </div>
        <section class="panel">
          <div class="panel-head">
            <h2>各資料集的呼叫次數</h2>
            <span class="muted small">前 10 名</span>
          </div>
          <BarRank :items="datasetRank" unit="次" />
        </section>
      </div>

      <section class="card block s12">
        <h2>
          帳號用量
          <select v-model="statusFilter" class="select" aria-label="依狀態篩選">
            <option value="">全部狀態</option>
            <option v-for="s in STATUSES" :key="s" :value="s">{{ STATUS_LABELS[s] }}</option>
          </select>
        </h2>
        <table>
          <thead>
            <tr>
              <th>帳號</th>
              <th>狀態</th>
              <th class="num">呼叫</th>
              <th class="num">被拒絕</th>
              <th class="num">使用天數</th>
              <th>最後使用</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="a in shown" :key="a.user_id">
              <td>
                {{ a.display_name
                }}<span v-if="a.prefix" class="sub"
                  ><code>{{ a.prefix }}…</code></span
                >
              </td>
              <td>
                <span class="status" :style="{ color: statusColor(a.status) }">
                  <span class="mi" aria-hidden="true">{{ STATUS_ICONS[a.status] }}</span>
                </span>
                {{ STATUS_LABELS[a.status] }}
              </td>
              <td class="num">{{ formatNumber(a.requests) }}</td>
              <td class="num" :class="{ warn: a.rejected > 0 }">{{ formatNumber(a.rejected) }}</td>
              <td class="num">{{ a.days_used }}</td>
              <td>{{ time(a.last_used_at) }}</td>
              <td>
                <button
                  v-if="a.status !== 'revoked'"
                  type="button"
                  class="btn danger"
                  @click="revoke(a.user_id, a.display_name)"
                >
                  <span class="mi" aria-hidden="true">block</span>停用 key
                </button>
              </td>
            </tr>
            <tr v-if="shown.length === 0">
              <td colspan="7" class="muted">沒有符合的帳號</td>
            </tr>
          </tbody>
        </table>
      </section>
    </div>
    <div v-else class="grid">
      <span class="skeleton s6" style="height: 10rem"></span>
      <span v-for="i in 3" :key="i" class="skeleton s2" style="height: 10rem"></span>
      <span class="skeleton s8" style="height: 20rem"></span>
      <span class="skeleton s4" style="height: 20rem"></span>
    </div>
  </div>
</template>

<style scoped>
.range {
  display: inline-flex;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  overflow: hidden;
}
.range button {
  padding: 2px 10px;
  border: 0;
  background: none;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.875rem;
  cursor: pointer;
}
.range button.on {
  background: var(--accent-soft);
  color: var(--accent);
}
.hero {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  align-items: end;
  gap: 1rem;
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
  font-size: 2.25rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.big small {
  font-size: 0.9rem;
  font-weight: 400;
  color: var(--text-muted);
}
.hot {
  --tone: #ed5a5a;
}
.grid > .block {
  margin-bottom: 0;
}
.status .mi {
  font-size: 1rem;
  vertical-align: -3px;
}
code {
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
  font-size: var(--font-s);
}
</style>
