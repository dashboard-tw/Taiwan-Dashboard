<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  getNearbyPoint,
  getNearbyTown,
  getTowns,
  type Nearby,
  type NearbyPlace,
  type Town,
} from '../api/client'
import AnimatedNumber from '../components/charts/AnimatedNumber.vue'
import { nearbyTips } from '../lib/nearbyTips'
import CountySelect from '../components/CountySelect.vue'
import { usePageTitle } from '../composables/usePageTitle'
import { formatObserved } from '../lib/format'

usePageTitle('我家附近')

const STORE_KEY = 'nearby-town'
const route = useRoute()
const router = useRouter()

const towns = ref<Town[]>([])
const county = ref<string | null>(null)
const result = ref<Nearby | null>(null)
const loading = ref(
  typeof window !== 'undefined' && /[?&](town|locate)=/.test(window.location.search),
)
const usingLocation = ref(false)
const message = ref('')

const townOptions = computed(() => towns.value.filter((t) => t.county_code === county.value))
const townCode = computed(() => (typeof route.query.town === 'string' ? route.query.town : ''))

function remember(code: string) {
  try {
    localStorage.setItem(STORE_KEY, code)
  } catch {
    // 瀏覽器不允許儲存時略過
  }
}
function recalled(): string {
  try {
    return localStorage.getItem(STORE_KEY) ?? ''
  } catch {
    return ''
  }
}

async function loadTown(code: string) {
  const t = towns.value.find((x) => x.geocode === code)
  if (!t) return
  county.value = t.county_code
  usingLocation.value = false
  loading.value = true
  message.value = ''
  try {
    result.value = await getNearbyTown(code)
    remember(code)
  } catch {
    message.value = '資料載入失敗，請稍後再試'
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  try {
    towns.value = await getTowns()
  } catch {
    message.value = '鄉鎮清單載入失敗，請稍後再試'
    return
  }
  if (route.query.locate === '1') {
    locate()
    return
  }
  const code = townCode.value || recalled()
  if (code && towns.value.some((t) => t.geocode === code)) {
    if (!townCode.value) void router.replace({ query: { town: code } })
    else void loadTown(code)
  }
})

watch(townCode, (code) => {
  if (code) void loadTown(code)
})

function pickCounty(c: string | null) {
  county.value = c
}
function pickTown(e: Event) {
  const code = (e.target as HTMLSelectElement).value
  if (code) void router.replace({ query: { town: code } })
}

function locate() {
  if (!('geolocation' in navigator)) {
    message.value = '這個瀏覽器不支援定位'
    return
  }
  loading.value = true
  message.value = ''
  navigator.geolocation.getCurrentPosition(
    async (pos) => {
      try {
        result.value = await getNearbyPoint(pos.coords.latitude, pos.coords.longitude)
        usingLocation.value = true
        county.value = result.value.town.county_code
        void router.replace({ query: {} })
      } catch {
        message.value = '這個位置查不到資料，請改用鄉鎮市區選擇'
      } finally {
        loading.value = false
      }
    },
    () => {
      loading.value = false
      message.value = '無法取得你的位置，請改用鄉鎮市區選擇'
    },
    { enableHighAccuracy: false, timeout: 10000, maximumAge: 300000 },
  )
}

function distance(m: number): string {
  if (m < 1000) return `${Math.round(m / 10) * 10} 公尺`
  return `${(m / 1000).toFixed(1)} 公里`
}
const dayHour = new Intl.DateTimeFormat('zh-TW', {
  timeZone: 'Asia/Taipei',
  month: 'numeric',
  day: 'numeric',
  hour: 'numeric',
  hourCycle: 'h23',
})
function period(iso: string): string {
  const p = (d: Date) => Object.fromEntries(dayHour.formatToParts(d).map((x) => [x.type, x.value]))
  const a = p(new Date(iso))
  const now = p(new Date())
  const day = a.month === now.month && a.day === now.day ? '今天' : `${a.month}/${a.day}`
  return `${day} ${Number(a.hour)} 時`
}

function eventWhen(start: string, end: string): string {
  const a = period(start).replace(/ \d+ 時$/, '')
  const b = period(end).replace(/ \d+ 時$/, '')
  return a === b ? a : `${a} 到 ${b}`
}

