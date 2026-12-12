<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AreaTrend from '../../components/dash/AreaTrend.vue'
import StatWave from '../../components/dash/StatWave.vue'
import DonutList from '../../components/dash/DonutList.vue'
import RingGauge from '../../components/dash/RingGauge.vue'
import { mb, useApiClients } from '../../composables/useApiClients'
import { useMediaQuery } from '../../composables/useMediaQuery'
import { usePageTitle } from '../../composables/usePageTitle'
import './me.css'

const narrow = useMediaQuery('(max-width: 47.4375em)')

usePageTitle('個人總覽')
const { state, load, clients, limits, dev, totals, keyTotals, toolTotals } = useApiClients()

onMounted(() => void load())

const usage = computed(() => state.value?.usage ?? [])
const long = computed(() => state.value?.usage_long ?? [])
const used = computed(() => state.value?.used_today ?? { requests: 0, bytes: 0 })
function pct(a: number, b: number) {
  return b > 0 ? Math.min(100, Math.round((a / b) * 100)) : 0
}
const reqPct = computed(() => (dev.value ? 0 : pct(used.value.requests, limits.value.PerDay)))
const change = computed(() => {
  const { requests, prev } = totals.value
  if (!prev) return null
  return Math.round(((requests - prev) / prev) * 100)
})
const rejectedPct = computed(() => {
  const all = totals.value.requests + totals.value.rejected
  return all ? Math.round((totals.value.rejected / all) * 1000) / 10 : 0
})
const limitDays = computed(() =>
  dev.value ? [] : usage.value.filter((d) => d.requests >= limits.value.PerDay),
)
const shortDay = (day: string) => day.slice(5).replace('-', '/')

const metric = ref<'requests' | 'bytes' | 'rejected'>('requests')
const METRICS = [
  { key: 'requests', label: '次數', color: '#5a9cf8', unit: '次' },
  { key: 'bytes', label: '流量', color: '#3fb27f', unit: 'MB' },
  { key: 'rejected', label: '被擋', color: '#ed5a5a', unit: '次' },
] as const
const current = computed(() => METRICS.find((m) => m.key === metric.value)!)
const daily = computed(() => ({
  labels: usage.value.map((d) => shortDay(d.day)),
  data: usage.value.map((d) =>
    metric.value === 'bytes'
      ? Math.round((d.bytes / 1048576) * 10) / 10
      : metric.value === 'rejected'
        ? d.rejected
        : d.requests,
  ),
}))
const dailyTotal = computed(() =>
  metric.value === 'bytes'
    ? `${mb(totals.value.bytes)} MB`
    : `${(metric.value === 'rejected' ? totals.value.rejected : totals.value.requests).toLocaleString()} 次`,
)

const WEEK = ['日', '一', '二', '三', '四', '五', '六']
const habit = ref<'heat' | 'week'>('heat')
const heat = computed(() => {
  const days = long.value
  if (!days.length) return { cells: [], pad: 0, used: [] as number[] }
  const pad = new Date(`${days[0]!.day}T00:00:00`).getDay()
  const used = days
    .map((d) => d.requests)
    .filter((n) => n > 0)
    .sort((a, b) => a - b)
  return { cells: days, pad, used }
})
function level(n: number) {
  if (!n) return 0
  const { used } = heat.value
  if (used.length < 2) return 4
  let below = 0
  while (below < used.length && used[below]! < n) below++
  return Math.min(4, 1 + Math.floor((below / used.length) * 4))
}
const tip = ref<{ x: number; y: number; name: string; value: string } | null>(null)
const habitBox = ref<HTMLElement | null>(null)
function showTip(e: MouseEvent, name: string, value: string) {
  const box = habitBox.value?.getBoundingClientRect()
  const r = (e.currentTarget as HTMLElement).getBoundingClientRect()
  if (!box) return
  tip.value = { x: r.left + r.width / 2 - box.left, y: r.top - box.top, name, value }
}
function dayName(day: string) {
  return `${day.slice(5).replace('-', '/')}（${WEEK[new Date(`${day}T00:00:00`).getDay()]}）`
}
const activeDays = computed(() => long.value.filter((d) => d.requests > 0).length)
const weekdays = computed(() => {
  const sum = [0, 0, 0, 0, 0, 0, 0]
  const cnt = [0, 0, 0, 0, 0, 0, 0]
  for (const d of long.value) {
    const w = new Date(`${d.day}T00:00:00`).getDay()
    sum[w]! += d.requests
    cnt[w]! += 1
  }
  const avg = sum.map((s, i) => (cnt[i] ? Math.round(s / cnt[i]!) : 0))
  const top = Math.max(1, ...avg)
  return [1, 2, 3, 4, 5, 6, 0].map((i) => ({
    label: WEEK[i]!,
    value: avg[i]!,
    pct: Math.round((avg[i]! / top) * 100),
  }))
})
const busiest = computed(() => {
  const w = [...weekdays.value].sort((a, b) => b.value - a.value)[0]
  return w && w.value ? `星期${w.label}` : null
})

