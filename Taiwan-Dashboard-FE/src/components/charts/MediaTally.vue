<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import AnimatedNumber from './AnimatedNumber.vue'
import TickNumber from './TickNumber.vue'

// 選舉夜暫時：電視台自行統計的票數（經聯合新聞網整理），不是中選會資料，畫面清楚標示
type Row = { source: string; ratio: number; votes: number }
type Cand = {
  number: number
  name: string
  faction: { name: string }
  list: Row[]
  stamp_elected: boolean
}
type City = { city: string; candidate: Cand[] }

const SOURCE = '東森'
const data = ref<City[]>([])
const updated = ref('')
let timer = 0

async function load() {
  try {
    const r = await fetch(`/media-vote.json?t=${Date.now()}`, { cache: 'no-store' })
    if (!r.ok) return
    const j = (await r.json()) as Record<string, City>
    data.value = Object.values(j)
    updated.value = new Date().toLocaleTimeString('zh-TW', { hour: '2-digit', minute: '2-digit' })
  } catch {}
}
onMounted(() => {
  void load()
  timer = window.setInterval(() => {
    if (document.visibilityState === 'visible') void load()
  }, 15_000)
})
onBeforeUnmount(() => clearInterval(timer))

const PARTY: Record<string, string> = { 民進黨: '#1b9431', 國民黨: '#1f3fae', 民眾黨: '#1f9e9e' }

const cities = computed(() =>
  data.value
    .map((c) => ({
      city: c.city.replace(/^台/, '臺'),
      cands: c.candidate
        .map((k) => {
          const row = k.list.find((l) => l.source === SOURCE)
          return {
            no: k.number,
            name: k.name,
            party: k.faction?.name ?? '',
            votes: row?.votes ?? 0,
            ratio: row?.ratio ?? 0,
            color: PARTY[k.faction?.name ?? ''] ?? '#7a7d82',
          }
        })
        .sort((a, b) => b.votes - a.votes),
    }))
    .filter((c) => c.cands.some((k) => k.votes > 0)),
)
</script>

<template>
  <section v-if="cities.length" class="media" aria-labelledby="media-title">
    <header>
      <h3 id="media-title">電視台統計</h3>
      <p class="warn">
        <span class="mi" aria-hidden="true">info</span
        >{{ SOURCE }}自行統計的票數，經聯合新聞網整理，不是中選會資料，可能跟最終結果有落差。
      </p>
      <span class="time">{{ updated }} 更新</span>
    </header>
    <ul>
      <li v-for="c in cities" :key="c.city">
        <strong class="city">{{ c.city }}</strong>
        <span v-for="k in c.cands.slice(0, 2)" :key="k.no" class="cand">
          <i aria-hidden="true" :style="{ background: k.color }"></i>{{ k.name
          }}<small>{{ k.party }}</small> <b><TickNumber :value="k.votes" /></b
          ><small><AnimatedNumber :value="k.ratio" :decimals="2" />%</small>
        </span>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.media {
  padding: 0.85rem 1rem;
  border: 1px dashed var(--border-strong);
  border-radius: var(--radius);
  background: var(--warning-bg);
}
header {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.25rem 0.75rem;
  margin-bottom: 0.5rem;
}
h3 {
  margin: 0;
  font-size: 1.05rem;
}
.warn {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  margin: 0;
  color: var(--warning-text);
  font-size: var(--font-s);
  font-weight: 700;
}
.time {
  margin-left: auto;
  color: var(--text-secondary);
  font-size: var(--font-s);
}
ul {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 19rem), 1fr));
  gap: 0.35rem 1rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.15rem 0.6rem;
  padding: 0.3rem 0;
  border-top: 1px solid var(--border);
  font-variant-numeric: tabular-nums;
}
.city {
  min-width: 3.5em;
}
.cand {
  display: inline-flex;
  align-items: baseline;
  gap: 0.25rem;
}
.cand i {
  display: inline-block;
  width: 0.6em;
  height: 0.6em;
  border-radius: 2px;
}
small {
  color: var(--text-secondary);
  font-size: var(--font-s);
}
</style>
