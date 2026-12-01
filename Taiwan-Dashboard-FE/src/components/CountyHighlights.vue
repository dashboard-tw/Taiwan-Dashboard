<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { getComponentData, getComponents } from '../api/client'
import type { ByCountyItem, ComponentInfo } from '../api/types'
import { ANALYSIS_INDICATORS } from '../lib/analysisIndicators'
import { formatNumber } from '../lib/format'
import { betterOf, verdict } from '../lib/better'

const props = defineProps<{ code: string; name: string }>()

interface Row {
  slug: string
  name: string
  value: number
  rank: number
  total: number
  unit: string
  decimals: number
}

const data = ref<Map<string, Map<string, number>>>(new Map())
const info = ref<Map<string, ComponentInfo>>(new Map())
const loaded = ref(false)

onMounted(async () => {
  try {
    info.value = new Map((await getComponents()).map((c) => [c.slug, c]))
  } catch {
    info.value = new Map()
  }
  const results = await Promise.allSettled(
    ANALYSIS_INDICATORS.map(async (i) => {
      const res = await getComponentData(i.slug)
      if (res.meta.data_shape !== 'by_county') return null
      const m = new Map<string, number>()
      for (const r of res.data as ByCountyItem[]) {
        if (typeof r.data === 'number' && Number.isFinite(r.data)) m.set(r.county_code, r.data)
      }
      return [i.slug, m] as const
    }),
  )
  const out = new Map<string, Map<string, number>>()
  for (const r of results) if (r.status === 'fulfilled' && r.value) out.set(r.value[0], r.value[1])
  data.value = out
  loaded.value = true
})

const rows = computed<Row[]>(() => {
  const list: Row[] = []
  for (const ind of ANALYSIS_INDICATORS) {
    const m = data.value.get(ind.slug)
    const v = m?.get(props.code)
    if (!m || v === undefined || m.size < 15) continue
    let higher = 0
    for (const x of m.values()) if (x > v) higher++
    const c = info.value.get(ind.slug)
    list.push({
      slug: ind.slug,
      name: ind.name,
      value: v,
      rank: higher + 1,
      total: m.size,
      unit: c?.unit ?? '',
      decimals: c?.decimals ?? 0,
    })
  }
  return list
})
function bestPos(r: Row): number {
  return betterOf(r.slug) === 'high' ? r.rank : r.total - r.rank + 1
}
const judged = computed(() => rows.value.filter((r) => betterOf(r.slug)))
const top = computed(() =>
  judged.value
    .filter((r) => bestPos(r) <= 3)
    .sort((a, b) => bestPos(a) - bestPos(b))
    .slice(0, 4),
)
const bottom = computed(() =>
  judged.value
    .filter((r) => bestPos(r) > r.total - 3)
    .sort((a, b) => b.total - bestPos(b) - (a.total - bestPos(a)))
    .slice(0, 4),
)
const order = new Map(ANALYSIS_INDICATORS.map((i, n) => [i.slug, n]))
const allRows = computed(() =>
  [...rows.value].sort((a, b) => (order.get(a.slug) ?? 0) - (order.get(b.slug) ?? 0)),
)

function place(r: Row): string {
  return r.rank <= r.total / 2 ? `第 ${r.rank} 高` : `第 ${r.total - r.rank + 1} 低`
}

function fmt(r: Row) {
  return `${formatNumber(r.value, Number.isInteger(r.value) ? 0 : r.decimals)}${r.unit ? ` ${r.unit}` : ''}`
}
</script>