const TOOL_TONES = ['tone-1', 'tone-2', 'tone-3', 'tone-4', 'tone-5']
const KEY_COLORS = ['#5a9cf8', '#3fb27f', '#f0a43a', '#9b7cf0']
function lastUsed(iso: string | null) {
  if (!iso) return '尚未使用'
  const day = (s: Date) => s.toLocaleDateString('sv-SE', { timeZone: 'Asia/Taipei' })
  const d = day(new Date(iso))
  if (d === day(new Date())) return '今天'
  if (d === day(new Date(Date.now() - 86400000))) return '昨天'
  return shortDay(d)
}
const keyDaily = computed(() => {
  const days = usage.value.map((d) => d.day)
  const idx = new Map(days.map((d, i) => [d, i]))
  const rows = new Map<number, number[]>()
  for (const u of state.value?.usage_by_key ?? []) {
    const i = idx.get(u.day)
    if (i === undefined) continue
    const row = rows.get(u.key_id) ?? days.map(() => 0)
    row[i]! += u.requests
    rows.set(u.key_id, row)
  }
  return {
    labels: days.map(shortDay),
    series: keyTotals.value.map((k) => ({
      name: k.name,
      data: rows.get(k.id) ?? days.map(() => 0),
    })),
    colors: keyTotals.value.map((_, i) => KEY_COLORS[i % KEY_COLORS.length]!),
  }
})

const keyItems = computed(() =>
  keyTotals.value.map((k, i) => ({
    label: k.name,
    value: k.requests,
    color: KEY_COLORS[i % KEY_COLORS.length]!,
    note: `${mb(k.bytes)} MB · ${lastUsed(clients.value.find((x) => x.id === k.id)?.last_used_at ?? null)}`,
  })),
)

const TOOL_NAMES: Record<string, string> = {
  get_latest: '最新資料',
  get_history: '歷史資料',
  search: '搜尋資料集',
  list_datasets: '資料集清單',
  describe_dataset: '資料集說明',
  get_component: '元件資料',
  list_sites: '測站清單',
  fetch: '讀取網址',
  get_api_overview: 'API 說明',
  list_api_endpoints: 'API 端點',
  get_api_endpoint: 'API 端點說明',
  get_openapi_spec: 'OpenAPI 規格',
}
const TOOL_ICONS: Record<string, string> = {
  get_latest: 'update',
  get_history: 'history',
  search: 'search',
  list_datasets: 'view_list',
  describe_dataset: 'description',
  get_component: 'widgets',
  list_sites: 'location_on',
  fetch: 'link',
  get_api_overview: 'api',
  list_api_endpoints: 'lan',
  get_api_endpoint: 'integration_instructions',
  get_openapi_spec: 'data_object',
}
const tools = computed(() => toolTotals.value.slice(0, 5))
const toolSum = computed(() => toolTotals.value.reduce((a, t) => a + t.calls, 0))
</script>

