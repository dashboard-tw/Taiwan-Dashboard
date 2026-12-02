<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getComponentData, getComponents, peekComponents } from '../api/client'
import type { ByCountyItem, ComponentInfo } from '../api/types'
import AnimatedNumber from '../components/charts/AnimatedNumber.vue'
import CompareRadar from '../components/CompareRadar.vue'
import CountySelect from '../components/CountySelect.vue'
import { usePageTitle } from '../composables/usePageTitle'
import { COMPARE_GROUPS } from '../lib/compare'
import { betterLabel, betterOf, verdict } from '../lib/better'
import { useCatalog } from '../stores/catalog'

const props = defineProps<{ a: string; b: string }>()
const router = useRouter()
const catalog = useCatalog()
void catalog.load()

const nameA = computed(() => catalog.countyName(props.a))
const nameB = computed(() => catalog.countyName(props.b))
usePageTitle(
  computed(() => (nameA.value && nameB.value ? `${nameA.value}與${nameB.value}比較` : '縣市比較')),
)

const info = ref<Map<string, ComponentInfo>>(
  new Map((peekComponents() ?? []).map((c) => [c.slug, c])),
)
const values = ref<Record<string, Map<string, number>>>({})
const failed = ref<Record<string, boolean>>({})

onMounted(async () => {
  try {
    info.value = new Map((await getComponents()).map((c) => [c.slug, c]))
  } catch {
    // 名稱讀不到時用預設名稱
  }
})

onMounted(() => {
  for (const g of COMPARE_GROUPS) {
    for (const item of g.items) {
      getComponentData(item.slug)
        .then((res) => {
          if (res.meta.data_shape !== 'by_county') throw new Error('shape')
          const m = new Map<string, number>()
          for (const r of res.data as ByCountyItem[]) {
            if (typeof r.data === 'number' && Number.isFinite(r.data)) m.set(r.county_code, r.data)
          }
          values.value = { ...values.value, [item.slug]: m }
        })
        .catch(() => {
          failed.value = { ...failed.value, [item.slug]: true }
        })
    }
  }
})

function unit(slug: string) {
  return info.value.get(slug)?.unit ?? ''
}
function decimals(slug: string) {
  return info.value.get(slug)?.decimals ?? 0
}
function value(slug: string, code: string): number | null {
  return values.value[slug]?.get(code) ?? null
}
function rank(slug: string, code: string): number | null {
  const m = values.value[slug]
  const v = m?.get(code)
  if (!m || v === undefined) return null
  let higher = 0
  for (const x of m.values()) if (x > v) higher++
  return higher + 1
}
function verdictOf(slug: string, code: string) {
  const r = rank(slug, code)
  return r ? verdict(slug, r, total(slug)) : null
}
function total(slug: string) {
  return values.value[slug]?.size ?? 0
}
function position(slug: string, code: string): number | null {
  const m = values.value[slug]
  const v = m?.get(code)
  if (!m || v === undefined) return null
  const all = [...m.values()]
  const min = Math.min(...all)
  const max = Math.max(...all)
  if (max === min) return 50
  return ((v - min) / (max - min)) * 100
}

function score(items: { slug: string }[]) {
  let n = 0
  let wa = 0
  let wb = 0
  for (const { slug } of items) {
    const dir = betterOf(slug)
    const va = value(slug, props.a)
    const vb = value(slug, props.b)
    if (!dir || va === null || vb === null) continue
    n++
    if (va === vb) continue
    if (va > vb === (dir === 'high')) wa++
    else wb++
  }
  return { n, wa, wb }
}

