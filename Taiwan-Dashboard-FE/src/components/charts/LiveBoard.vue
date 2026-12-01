<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed } from 'vue'
import { formatNumber } from '../../lib/format'
import portraits from '../../data/portraits.json'
import AnimatedNumber from './AnimatedNumber.vue'
import RefLive from './RefLive.vue'
import TickNumber from './TickNumber.vue'
import VoteStamp from './VoteStamp.vue'

// 選舉夜開票看板。每筆標籤是「縣市代碼|縣市|號次|姓名|政黨|照片|當選|已送|應送」，值是得票數。
// 開票前一律中性色、依號次排列；開票後依得票排序，政黨色只當輔助，政黨名稱一定以文字呈現。
const props = defineProps<{ labels: string[]; values: (number | null)[]; label: string }>()

const PARTY_COLORS: Record<string, string> = {
  民主進步黨: '#1b9431',
  中國國民黨: '#1f3fae',
  台灣民眾黨: '#1f9e9e',
  親民黨: '#e8590c',
  時代力量: '#c99700',
}
const NEUTRAL = '#7a7d82'

type Portrait = { file: string }
const photos = portraits as Record<string, Portrait>
const base = import.meta.env.BASE_URL

type Cand = {
  no: number
  name: string
  party: string
  photo: string | null
  elected: boolean
  votes: number
  pct: number
  color: string
}
type County = {
  code: string
  name: string
  sent: number
  total: number
  cands: Cand[]
  votes: number
}

const counting = computed(() => props.values.some((v) => (v ?? 0) > 0))

function colorOf(party: string): string {
  if (!counting.value) return NEUTRAL
  return Object.entries(PARTY_COLORS).find(([k]) => party.includes(k))?.[1] ?? NEUTRAL
}

const counties = computed<County[]>(() => {
  const map = new Map<string, County>()
  props.labels.forEach((text, i) => {
    const [
      code = '',
      name = '',
      no = '0',
      cand = '',
      party = '',
      photo = '',
      mark = '',
      sent = '0',
      total = '0',
    ] = text.split('|')
    let c = map.get(code)
    if (!c) {
      c = { code, name, sent: +sent, total: +total, cands: [], votes: 0 }
      map.set(code, c)
    }
    const votes = props.values[i] ?? 0
    c.votes += votes
    c.cands.push({
      no: +no,
      name: cand,
      party,
      photo: photo.startsWith('/api/')
        ? photo
        : photos[cand]
          ? `${base}portraits/${photos[cand].file}`
          : null,
      elected: mark === '1',
      votes,
      pct: 0,
      color: colorOf(party),
    })
  })
  for (const c of map.values()) {
    for (const k of c.cands) k.pct = c.votes ? (k.votes / c.votes) * 100 : 0
    if (c.votes > 0) c.cands.sort((a, b) => b.votes - a.votes || a.no - b.no)
    else c.cands.sort((a, b) => a.no - b.no)
  }
  return [...map.values()]
})

const totals = computed(() => {
  let sent = 0
  let total = 0
  let done = 0
  const lead = new Map<string, { count: number; elected: number; color: string }>()
  for (const c of counties.value) {
    sent += c.sent
    total += c.total
    if (c.total > 0 && c.sent >= c.total) done++
    const top = c.cands[0]
    if (c.votes > 0 && top) {
      const key = top.party
      const v = lead.get(key) ?? { count: 0, elected: 0, color: top.color }
      v.count++
      if (top.elected) v.elected++
      lead.set(key, v)
    }
  }
  const parties = [...lead.entries()]
    .map(([party, v]) => ({ party, ...v }))
    .sort((a, b) => b.count - a.count)
  return { sent, total, done, pct: total ? (sent / total) * 100 : 0, parties }
})

function status(c: County): string {
  if (c.votes === 0 && c.sent === 0) return c.total > 0 ? '等待回報' : '尚未開票'
  if (c.total > 0 && c.sent >= c.total) return '開票完成'
  return `開票 ${formatNumber(c.total ? (c.sent / c.total) * 100 : 0, 1)}%`
}
</script>