<template>
  <div class="page me">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">space_dashboard</span>個人總覽</h1>
    </div>

    <div class="grid">
      <section class="panel s8 combo side-first">
        <div>
          <div class="panel-head">
            <h2>每日{{ current.label }}</h2>
            <span class="muted small">30 天共 {{ dailyTotal }}</span>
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
            v-if="state"
            type="bar"
            :labels="daily.labels"
            :series="[{ name: current.label, data: daily.data }]"
            :colors="[current.color]"
            :unit="current.unit"
            :ticks="narrow ? 5 : undefined"
            height="14rem"
          />
          <span v-else class="skeleton skeleton-block" style="height: 14rem"></span>
        </div>
        <div>
          <div class="panel-head">
            <h2>今日額度</h2>
            <div class="actions"><RouterLink to="/me/api">用量</RouterLink></div>
          </div>
          <RingGauge v-if="!dev" :value="reqPct" label="已用次數" height="200" />
          <p v-else class="muted">開發帳號沒有額度限制。</p>
          <ul class="quota-pairs">
            <li>
              <span class="chip mi" aria-hidden="true">swap_vert</span>
              <span
                ><span class="muted small">次數</span
                ><strong
                  >{{ used.requests.toLocaleString()
                  }}<small> / {{ dev ? '不限' : limits.PerDay.toLocaleString() }}</small></strong
                ></span
              >
            </li>
            <li>
              <span class="chip mi tone-2" aria-hidden="true">data_usage</span>
              <span
                ><span class="muted small">流量</span
                ><strong
                  >{{ mb(used.bytes)
                  }}<small> / {{ dev ? '不限' : mb(limits.BytesPerDay) }} MB</small></strong
                ></span
              >
            </li>
          </ul>
        </div>
      </section>

      <div class="s4 minis">
        <RouterLink to="/me/api" class="mini tone-1">
          <StatWave :data="usage.map((d) => d.requests)" color="#5a9cf8" />
          <span class="muted small">30 天呼叫</span>
          <strong>{{ state ? totals.requests.toLocaleString() : '—' }}</strong>
          <span v-if="change !== null" class="trend" :class="change >= 0 ? 'up' : 'down'"
            ><span class="mi" aria-hidden="true">{{
              change >= 0 ? 'arrow_upward' : 'arrow_downward'
            }}</span
            >{{ Math.abs(change) }}%</span
          >
          <span v-else class="muted small">前 30 天沒有呼叫</span>
        </RouterLink>
        <RouterLink to="/me/api" class="mini tone-5">
          <StatWave :data="usage.map((d) => d.rejected)" color="#ed5a5a" />
          <span class="muted small">30 天被擋</span>
          <strong>{{ state ? totals.rejected.toLocaleString() : '—' }}</strong>
          <span class="muted small">占 {{ rejectedPct }}%</span>
        </RouterLink>
        <RouterLink to="/me/ai-tools" class="mini tone-2">
          <span class="chip mi" aria-hidden="true">smart_toy</span>
          <span class="muted small">今日 MCP</span>
          <strong>{{ (state?.mcp_calls_today ?? 0).toLocaleString() }}</strong>
          <span class="muted small">30 天 {{ toolSum.toLocaleString() }} 次</span>
        </RouterLink>
        <RouterLink to="/me/api" class="mini tone-3">
          <span class="chip mi" aria-hidden="true">event_busy</span>
          <span class="muted small">用完額度</span>
          <strong>{{ limitDays.length }} 天</strong>
          <span class="muted small">{{
            limitDays.length
              ? `最近 ${shortDay(limitDays[limitDays.length - 1]!.day)}`
              : '30 天內沒有'
          }}</span>
        </RouterLink>
      </div>
    </div>

    <div class="grid">
      <section class="panel s4 keys">
        <div class="panel-head">
          <h2>憑證</h2>
          <span class="muted small">30 天</span>
          <div class="actions"><RouterLink to="/me/api/keys">管理憑證</RouterLink></div>
        </div>
        <DonutList v-if="keyItems.length" :items="keyItems" total-label="總次數" unit="次" />
        <div v-if="keyItems.length" class="key-daily">
          <AreaTrend
            type="bar"
            stacked
            no-legend
            :ticks="5"
            :labels="keyDaily.labels"
            :series="keyDaily.series"
            :colors="keyDaily.colors"
            unit="次"
            height="100%"
          />
        </div>
        <p v-else-if="state" class="muted">
          還沒有憑證。<RouterLink to="/me/api/keys">建立憑證</RouterLink>
        </p>
      </section>

      <section ref="habitBox" class="panel s4 habit">
        <div class="panel-head">
          <h2>使用習慣</h2>
          <div class="actions seg" role="group" aria-label="切換圖表">
            <button type="button" :aria-pressed="habit === 'heat'" @click="habit = 'heat'">
              近 90 天
            </button>
            <button type="button" :aria-pressed="habit === 'week'" @click="habit = 'week'">
              星期分布
            </button>
          </div>
        </div>
        <div v-if="habit === 'heat'" class="heat-wrap">
          <span class="heat-days" aria-hidden="true"
            ><span v-for="w in WEEK" :key="w">{{ w }}</span></span
          >
          <div class="heat" role="img" :aria-label="`近 90 天有 ${activeDays} 天呼叫 API`">
            <i v-for="n in heat.pad" :key="`p${n}`" class="pad"></i>
            <i
              v-for="d in heat.cells"
              :key="d.day"
              :class="`l${level(d.requests)}`"
              @mouseenter="showTip($event, dayName(d.day), `${d.requests.toLocaleString()} 次`)"
              @mouseleave="tip = null"
            ></i>
          </div>
        </div>
        <ul v-else class="bars">
          <li
            v-for="w in weekdays"
            :key="w.label"
            @mouseenter="showTip($event, `星期${w.label}平均`, `${w.value.toLocaleString()} 次`)"
            @mouseleave="tip = null"
          >
            <span>{{ w.label }}</span>
            <span class="track"><span :style="{ width: `${w.pct}%` }"></span></span>
            <strong>{{ w.value.toLocaleString() }}</strong>
          </li>
        </ul>
        <div
          v-if="tip"
          class="habit-tip dtw-tip"
          :style="{ left: `${tip.x}px`, top: `${tip.y}px` }"
          aria-hidden="true"
        >
          <span class="dtw-tip-name">{{ tip.name }}</span>
          <strong class="dtw-tip-value">{{ tip.value }}</strong>
        </div>
        <p class="muted small habit-note">
          近 90 天有呼叫 {{ activeDays }} 天<template v-if="busiest"
            >，最常用{{ busiest }}</template
          >
        </p>
      </section>

      <section class="panel s4">
        <div class="panel-head">
          <h2>MCP 工具</h2>
          <span class="muted small">30 天</span>
          <div class="actions"><RouterLink to="/me/ai-tools">AI 工具</RouterLink></div>
        </div>
        <ul v-if="tools.length" class="tool-list">
          <li v-for="(t, i) in tools" :key="t.tool">
            <span class="chip mi" :class="TOOL_TONES[i]" aria-hidden="true">{{
              TOOL_ICONS[t.tool] ?? 'build'
            }}</span>
            <span class="tool-name"
              ><code>{{ t.tool }}</code
              ><span class="muted small">{{ TOOL_NAMES[t.tool] ?? '其他工具' }}</span></span
            >
            <strong>{{ t.calls.toLocaleString() }}</strong>
          </li>
        </ul>
        <p v-else-if="state" class="muted">還沒有用 AI 工具查資料。</p>
      </section>
    </div>
  </div>