const placeGroups = computed(() =>
  result.value
    ? ([
        { title: '避難收容處所', icon: 'night_shelter', list: result.value.shelters },
        { title: 'AED', icon: 'monitor_heart', list: result.value.aed },
        { title: '長照據點', icon: 'elderly', list: result.value.ltc },
      ] satisfies { title: string; icon: string; list: NearbyPlace[] }[])
    : [],
)
const tips = computed(() => (result.value ? nearbyTips(result.value) : []))

const heading = computed(() => {
  if (!result.value) return ''
  const t = result.value.town
  return usingLocation.value ? `你的位置附近（${t.county}${t.name}）` : `${t.county}${t.name}`
})
</script>

<template>
  <div class="page">
    <div class="page-title">
      <h1>
        <span class="mi" aria-hidden="true">near_me</span>
        我家附近
      </h1>
      <span class="tools">
        <CountySelect
          :model-value="county"
          label="縣市"
          national-label="選擇縣市"
          @update:model-value="pickCounty"
        />
        <label>
          <span class="visually-hidden">鄉鎮市區</span>
          <select
            class="select"
            :value="usingLocation ? '' : townCode"
            :disabled="!county"
            @change="pickTown"
          >
            <option value="">選擇鄉鎮市區</option>
            <option v-for="t in townOptions" :key="t.geocode" :value="t.geocode">
              {{ t.name }}
            </option>
          </select>
        </label>
        <button type="button" class="locate" @click="locate">
          <span class="mi" aria-hidden="true">my_location</span>用我的位置
        </button>
      </span>
    </div>

    <p v-if="message" class="notice" role="alert">{{ message }}</p>
    <p v-if="!result && !loading && !message" class="notice">
      選擇縣市和鄉鎮市區，或按「用我的位置」。位置只用來查詢，不會儲存。
    </p>

    <template v-if="result || loading">
      <h2 class="place-title" :class="{ placeholder: !result }">{{ heading }}</h2>
      <section class="card tips" aria-labelledby="tips-title">
        <h3 id="tips-title"><span class="mi" aria-hidden="true">checklist</span>今天要注意</h3>
        <ul v-if="result && tips.length" class="tip-list">
          <li v-for="t in tips" :key="t.title" :class="['tip', t.level]">
            <span class="mi" aria-hidden="true">{{ t.icon }}</span>
            <div>
              <strong>{{ t.title }}</strong>
              <p>{{ t.text }}</p>
            </div>
          </li>
        </ul>
        <p v-else-if="result" class="empty">目前沒有需要特別注意的事。</p>
        <div v-else class="ph short" />
      </section>
      <div class="grid" :aria-busy="loading">
        <section class="card box">
          <h3><span class="mi" aria-hidden="true">wb_sunny</span>天氣</h3>
          <template v-if="result">
            <p v-if="result.weather" class="big">
              <AnimatedNumber :value="result.weather.temp_c" :decimals="1" /><span class="u"
                >°C</span
              >
            </p>
            <p v-if="result.weather" class="sub">
              {{ result.weather.station }}測站・{{ distance(result.weather.distance_m) }}・{{
                formatObserved(result.weather.observed_at)
              }}
            </p>
            <ul class="forecast">
              <li v-for="f in result.forecast" :key="f.starts_at">
                <span>{{ period(f.starts_at) }}</span>
                <span>{{ f.weather ?? '—' }}</span>
                <span>{{ f.temp_c ?? '—' }}°C</span>
                <span>降雨 {{ f.rain_chance_pct ?? '—' }}%</span>
              </li>
            </ul>
            <p v-if="!result.weather && !result.forecast.length" class="empty">附近沒有天氣資料</p>
          </template>
          <div v-else class="ph" />
        </section>

        <section class="card box">
          <h3><span class="mi" aria-hidden="true">water_drop</span>雨量與空氣</h3>
          <template v-if="result">
            <dl class="pairs">
              <template v-if="result.rain">
                <dt>近 1 小時雨量</dt>
                <dd><AnimatedNumber :value="result.rain.past1hr_mm" :decimals="1" /> 毫米</dd>
                <dt>今天累積雨量</dt>
                <dd><AnimatedNumber :value="result.rain.today_mm" :decimals="1" /> 毫米</dd>
              </template>
              <template v-if="result.aqi">
                <dt>空氣品質指標</dt>
                <dd>
                  <AnimatedNumber :value="result.aqi.aqi" :decimals="0" />
                  <span v-if="result.aqi.status" class="tag">{{ result.aqi.status }}</span>
                </dd>
                <dt>PM2.5</dt>
                <dd><AnimatedNumber :value="result.aqi.pm25_ug_m3" :decimals="0" /> μg/m³</dd>
              </template>
            </dl>
            <p v-if="result.rain" class="sub">
              雨量：{{ result.rain.station }}・{{ distance(result.rain.distance_m) }}
            </p>
            <p v-if="result.aqi" class="sub">
              空氣：{{ result.aqi.site }}測站・{{ distance(result.aqi.distance_m) }}
            </p>
            <p v-if="!result.rain && !result.aqi" class="empty">附近沒有測站</p>
          </template>
          <div v-else class="ph" />
        </section>

        <section class="card box">
          <h3><span class="mi" aria-hidden="true">flood</span>淹水感測器</h3>
          <template v-if="result">
            <p v-if="!result.flood.sensors" class="empty">2 公里內沒有淹水感測器</p>
            <template v-else>
              <p class="big">
                <AnimatedNumber :value="result.flood.flooded.length" :decimals="0" />
                <span class="u">/ {{ result.flood.sensors }} 個有積水</span>
              </p>
              <p class="sub">2 公里內的感測器</p>
              <ul class="places">
                <li v-for="f in result.flood.flooded" :key="f.name">
                  <span class="name">{{ f.name }}</span>
                  <span class="meta">積水 {{ f.depth_cm }} 公分・{{ distance(f.distance_m) }}</span>
                </li>
              </ul>
            </template>
          </template>
          <div v-else class="ph" />
        </section>

        <section class="card box">
          <h3><span class="mi" aria-hidden="true">power_off</span>停電停水</h3>
          <template v-if="result">
            <p v-if="!result.outages.length" class="empty">目前沒有停電或停水公告</p>
            <ul v-else class="places">
              <li v-for="(o, i) in result.outages" :key="i">
                <span class="name">
                  <span class="tag">{{ o.kind === 'power' ? '停電' : '停水' }}</span>
                  {{ o.area }}
                </span>
                <span v-if="o.starts_at" class="meta">
                  {{ formatObserved(o.starts_at) }} 到
                  {{ o.ends_at ? formatObserved(o.ends_at) : '未定' }}
                </span>
                <span v-else-if="o.expected_restore" class="meta"
                  >預計 {{ o.expected_restore }} 恢復</span
                >
              </li>
            </ul>
          </template>
          <div v-else class="ph" />
        </section>

        <section v-if="result && result.events.length" class="card box">
          <h3><span class="mi" aria-hidden="true">theater_comedy</span>這週附近的藝文活動</h3>
          <ol class="places">
            <li v-for="e in result.events" :key="e.title + e.starts_at">
              <span class="name">
                <a v-if="e.url" :href="e.url" target="_blank" rel="noopener">{{ e.title }}</a>
                <template v-else>{{ e.title }}</template>
                <span v-if="e.free" class="tag open">免費</span>
              </span>
              <span class="meta">
                {{ eventWhen(e.starts_at, e.ends_at) }}・{{ e.category }}・{{
                  distance(e.distance_m)
                }}
              </span>
              <span v-if="e.venue" class="meta">{{ e.venue }}</span>
            </li>
          </ol>
        </section>
        <section v-for="g in placeGroups" :key="g.title" class="card box">
          <h3>
            <span class="mi" aria-hidden="true">{{ g.icon }}</span
            >最近的{{ g.title }}
          </h3>
          <p v-if="!g.list.length" class="empty">附近沒有資料</p>
          <ol v-else class="places">
            <li v-for="p in g.list" :key="p.name + p.distance_m">
              <span class="name">
                {{ p.name }}
                <span v-if="p.open" class="tag open">開設中</span>
              </span>
              <span class="meta">
                {{ distance(p.distance_m) }}<template v-if="p.detail">・{{ p.detail }}</template>
              </span>
              <span v-if="p.address" class="meta">{{ p.address }}</span>
              <a
                class="map-link"
                :href="`https://www.google.com/maps/search/?api=1&query=${p.lat},${p.lon}`"
                target="_blank"
                rel="noopener"
                >在地圖上看</a
              >
            </li>
          </ol>
        </section>
        <template v-if="!result">
          <section v-for="i in 3" :key="`p${i}`" class="card box"><div class="ph tall" /></section>
        </template>
      </div>
      <p class="source">
        資料來源：中央氣象署、環境部、經濟部水利署、內政部消防署、衛生福利部、台灣電力公司、各自來水事業單位，經本站整理。距離是從鄉鎮中心或你的位置算起的直線距離。
      </p>
    </template>
  </div>