<template>
  <div class="board">
    <section class="summary" aria-label="全國開票概況">
      <div class="stat">
        <span class="k">投開票所回報</span>
        <strong class="big"
          ><AnimatedNumber :value="totals.pct" :decimals="1" /><small>%</small></strong
        >
        <span class="bar" aria-hidden="true"><i :style="{ width: `${totals.pct}%` }"></i></span>
        <span class="sub"
          ><TickNumber :value="totals.sent" /> / {{ formatNumber(totals.total) }} 所</span
        >
      </div>
      <div class="stat">
        <span class="k">開票完成</span>
        <strong class="big"
          >{{ totals.done }}<small> / {{ counties.length }} 縣市</small></strong
        >
      </div>
      <div class="stat wide">
        <span class="k">各政黨領先縣市</span>
        <template v-if="totals.parties.length">
          <span class="stack" aria-hidden="true">
            <i
              v-for="p in totals.parties"
              :key="p.party"
              :style="{ flex: p.count, background: p.color }"
            ></i>
          </span>
          <ul class="legend">
            <li v-for="p in totals.parties" :key="p.party">
              <i aria-hidden="true" :style="{ background: p.color }"></i>{{ p.party }}
              <strong><AnimatedNumber :value="p.count" :decimals="0" /></strong
              ><span v-if="p.elected" class="won">（當選 {{ p.elected }}）</span>
            </li>
          </ul>
        </template>
        <span v-else class="sub">{{
          totals.total > 0
            ? '各投開票所正在計票，中選會還沒有回報。每分鐘更新'
            : '投票截止後開始開票，每分鐘更新'
        }}</span>
      </div>
    </section>

    <RefLive />
    <ol class="grid" :aria-label="label">
      <li v-for="c in counties" :key="c.code">
        <article
          class="county"
          :class="{ decided: c.cands[0]?.elected }"
          :style="{ '--lead': c.votes > 0 ? c.cands[0]?.color : NEUTRAL }"
          :aria-labelledby="`lb-${c.code}`"
        >
          <header>
            <h3 :id="`lb-${c.code}`">{{ c.name }}</h3>
            <span class="status" :class="{ done: status(c) === '開票完成' }"
              ><template v-if="status(c).startsWith('開票 ')"
                >開票
                <AnimatedNumber
                  :value="c.total ? (c.sent / c.total) * 100 : 0"
                  :decimals="1"
                />%</template
              ><template v-else>{{ status(c) }}</template></span
            >
          </header>
          <span class="bar thin" aria-hidden="true"
            ><i :style="{ width: `${c.total ? (c.sent / c.total) * 100 : 0}%` }"></i
          ></span>

          <template v-if="c.votes > 0">
            <div
              v-for="(k, i) in c.cands.slice(0, 2)"
              :key="k.no"
              class="cand"
              :class="{ lead: i === 0 }"
            >
              <img
                v-if="k.photo"
                :src="k.photo"
                alt=""
                width="52"
                height="52"
                loading="lazy"
                decoding="async"
              />
              <span v-else class="initial" aria-hidden="true" :style="{ borderColor: k.color }">{{
                k.name.slice(0, 1)
              }}</span>
              <div class="who">
                <strong class="name"
                  >{{ k.name }}<span v-if="k.elected" class="badge"><VoteStamp />當選</span></strong
                >
                <span class="party"
                  ><i aria-hidden="true" :style="{ background: k.color }"></i>{{ k.party }}</span
                >
              </div>
              <div class="num">
                <strong class="pct"><AnimatedNumber :value="k.pct" :decimals="2" />%</strong>
                <span class="votes"><TickNumber :value="k.votes" /> 票</span>
              </div>
            </div>
            <span class="split" aria-hidden="true">
              <i
                v-for="k in c.cands"
                :key="k.no"
                :style="{ width: `${k.pct}%`, background: k.color }"
              ></i>
            </span>
            <details v-if="c.cands.length > 2">
              <summary>其他 {{ c.cands.length - 2 }} 位候選人</summary>
              <ul class="rest">
                <li v-for="k in c.cands.slice(2)" :key="k.no">
                  <span>{{ k.no }}號 {{ k.name }}（{{ k.party }}）</span>
                  <span
                    ><TickNumber :value="k.votes" /> 票・<AnimatedNumber
                      :value="k.pct"
                      :decimals="2"
                    />%</span
                  >
                </li>
              </ul>
            </details>
          </template>
          <ul v-else class="roster">
            <li v-for="k in c.cands" :key="k.no">
              <span class="no">{{ k.no }}</span
              >{{ k.name }}<small>{{ k.party }}</small>
            </li>
          </ul>
        </article>
      </li>
    </ol>
    <p class="note">資料來源：中央選舉委員會，經本站整理，每分鐘更新。最終結果以中選會公告為準。</p>
  </div>
</template>