</template>

<style scoped>
.mini {
  position: relative;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.2rem;
  padding: 1rem 1.25rem;
  border-radius: 8px;
  background: color-mix(in srgb, var(--tone) 7%, var(--surface));
  color: inherit;
  text-decoration: none;
}
.mini .chip {
  position: absolute;
  right: -0.9rem;
  bottom: -0.9rem;
  width: 5.5rem;
  height: 5.5rem;
  display: grid;
  place-items: center;
  border-radius: 0;
  background: none;
  font-size: 5.5rem;
  line-height: 1;
  opacity: 0.3;
  transition:
    right 0.3s ease-out,
    bottom 0.3s ease-out,
    transform 0.3s ease-out,
    opacity 0.3s ease-out;
}
.mini:hover .chip {
  right: 1.25rem;
  bottom: calc(50% - 2.75rem);
  transform: scale(1.2);
  opacity: 0.9;
}
@media (prefers-reduced-motion: reduce) {
  .mini .chip {
    transition: none;
  }
}
.mini strong {
  font-size: 1.5rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 1.3;
}
.habit {
  position: relative;
}
.habit-tip {
  position: absolute;
  z-index: 5;
  transform: translate(-50%, calc(-100% - 6px));
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  box-shadow: 0 4px 12px rgb(0 0 0 / 0.3);
  pointer-events: none;
}
.bars li {
  cursor: default;
}
.heat-wrap {
  display: flex;
  gap: 0.4rem;
}
.keys {
  display: flex;
  flex-direction: column;
}
.key-daily {
  flex: 1;
  min-height: 9rem;
  margin-top: 0.75rem;
  padding-top: 0.5rem;
  border-top: 1px solid var(--border);
}
.heat-days {
  display: grid;
  grid-template-rows: repeat(7, 1fr);
  gap: 3px;
  color: var(--text-muted);
  font-size: 0.6875rem;
  line-height: 1;
}
.heat-days span {
  display: flex;
  align-items: center;
}
.heat {
  flex: 1;
  display: grid;
  grid-template-rows: repeat(7, 1fr);
  grid-auto-flow: column;
  grid-auto-columns: minmax(0, 1fr);
  gap: 3px;
  height: 10.5rem;
}
.heat i {
  border-radius: 2px;
  background: var(--surface-muted);
}
.heat i.pad {
  background: none;
}
.heat i.l1 {
  background: #c3dafc;
}
.heat i.l2 {
  background: #6ea2f0;
}
.heat i.l3 {
  background: #2f68d4;
}
.heat i.l4 {
  background: #163788;
}
.bars {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  height: 10.5rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.bars li {
  display: grid;
  grid-template-columns: 1.5rem minmax(0, 1fr) 3.5rem;
  align-items: center;
  gap: 0.6rem;
  font-size: 0.875rem;
}
.bars strong {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.track {
  display: block;
  height: 6px;
  border-radius: 3px;
  background: var(--surface-muted);
  overflow: hidden;
}
.track > span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: #5a9cf8;
}
.habit-note {
  margin: 0.75rem 0 0;
}
.tool-list {
  margin: 0;
  padding: 0;
  list-style: none;
}
.tool-list li {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 0.75rem;
  padding: 0.45rem 0;
}
.tool-name {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.tool-name code {
  overflow: hidden;
  text-overflow: ellipsis;
}
.tool-list .chip {
  width: 2.75rem;
  height: 2.75rem;
  font-size: 1.6rem;
}
.tool-list strong {
  font-variant-numeric: tabular-nums;
}
</style>
