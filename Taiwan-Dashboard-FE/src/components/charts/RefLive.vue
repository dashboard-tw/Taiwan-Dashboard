<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { formatNumber } from '../../lib/format'
import AnimatedNumber from './AnimatedNumber.vue'
import TickNumber from './TickNumber.vue'

// 選舉夜暫時：公投第 22 案即時開票（中選會計票網頁，伺服器每 30 秒整理一次）
type Area = {
  code: string
  name: string
  sent: number | null
  total: number | null
  agree: number | null
  disagree: number | null
  valid: number | null
  turnout: number | null
  electorate: number | null
  agreeOfElectorate: number | null
}
const data = ref<{ title: string; updated: string; areas: Area[] } | null>(null)
let timer = 0

async function load() {
  try {
    const r = await fetch(`/ref-live.json?t=${Date.now()}`, { cache: 'no-store' })
    if (r.ok) data.value = await r.json()
  } catch {}
}
onMounted(() => {
  void load()
  timer = window.setInterval(() => {
    if (document.visibilityState === 'visible') void load()
  }, 15_000)
})
onBeforeUnmount(() => clearInterval(timer))

const nat = computed(() => data.value?.areas.find((a) => a.code === '00000') ?? null)
const counties = computed(() =>
  (data.value?.areas ?? []).filter((a) => a.code !== '00000' && a.valid),
)
const pct = (a: Area, k: 'agree' | 'disagree') => (a.valid ? ((a[k] ?? 0) / a.valid) * 100 : 0)
const progress = (a: Area) => (a.total ? ((a.sent ?? 0) / a.total) * 100 : 0)
</script>

<template>
  <section v-if="nat && nat.valid" class="ref" aria-labelledby="ref-title">
    <header>
      <h3 id="ref-title">{{ data!.title }}</h3>
      <span class="time"
        >開票 <AnimatedNumber :value="progress(nat)" :decimals="1" />%・{{
          data!.updated
        }}
        更新</span
      >
    </header>
    <div class="nat">
      <div class="side agree">
        <span class="k">同意</span>
        <strong><AnimatedNumber :value="pct(nat, 'agree')" :decimals="2" />%</strong>
        <span class="v"><TickNumber :value="nat.agree" /> 票</span>
      </div>
      <div class="side disagree">
        <span class="k">不同意</span>
        <strong><AnimatedNumber :value="pct(nat, 'disagree')" :decimals="2" />%</strong>
        <span class="v"><TickNumber :value="nat.disagree" /> 票</span>
      </div>
    </div>
    <span class="bar" aria-hidden="true"
      ><i class="a" :style="{ width: `${pct(nat, 'agree')}%` }"></i
      ><i class="d" :style="{ width: `${pct(nat, 'disagree')}%` }"></i
    ></span>
    <p class="gate">
      通過門檻是同意票多於不同意票，而且同意票達投票權人總數的 25%。目前同意票占投票權人總數
      <strong><AnimatedNumber :value="nat.agreeOfElectorate" :decimals="2" />%</strong>，投票率
      <AnimatedNumber :value="nat.turnout" :decimals="2" />%（已回報的投開票所）。
    </p>
    <details>
      <summary>各縣市同意率</summary>
      <ul>
        <li v-for="a in counties" :key="a.code">
          <span class="c">{{ a.name }}</span>
          <span class="mini" aria-hidden="true"
            ><i :style="{ width: `${pct(a, 'agree')}%` }"></i
          ></span>
          <span class="n">同意 {{ formatNumber(pct(a, 'agree'), 2) }}%</span>
          <small>開票 {{ formatNumber(progress(a), 1) }}%</small>
        </li>
      </ul>
    </details>
    <p class="src">資料來源：中央選舉委員會，經本站整理。最終結果以中選會公告為準。</p>
  </section>
</template>

<style scoped>
.ref {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.85rem 1rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
}
header {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.5rem;
}
h3 {
  margin: 0;
  font-size: 1.1rem;
}
.time,
small,
.src {
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.nat {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
}
.side {
  display: flex;
  flex-direction: column;
  font-variant-numeric: tabular-nums;
}
.side.disagree {
  align-items: flex-end;
}
.side strong {
  font-size: 1.8rem;
  line-height: 1.1;
}
.k {
  font-weight: 700;
}
.agree .k {
  color: #0f766e;
}
.v {
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.bar {
  display: flex;
  justify-content: space-between;
  height: 12px;
  overflow: hidden;
  border-radius: 6px;
  background: var(--border);
}
.bar i {
  transition: width 0.8s ease-out;
}
.bar .a {
  background: #0f766e;
}
.bar .d {
  background: #8b9098;
}
.gate {
  margin: 0;
  font-size: var(--font-s);
}
details summary {
  cursor: pointer;
  font-size: var(--font-s);
}
ul {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 16rem), 1fr));
  gap: 0.3rem 1rem;
  margin: 0.4rem 0 0;
  padding: 0;
  list-style: none;
  font-size: var(--font-s);
  font-variant-numeric: tabular-nums;
}
li {
  display: grid;
  grid-template-columns: 3.5em 1fr auto auto;
  align-items: center;
  gap: 0.4rem;
}
.mini {
  height: 6px;
  overflow: hidden;
  border-radius: 3px;
  background: var(--border);
}
.mini i {
  display: block;
  height: 100%;
  background: #0f766e;
}
.src {
  margin: 0;
}
@media (prefers-reduced-motion: reduce) {
  .bar i {
    transition: none;
  }
}
</style>