<style scoped>
.board {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}
.summary {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
  gap: 0.75rem;
}
.stat {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  padding: 0.85rem 1rem;
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.stat.wide {
  grid-column: span 2;
}
.k {
  color: var(--text-secondary);
  font-size: var(--font-s);
  font-weight: 700;
}
.big {
  font-size: 2rem;
  line-height: 1.1;
  font-variant-numeric: tabular-nums;
}
.big small {
  font-size: 1rem;
  font-weight: 500;
}
.sub {
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.bar {
  display: block;
  height: 8px;
  overflow: hidden;
  border-radius: 4px;
  background: var(--border);
}
.bar.thin {
  height: 4px;
}
.bar i {
  display: block;
  height: 100%;
  background: var(--accent);
  transition: width 0.8s ease-out;
}
.stack {
  display: flex;
  gap: 2px;
  height: 14px;
  overflow: hidden;
  border-radius: 4px;
}
.stack i {
  transition: flex 0.8s ease-out;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 1rem;
  margin: 0;
  padding: 0;
  list-style: none;
  font-size: var(--font-s);
}
.legend i,
.party i {
  display: inline-block;
  width: 0.7em;
  height: 0.7em;
  margin-right: 0.3em;
  border-radius: 2px;
  vertical-align: baseline;
}
.legend strong {
  margin-left: 0.3em;
  font-size: 1rem;
}
.won {
  color: var(--text-secondary);
}
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 19rem), 1fr));
  gap: 0.75rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.county {
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
  height: 100%;
  padding: 0.85rem 1rem 1rem;
  border: 1px solid var(--border);
  border-top: 4px solid var(--lead);
  border-radius: var(--radius);
  background: var(--surface);
  transition: border-color 0.6s;
}
.county.decided {
  box-shadow: inset 0 0 0 1px var(--lead);
}
.county header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.5rem;
}
.county h3 {
  margin: 0;
  font-size: 1.15rem;
}
.status {
  color: var(--text-secondary);
  font-size: var(--font-s);
  font-variant-numeric: tabular-nums;
}
.status.done {
  color: var(--text-primary);
  font-weight: 700;
}
.cand {
  display: grid;
  grid-template-columns: auto 1fr auto;
  align-items: center;
  gap: 0.6rem;
}
.cand:not(.lead) {
  opacity: 0.85;
}
.cand img,
.initial {
  width: 52px;
  height: 52px;
  border-radius: 50%;
  object-fit: cover;
  background: var(--surface-muted);
}
.cand:not(.lead) img,
.cand:not(.lead) .initial {
  width: 40px;
  height: 40px;
  margin: 0 6px;
}
.initial {
  display: grid;
  place-items: center;
  border: 3px solid;
  font-weight: 700;
}
.who {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.name {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.35rem;
  font-size: 1.05rem;
}
.party {
  overflow: hidden;
  color: var(--text-secondary);
  font-size: var(--font-s);
  text-overflow: ellipsis;
  white-space: nowrap;
}
.badge {
  display: inline-flex;
  align-items: center;
  gap: 0.2rem;
  color: var(--danger-text);
  font-size: var(--font-s);
  font-weight: 800;
  letter-spacing: 0.05em;
}
.num {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  font-variant-numeric: tabular-nums;
}
.lead .pct {
  font-size: 1.5rem;
}
.votes {
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.split {
  display: flex;
  height: 10px;
  overflow: hidden;
  border-radius: 5px;
  background: var(--border);
}
.split i {
  transition: width 0.8s ease-out;
}
.split i + i {
  border-left: 1px solid var(--surface);
}
details summary {
  cursor: pointer;
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.rest {
  margin: 0.4rem 0 0;
  padding: 0;
  list-style: none;
  font-size: var(--font-s);
}
.rest li {
  display: flex;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.2rem 0;
  border-top: 1px solid var(--border);
}
.roster {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.roster li {
  display: flex;
  align-items: baseline;
  gap: 0.45rem;
}
.roster small {
  color: var(--text-secondary);
}
.no {
  display: inline-grid;
  place-items: center;
  width: 1.5rem;
  height: 1.5rem;
  border-radius: 50%;
  background: var(--surface-muted);
  font-size: var(--font-s);
  font-weight: 700;
}
.note {
  margin: 0;
  color: var(--text-secondary);
  font-size: var(--font-s);
}
@media (max-width: 40em) {
  .stat.wide {
    grid-column: auto;
  }
}
@media (prefers-reduced-motion: reduce) {
  .bar i,
  .stack i,
  .split i,
  .county {
    transition: none;
  }
}
</style>