</template>

<style scoped>
.page-title {
  flex-wrap: wrap;
}
.page-title > h1 {
  white-space: nowrap;
}
.notice,
.source {
  max-width: 40em;
  color: var(--text-muted);
}
.source {
  margin-top: var(--font-m);
  font-size: var(--font-s);
}
.tools {
  flex-wrap: wrap;
  justify-content: flex-end;
}
.locate {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  height: 2.25rem;
  padding: 0 0.75rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
  cursor: pointer;
}
.locate .mi {
  font-size: 1.1rem;
}
.place-title {
  min-height: 1.6em;
  margin: 0 0 var(--font-ms);
  font-size: var(--font-l);
  font-weight: 700;
}
.place-title.placeholder {
  width: 10rem;
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.tips {
  margin-bottom: var(--font-m);
  padding: var(--font-ms) var(--font-m);
}
.tip-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(16rem, 1fr));
  gap: 0.6rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.tip {
  display: flex;
  gap: 0.6rem;
  padding: 0.6rem 0.75rem;
  border-left: 4px solid var(--border-strong);
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.tip.warn {
  border-left-color: #d97706;
}
.tip.alert {
  border-left-color: #dc2626;
}
.tip .mi {
  font-size: 1.4rem;
  color: var(--text-secondary);
}
.tip.warn .mi {
  color: #d97706;
}
.tip.alert .mi {
  color: #dc2626;
}
.tip strong {
  display: block;
  font-size: var(--font-ms);
}
.tip p {
  margin: 0.15rem 0 0;
  color: var(--text-secondary);
  font-size: var(--font-s);
  line-height: 1.5;
}
.ph.short {
  height: 3.5rem;
}
.grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--font-m);
}
@media (min-width: 45em) {
  .grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (min-width: 75em) {
  .grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
.box {
  min-height: 14rem;
  padding: var(--font-ms) var(--font-m);
}
h3 {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  margin: 0 0 0.6rem;
  font-size: var(--font-ms);
  font-weight: 700;
}
h3 .mi {
  font-size: 1.2rem;
  color: var(--text-secondary);
}
.big {
  margin: 0;
  font-size: var(--font-xl);
  font-variant-numeric: tabular-nums;
}
.u {
  margin-left: 0.25em;
  font-size: var(--font-ms);
  color: var(--text-secondary);
}
.sub,
.empty {
  margin: 0.25rem 0 0;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.empty {
  font-size: var(--font-ms);
}
.forecast {
  margin: 0.75rem 0 0;
  padding: 0;
  list-style: none;
}
.forecast li {
  display: grid;
  grid-template-columns: 6.5em 1fr auto auto;
  gap: 0.6em;
  padding: 0.35rem 0;
  border-top: 1px solid var(--border);
  font-size: var(--font-ms);
}
.pairs {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 0.35rem 1rem;
  margin: 0 0 0.5rem;
  font-size: var(--font-ms);
}
.pairs dt {
  color: var(--text-secondary);
}
.pairs dd {
  margin: 0;
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.places {
  margin: 0.5rem 0 0;
  padding: 0;
  list-style: none;
}
.places li {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  padding: 0.45rem 0;
  border-top: 1px solid var(--border);
}
.places .name {
  font-size: var(--font-ms);
  overflow-wrap: anywhere;
}
.map-link {
  align-self: flex-start;
  margin-top: 0.15rem;
  font-size: var(--font-s);
}
.places .meta {
  color: var(--text-muted);
  font-size: var(--font-s);
  overflow-wrap: anywhere;
}
.tag {
  display: inline-block;
  margin-left: 0.3em;
  padding: 0 0.4em;
  border-radius: var(--radius);
  background: var(--surface-muted);
  font-size: var(--font-s);
  vertical-align: middle;
}
.places .name .tag:first-child {
  margin: 0 0.3em 0 0;
}
.tag.open {
  background: var(--warning-bg);
  color: var(--warning-text);
}
.ph {
  height: 9rem;
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.ph.tall {
  height: 11rem;
}
</style>