function goodness(slug: string, code: string): number | null {
  const dir = betterOf(slug)
  const r = rank(slug, code)
  const t = total(slug)
  if (!dir || r === null || t < 2) return null
  const top = ((t - r) / (t - 1)) * 100
  return dir === 'high' ? top : 100 - top
}
const radarAxes = computed(() => {
  const out: { label: string; a: number; b: number }[] = []
  for (const g of COMPARE_GROUPS) {
    const as: number[] = []
    const bs: number[] = []
    for (const { slug } of g.items) {
      const ga = goodness(slug, props.a)
      const gb = goodness(slug, props.b)
      if (ga !== null && gb !== null) {
        as.push(ga)
        bs.push(gb)
      }
    }
    if (as.length) {
      const avg = (xs: number[]) => xs.reduce((x, y) => x + y, 0) / xs.length
      out.push({ label: g.title, a: avg(as), b: avg(bs) })
    }
  }
  return out
})

function go(a: string | null, b: string | null) {
  if (!a || !b) return
  void router.replace(`/compare/${a}/${b}`)
}
function swap() {
  go(props.b, props.a)
}

const unknown = computed(() => catalog.counties.length > 0 && (!nameA.value || !nameB.value))
</script>

<template>
  <div class="page">
    <div class="page-title">
      <h1>
        <span class="mi" aria-hidden="true">compare_arrows</span>
        縣市比較
      </h1>
      <span class="tools">
        <CountySelect
          :model-value="a"
          label="第一個縣市"
          no-national
          @update:model-value="(c) => go(c, b)"
        />
        <button type="button" class="swap" title="交換縣市" @click="swap">
          <span class="mi" aria-hidden="true">swap_horiz</span>
          <span class="visually-hidden">交換縣市</span>
        </button>
        <CountySelect
          :model-value="b"
          label="第二個縣市"
          no-national
          @update:model-value="(c) => go(a, c)"
        />
      </span>
    </div>

    <p v-if="unknown" class="notice">查無此縣市</p>
    <template v-else>
      <p class="hint">名次由高到低排。綠點表現較好，紅點需要注意。點指標名稱看完整圖表和來源。</p>
      <section v-if="radarAxes.length >= 3" class="group card overview">
        <h2>整體輪廓</h2>
        <p class="score">用各組分得出好壞的指標，換算成在各縣市中的位置。</p>
        <CompareRadar :axes="radarAxes" :name-a="nameA ?? ''" :name-b="nameB ?? ''" />
      </section>
      <section v-for="g in COMPARE_GROUPS" :key="g.title" class="group card">
        <h2>{{ g.title }}</h2>
        <p v-if="score(g.items).n >= 2" class="score">
          分得出好壞的 {{ score(g.items).n }} 項中，{{ nameA }}較好 {{ score(g.items).wa }} 項，{{
            nameB
          }}較好 {{ score(g.items).wb }} 項。
        </p>
        <table>
          <thead>
            <tr>
              <th scope="col">指標</th>
              <th scope="col" class="num county-a">{{ nameA }}</th>
              <th scope="col" class="num county-b">{{ nameB }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in g.items" :key="item.slug">
              <th scope="row">
                <RouterLink :to="`/components/${item.slug}`">{{ item.name }}</RouterLink>
                <span v-if="unit(item.slug)" class="unit">{{ unit(item.slug) }}</span>
                <span v-if="betterLabel(item.slug)" class="better">{{
                  betterLabel(item.slug)
                }}</span>
                <span class="track" aria-hidden="true">
                  <template v-if="values[item.slug]">
                    <span
                      v-if="position(item.slug, a) !== null"
                      class="dot dot-a"
                      :style="{ left: `${position(item.slug, a)}%` }"
                    ></span>
                    <span
                      v-if="position(item.slug, b) !== null"
                      class="dot dot-b"
                      :style="{ left: `${position(item.slug, b)}%` }"
                    ></span>
                  </template>
                </span>
              </th>
              <td v-for="code in [a, b]" :key="code" class="num">
                <span v-if="failed[item.slug]" class="muted">—</span>
                <template v-else-if="values[item.slug]">
                  <AnimatedNumber
                    class="value"
                    :value="value(item.slug, code)"
                    :decimals="decimals(item.slug)"
                  />
                  <span v-if="rank(item.slug, code)" :class="['rank', verdictOf(item.slug, code)]">
                    第 {{ rank(item.slug, code) }} 高 / {{ total(item.slug) }}
                    <span v-if="verdictOf(item.slug, code)" class="visually-hidden">{{
                      verdictOf(item.slug, code) === 'good' ? '，表現較好' : '，需要注意'
                    }}</span>
                  </span>
                  <span v-else class="rank">沒有資料</span>
                </template>
                <template v-else>
                  <span class="value placeholder"></span>
                  <span class="rank placeholder"></span>
                </template>
              </td>
            </tr>
          </tbody>
        </table>
      </section>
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
.hint {
  color: var(--text-muted);
  max-width: 40em;
}
.score {
  margin: -0.25rem 0 0.5rem;
  color: var(--text-secondary);
  font-size: var(--font-ms);
}
.hint {
  margin: 0 0 var(--font-m);
  font-size: var(--font-ms);
}
.swap {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 2.25rem;
  height: 2.25rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  cursor: pointer;
}
.group {
  padding: var(--font-ms) var(--font-m);
  margin-bottom: var(--font-m);
}
h2 {
  margin: 0 0 0.5rem;
  font-size: var(--font-m);
  font-weight: 700;
}
table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
}
thead th {
  padding: 0.4rem 0;
  border-bottom: 1px solid var(--border);
  font-size: var(--font-ms);
  font-weight: 700;
  text-align: left;
}
thead th.num {
  text-align: right;
}
.county-a::before,
.county-b::before {
  content: '';
  display: inline-block;
  width: 0.6em;
  height: 0.6em;
  margin-right: 0.35em;
  border-radius: 50%;
}
.county-a::before,
.dot-a {
  background: var(--accent);
}
.county-b::before,
.dot-b {
  background: var(--warning-text);
}
tbody tr + tr {
  border-top: 1px solid var(--border);
}
tbody th {
  padding: 0.6rem 0.75rem 0.6rem 0;
  font-weight: 400;
  text-align: left;
  vertical-align: top;
}
tbody th a {
  color: var(--text-primary);
}
.unit {
  margin-left: 0.4em;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.track {
  position: relative;
  display: block;
  height: 0.75rem;
  margin-top: 0.4rem;
  max-width: 16rem;
  background: linear-gradient(var(--border), var(--border)) center / 100% 2px no-repeat;
}
.dot {
  position: absolute;
  top: 50%;
  width: 0.7rem;
  height: 0.7rem;
  border: 2px solid var(--surface);
  border-radius: 50%;
  transform: translate(-50%, -50%);
}
td.num {
  width: 30%;
  padding: 0.6rem 0;
  text-align: right;
  vertical-align: top;
}
@media (min-width: 45em) {
  td.num {
    width: 9rem;
  }
  thead th.num {
    width: 9rem;
  }
}
.value {
  display: block;
  min-height: 1.5em;
  font-size: var(--font-m);
  font-variant-numeric: tabular-nums;
}
.better {
  margin-left: 0.4em;
  padding: 0 0.35em;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  color: var(--text-muted);
  font-size: var(--font-s);
  white-space: nowrap;
}
.rank.good::before,
.rank.bad::before {
  content: '';
  display: inline-block;
  width: 0.5em;
  height: 0.5em;
  margin-right: 0.3em;
  border-radius: 50%;
  vertical-align: middle;
}
.rank.good::before {
  background: #16a34a;
}
.rank.bad::before {
  background: #dc2626;
}
.rank {
  display: block;
  min-height: 1.4em;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.placeholder {
  width: 4rem;
  margin-left: auto;
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.value.placeholder {
  height: 1.5em;
  min-height: 0;
}
.rank.placeholder {
  width: 3rem;
  height: 1em;
  min-height: 0;
  margin-top: 0.2em;
  margin-bottom: 0.2em;
}
.muted {
  color: var(--text-muted);
}
</style>
