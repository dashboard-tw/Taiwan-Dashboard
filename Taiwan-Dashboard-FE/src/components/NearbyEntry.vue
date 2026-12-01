<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getNearbyTown, getTowns, type Nearby, type Town } from '../api/client'
import { nearbyTips } from '../lib/nearbyTips'
import CountySelect from './CountySelect.vue'

const router = useRouter()
const towns = ref<Town[]>([])
const county = ref<string | null>(null)
const town = ref('')
const saved = ref('')
const mine = ref<Nearby | null>(null)
const tips = computed(() => (mine.value ? nearbyTips(mine.value).slice(0, 3) : []))
const rainMax = computed(() =>
  mine.value?.forecast.length
    ? Math.max(...mine.value.forecast.map((f) => f.rain_chance_pct ?? 0))
    : null,
)
const options = computed(() => towns.value.filter((t) => t.county_code === county.value))

onMounted(async () => {
  try {
    towns.value = await getTowns()
  } catch {
    towns.value = []
  }
  try {
    const stored = localStorage.getItem('nearby-town') ?? ''
    const t = towns.value.find((x) => x.geocode === stored)
    if (t) {
      county.value = t.county_code
      town.value = t.geocode
      saved.value = t.geocode
    }
  } catch {
    // 瀏覽器不允許讀取時略過
  }
  if (saved.value) {
    try {
      mine.value = await getNearbyTown(saved.value)
    } catch {
      saved.value = ''
    }
  }
})

function pickCounty(c: string | null) {
  county.value = c
  town.value = ''
}
function go() {
  if (town.value) void router.push({ path: '/nearby', query: { town: town.value } })
}
function locate() {
  void router.push({ path: '/nearby', query: { locate: '1' } })
}
</script>

<template>
  <section class="entry card" aria-labelledby="nearby-entry-title">
    <div class="intro">
      <h2 id="nearby-entry-title">
        <span class="mi" aria-hidden="true">near_me</span>你家附近現在怎麼樣？
      </h2>
      <p>天氣、空品、淹水、停水停電，還有最近的避難處所與 AED。</p>
    </div>
    <form class="form" @submit.prevent="go">
      <CountySelect
        :model-value="county"
        label="縣市"
        national-label="選擇縣市"
        @update:model-value="pickCounty"
      />
      <label>
        <span class="visually-hidden">鄉鎮市區</span>
        <select v-model="town" class="select" :disabled="!county">
          <option value="">選擇鄉鎮市區</option>
          <option v-for="t in options" :key="t.geocode" :value="t.geocode">{{ t.name }}</option>
        </select>
      </label>
      <button type="submit" class="primary" :disabled="!town">查看</button>
      <button type="button" class="ghost" @click="locate">
        <span class="mi" aria-hidden="true">my_location</span>用我的位置
      </button>
    </form>
    <div v-if="saved" class="mine" aria-live="off">
      <template v-if="mine">
        <RouterLink class="mine-head" :to="{ path: '/nearby', query: { town: saved } }">
          <strong>{{ mine.town.county }}{{ mine.town.name }}</strong>
          <span v-if="mine.weather">{{ mine.weather.temp_c }}°C</span>
          <span v-if="rainMax !== null">
            降雨機率 {{ rainMax }}%{{
              rainMax < 30 ? '，不用帶傘' : rainMax >= 60 ? '，記得帶傘' : ''
            }}
          </span>
          <span v-if="mine.aqi?.aqi != null"
            >AQI {{ mine.aqi.aqi }} {{ mine.aqi.status ?? '' }}</span
          >
          <span class="more">看詳細<span class="mi" aria-hidden="true">chevron_right</span></span>
        </RouterLink>
        <ul v-if="tips.length" class="mine-tips">
          <li v-for="t in tips" :key="t.title" :class="t.level">
            <span class="mi" aria-hidden="true">{{ t.icon }}</span
            >{{ t.title }}
          </li>
        </ul>
      </template>
      <div v-else class="mine-ph" aria-hidden="true"></div>
    </div>
  </section>
</template>

<style scoped>
.entry {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem 1.5rem;
  margin-bottom: var(--font-m);
  padding: var(--font-ms) var(--font-m);
  border-left: 4px solid var(--accent);
}
h2 {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  margin: 0;
  font-size: var(--font-m);
  font-weight: 700;
}
h2 .mi {
  color: var(--accent);
}
.intro p {
  margin: 0.25rem 0 0;
  color: var(--text-muted);
  font-size: var(--font-ms);
}
.form {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
}
.primary,
.ghost {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  height: 2.25rem;
  padding: 0 0.9rem;
  border-radius: var(--radius);
  font: inherit;
  cursor: pointer;
}
.primary {
  border: 1px solid var(--accent);
  background: var(--accent);
  color: var(--accent-text);
}
.primary:disabled {
  opacity: 0.5;
  cursor: default;
}
.ghost {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text-primary);
}
.ghost .mi {
  font-size: 1.1rem;
}
.mine {
  flex-basis: 100%;
  padding-top: 0.6rem;
  border-top: 1px solid var(--border);
}
.mine-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.25rem 1rem;
  color: var(--text-primary);
  text-decoration: none;
}
.mine-head .more {
  display: inline-flex;
  align-items: center;
  margin-left: auto;
  color: var(--accent);
  font-size: var(--font-ms);
}
.mine-tips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  margin: 0.5rem 0 0;
  padding: 0;
  list-style: none;
}
.mine-tips li {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0.15rem 0.6rem;
  border-radius: 999px;
  background: var(--surface-muted);
  font-size: var(--font-s);
}
.mine-tips li .mi {
  font-size: 1rem;
}
.mine-tips li.warn .mi {
  color: #d97706;
}
.mine-tips li.alert .mi {
  color: #dc2626;
}
.mine-ph {
  height: 3.6rem;
  border-radius: var(--radius);
  background: var(--surface-muted);
}
</style>