<template>
  <section class="card highlights" aria-labelledby="highlights-title">
    <h2 id="highlights-title">{{ name }}和其他縣市比起來</h2>
    <div v-if="loaded && (top.length || bottom.length)" class="cols">
      <div>
        <h3><span class="mi good" aria-hidden="true">thumb_up</span>表現較好</h3>
        <ul>
          <li v-for="r in top" :key="r.slug">
            <RouterLink :to="`/components/${r.slug}?county=${code}`">{{ r.name }}</RouterLink>
            <span class="rank">{{ place(r) }}</span>
            <span class="val">{{ fmt(r) }}</span>
          </li>
          <li v-if="!top.length" class="none">沒有排在全國前三的指標</li>
        </ul>
      </div>
      <div>
        <h3><span class="mi bad" aria-hidden="true">priority_high</span>需要注意</h3>
        <ul>
          <li v-for="r in bottom" :key="r.slug">
            <RouterLink :to="`/components/${r.slug}?county=${code}`">{{ r.name }}</RouterLink>
            <span class="rank">{{ place(r) }}</span>
            <span class="val">{{ fmt(r) }}</span>
          </li>
          <li v-if="!bottom.length" class="none">沒有排在全國後三的指標</li>
        </ul>
      </div>
    </div>
    <div v-else-if="!loaded" class="ph" aria-hidden="true"></div>
    <details v-if="loaded && allRows.length" class="all">
      <summary>看全部 {{ allRows.length }} 個指標的名次</summary>
      <ul>
        <li v-for="r in allRows" :key="r.slug">
          <RouterLink :to="`/components/${r.slug}?county=${code}`">{{ r.name }}</RouterLink>
          <span class="rank">
            <span
              v-if="verdict(r.slug, r.rank, r.total)"
              class="dot"
              :class="verdict(r.slug, r.rank, r.total)"
              aria-hidden="true"
            ></span
            >{{ place(r) }}
          </span>
          <span class="val">{{ fmt(r) }}</span>
        </li>
      </ul>
    </details>
    <p class="note">
      從 {{ judged.length || '' }} 個分得出好壞的縣市指標找出。<RouterLink
        :to="`/compare/${code}/${code === '63000' ? '64000' : '63000'}`"
        >和其他縣市逐項比較</RouterLink
      >
    </p>
  </section>
</template>

<style scoped>
.highlights {
  margin-bottom: var(--font-m);
  padding: var(--font-ms) var(--font-m);
}
h2 {
  margin: 0 0 0.6rem;
  font-size: var(--font-m);
  font-weight: 700;
}
.cols {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(17rem, 1fr));
  gap: 0.5rem 2rem;
}
h3 {
  display: flex;
  align-items: center;
  gap: 0.3rem;
  margin: 0 0 0.3rem;
  color: var(--text-secondary);
  font-size: var(--font-ms);
  font-weight: 600;
}
.mi {
  font-size: 1.1rem;
}
.good {
  color: #16a34a;
}
.bad {
  color: #dc2626;
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: grid;
  grid-template-columns: 1fr auto auto;
  gap: 0.75rem;
  align-items: baseline;
  padding: 0.35rem 0;
  border-top: 1px solid var(--border);
  font-size: var(--font-ms);
}
li a {
  color: var(--text-primary);
}
.rank {
  color: var(--text-muted);
  font-size: var(--font-s);
  white-space: nowrap;
}
.val {
  min-width: 6rem;
  text-align: right;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.none {
  display: block;
  color: var(--text-muted);
}
.all {
  margin-top: 0.6rem;
}
.all summary {
  cursor: pointer;
  color: var(--text-secondary);
  font-size: var(--font-ms);
}
.all ul {
  margin-top: 0.4rem;
  columns: 2 26rem;
  column-gap: 2rem;
}
.all li {
  break-inside: avoid;
}
.dot {
  display: inline-block;
  width: 0.5em;
  height: 0.5em;
  margin-right: 0.3em;
  border-radius: 50%;
}
.dot.good {
  background: #16a34a;
}
.dot.bad {
  background: #dc2626;
}
.note {
  margin: 0.5rem 0 0;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.ph {
  height: 9.5rem;
  border-radius: var(--radius);
  background: var(--surface-muted);
}
</style>
