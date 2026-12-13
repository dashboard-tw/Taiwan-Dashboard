<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed } from 'vue'
import { COUNTRIES, GROUPS, ORBITS, displayName, type Meta } from '../../lib/satellites'
import {
  PICKS,
  PRESETS,
  compass,
  isDefault,
  num,
  presetFilters,
  type ColorBy,
  type Filters,
  type PresetId,
} from '../../lib/satView'

type Tab = 'explore' | 'filter' | 'overhead'

const props = defineProps<{
  tab: Tab
  meta: Meta | null
  counts: { orbit: number[]; country: number[]; group: number[]; taiwan: number } | null
  filters: Filters
  colorBy: ColorBy
  shown: number
  overhead: { i: number; el: number; az: number }[] | null
  selected: number | null
}>()
const emit = defineEmits<{
  pick: [i: number]
  pickNorad: [norad: number]
  filters: [f: Filters]
  colorBy: [c: ColorBy]
  close: []
}>()

const COLOR_MODES: { v: ColorBy; t: string }[] = [
  { v: 'orbit', t: '軌道' },
  { v: 'country', t: '國家' },
  { v: 'group', t: '星座' },
]

const total = computed(() => props.meta?.names.length ?? 0)

const orbitBars = computed(() => {
  const c = props.counts
  if (!c) return []
  const max = Math.max(...c.orbit, 1)
  return ORBITS.map((o) => ({ ...o, n: c.orbit[o.id]!, w: (c.orbit[o.id]! / max) * 100 }))
})

const groupBars = computed(() => {
  const c = props.counts
  if (!c) return []
  const rows = GROUPS.filter((g) => g.id !== 10).map((g) => ({ ...g, n: c.group[g.id]! }))
  rows.sort((a, b) => b.n - a.n)
  const top = rows.slice(0, 6)
  const max = Math.max(...top.map((r) => r.n), 1)
  return top.map((r) => ({ ...r, w: (r.n / max) * 100 }))
})

const activePreset = computed<PresetId | null>(() => {
  const f = props.filters
  if (f.onlyOverhead) return null
  for (const p of PRESETS) {
    const g = presetFilters(p.id)
    if (
      g.onlyTaiwan === f.onlyTaiwan &&
      g.orbits.every((v, k) => v === f.orbits[k]) &&
      g.countries.every((v, k) => v === f.countries[k]) &&
      g.groups.every((v, k) => v === f.groups[k])
    )
      return p.id
  }
  return null
})

function preset(id: PresetId) {
  emit('filters', { ...presetFilters(id), onlyOverhead: props.filters.onlyOverhead })
}

function toggle(kind: 'orbits' | 'countries' | 'groups', k: number) {
  const arr = [...props.filters[kind]]
  arr[k] = !arr[k]
  emit('filters', { ...props.filters, [kind]: arr, onlyTaiwan: false })
}

function only(kind: 'orbits' | 'countries' | 'groups', k: number) {
  const arr = props.filters[kind].map((_, j) => j === k)
  emit('filters', { ...props.filters, [kind]: arr, onlyTaiwan: false })
}

function setFlag(key: 'onlyTaiwan' | 'onlyOverhead', v: boolean) {
  emit('filters', { ...props.filters, [key]: v })
}

const overheadRows = computed(() => {
  const m = props.meta
  if (!m || !props.overhead) return []
  return props.overhead.slice(0, 60).map((o) => ({
    i: o.i,
    name: displayName(m.names[o.i]!),
    orbit: ORBITS[m.orbit[o.i]!]!.label,
    color: ORBITS[m.orbit[o.i]!]!.color,
    el: o.el,
    dir: compass(o.az),
  }))
})

const TITLES: Record<Tab, string> = { explore: '探索', filter: '篩選與著色', overhead: '臺灣上空' }
</script>

<template>
  <section class="panel" :aria-labelledby="`sat-panel-${tab}`">
    <header>
      <h2 :id="`sat-panel-${tab}`">{{ TITLES[tab] }}</h2>
      <button type="button" class="close" aria-label="收起面板" @click="emit('close')">
        <span class="mi" aria-hidden="true">close</span>
      </button>
    </header>

    <div class="body">
      <template v-if="tab === 'explore'">
        <div class="hero" aria-live="off">
          <p>
            <strong>{{ num(total) }}</strong>
            <span>顆運作中的衛星</span>
          </p>
          <p class="sub">
            畫面上 {{ num(shown) }} 顆<template v-if="counts"
              >，臺灣的衛星 {{ counts.taiwan }} 顆</template
            >
          </p>
        </div>

        <h3>快速前往</h3>
        <ul class="picks">
          <li v-for="p in PICKS" :key="p.norad">
            <button
              type="button"
              :aria-current="
                selected !== null && meta?.norad[selected] === p.norad ? 'true' : undefined
              "
              @click="emit('pickNorad', p.norad)"
            >
              <span class="mi" aria-hidden="true">{{ p.icon }}</span>
              <span class="txt">
                <strong>{{ p.label }}</strong>
                <span>{{ p.note }}</span>
              </span>
              <span class="mi go" aria-hidden="true">chevron_right</span>
            </button>
          </li>
        </ul>

        <h3>軌道高度</h3>
        <ul class="bars">
          <li v-for="b in orbitBars" :key="b.id">
            <span class="lbl">{{ b.label }}</span>
            <span class="bar"><i :style="{ width: b.w + '%', background: b.color }"></i></span>
            <span class="val">{{ num(b.n) }}</span>
          </li>
        </ul>

        <h3>最大的星座</h3>
        <ul class="bars">
          <li v-for="b in groupBars" :key="b.id">
            <span class="lbl">{{ b.label }}</span>
            <span class="bar"><i :style="{ width: b.w + '%', background: b.color }"></i></span>
            <span class="val">{{ num(b.n) }}</span>
          </li>
        </ul>
      </template>

      <template v-else-if="tab === 'filter'">
        <div class="presets" role="group" aria-label="常用篩選">
          <button
            v-for="p in PRESETS"
            :key="p.id"
            type="button"
            :aria-pressed="activePreset === p.id"
            @click="preset(p.id)"
          >
            {{ p.label }}
          </button>
        </div>

        <fieldset class="seg">
          <legend>著色方式</legend>
          <label v-for="o in COLOR_MODES" :key="o.v">
            <input
              type="radio"
              name="sat-color"
              :value="o.v"
              :checked="colorBy === o.v"
              @change="emit('colorBy', o.v)"
            />{{ o.t }}
          </label>
        </fieldset>

        <fieldset class="group">
          <legend>軌道</legend>
          <div class="chips">
            <label
              v-for="o in ORBITS"
              :key="o.id"
              class="chip"
              @dblclick.prevent="only('orbits', o.id)"
            >
              <input
                type="checkbox"
                :checked="filters.orbits[o.id]"
                :disabled="filters.onlyTaiwan"
                @change="toggle('orbits', o.id)"
              />
              <i :style="{ background: colorBy === 'orbit' ? o.color : '#475569' }"></i>
              {{ o.label }}<span class="n">{{ counts ? num(counts.orbit[o.id]!) : '' }}</span>
            </label>
          </div>
        </fieldset>

        <fieldset class="group">
          <legend>國家</legend>
          <div class="chips">
            <label
              v-for="c in COUNTRIES"
              :key="c.id"
              class="chip"
              @dblclick.prevent="only('countries', c.id)"
            >
              <input
                type="checkbox"
                :checked="filters.countries[c.id]"
                :disabled="filters.onlyTaiwan"
                @change="toggle('countries', c.id)"
              />
              <i :style="{ background: colorBy === 'country' ? c.color : '#475569' }"></i>
              {{ c.label }}<span class="n">{{ counts ? num(counts.country[c.id]!) : '' }}</span>
            </label>
          </div>
        </fieldset>

        <fieldset class="group">
          <legend>星座</legend>
          <div class="chips">
            <label
              v-for="g in GROUPS"
              :key="g.id"
              class="chip"
              @dblclick.prevent="only('groups', g.id)"
            >
              <input
                type="checkbox"
                :checked="filters.groups[g.id]"
                :disabled="filters.onlyTaiwan"
                @change="toggle('groups', g.id)"
              />
              <i :style="{ background: colorBy === 'group' ? g.color : '#475569' }"></i>
              {{ g.label }}<span class="n">{{ counts ? num(counts.group[g.id]!) : '' }}</span>
            </label>
          </div>
        </fieldset>

        <label class="switch">
          <input
            type="checkbox"
            role="switch"
            :checked="filters.onlyTaiwan"
            @change="setFlag('onlyTaiwan', ($event.target as HTMLInputElement).checked)"
          />
          <span class="knob" aria-hidden="true"></span>
          只看臺灣的衛星
        </label>
        <p class="hint">按兩下標籤可以只看這一類。</p>
        <button
          v-if="!isDefault(filters)"
          type="button"
          class="reset"
          @click="emit('filters', presetFilters('all'))"
        >
          <span class="mi" aria-hidden="true">restart_alt</span>清除篩選
        </button>
      </template>

      <template v-else>
        <label class="switch">
          <input
            type="checkbox"
            role="switch"
            :checked="filters.onlyOverhead"
            @change="setFlag('onlyOverhead', ($event.target as HTMLInputElement).checked)"
          />
          <span class="knob" aria-hidden="true"></span>
          地球上只顯示這些衛星
        </label>
        <p class="hint">
          仰角 10 度以上，每 5 秒更新。<template v-if="overhead"
            >目前 {{ num(overhead.length) }} 顆。</template
          >
        </p>
        <p v-if="!overhead" class="hint">計算中</p>
        <ul v-else class="over" aria-live="off">
          <li v-for="r in overheadRows" :key="r.i">
            <button
              type="button"
              :aria-current="selected === r.i ? 'true' : undefined"
              @click="emit('pick', r.i)"
            >
              <i :style="{ background: r.color }" aria-hidden="true"></i>
              <span class="txt">
                <strong>{{ r.name }}</strong>
                <span>{{ r.orbit }}</span>
              </span>
              <span class="el">
                <strong>{{ r.el }}°</strong>
                <span>{{ r.dir }}</span>
              </span>
            </button>
          </li>
        </ul>
        <p v-if="overhead && overhead.length > 60" class="hint">只列出仰角最高的 60 顆。</p>
      </template>
    </div>
  </section>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  min-height: 0;
  max-height: 100%;
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.9rem 1rem 0.4rem;
}
h2 {
  margin: 0;
  color: #f1f5f9;
  font-size: 1rem;
  font-weight: 600;
}
.close {
  padding: 0.2rem;
  border: 0;
  border-radius: 0.5rem;
  background: transparent;
  color: #94a3b8;
  cursor: pointer;
}
.close:hover {
  background: rgba(148, 163, 184, 0.12);
  color: #f1f5f9;
}
.body {
  min-height: 0;
  padding: 0.2rem 1rem 1rem;
  overflow-y: auto;
  scrollbar-width: thin;
  scrollbar-color: rgba(148, 163, 184, 0.3) transparent;
}
h3 {
  margin: 1.1rem 0 0.45rem;
  color: #64748b;
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.hero p {
  display: flex;
  align-items: baseline;
  gap: 0.45rem;
  margin: 0;
}
.hero strong {
  background: linear-gradient(135deg, #e0f2fe, #67e8f9);
  background-clip: text;
  color: transparent;
  font-size: 2.25rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.01em;
}
.hero span {
  color: #cbd5e1;
  font-size: 0.875rem;
}
.hero .sub {
  color: #64748b;
  font-size: 0.8125rem;
}
.picks,
.over {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.picks button,
.over button {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  width: 100%;
  padding: 0.5rem 0.6rem;
  border: 1px solid rgba(148, 163, 184, 0.1);
  border-radius: 0.7rem;
  background: rgba(15, 23, 42, 0.5);
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition:
    border-color 0.15s,
    background 0.15s;
}
.picks button:hover,
.over button:hover {
  border-color: rgba(34, 211, 238, 0.35);
  background: rgba(34, 211, 238, 0.06);
}
.picks button[aria-current='true'],
.over button[aria-current='true'] {
  border-color: rgba(34, 211, 238, 0.6);
  background: rgba(34, 211, 238, 0.1);
}
.picks .mi {
  display: grid;
  place-items: center;
  width: 2rem;
  height: 2rem;
  border-radius: 0.55rem;
  background: rgba(34, 211, 238, 0.1);
  color: #67e8f9;
  font-size: 1.15rem;
}
.picks .go {
  width: auto;
  height: auto;
  background: none;
  color: #475569;
}
.txt {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
}
.txt strong {
  overflow: hidden;
  color: #f1f5f9;
  font-size: 0.875rem;
  font-weight: 500;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.txt span {
  color: #64748b;
  font-size: 0.75rem;
}
.bars {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  margin: 0;
  padding: 0;
  list-style: none;
  font-size: 0.8125rem;
}
.bars li {
  display: grid;
  grid-template-columns: 5.5em 1fr 3.5em;
  align-items: center;
  gap: 0.5rem;
}
.lbl {
  color: #cbd5e1;
}
.bar {
  height: 0.45rem;
  overflow: hidden;
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.1);
}
.bar i {
  display: block;
  height: 100%;
  border-radius: 999px;
}
.val {
  color: #94a3b8;
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.presets {
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem;
}
.presets button {
  padding: 0.3rem 0.7rem;
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 999px;
  background: transparent;
  color: #cbd5e1;
  font: inherit;
  font-size: 0.8125rem;
  cursor: pointer;
}
.presets button[aria-pressed='true'] {
  border-color: transparent;
  background: #e0f2fe;
  color: #0c1a2a;
  font-weight: 600;
}
fieldset {
  margin: 1rem 0 0;
  padding: 0;
  border: 0;
}
legend {
  margin-bottom: 0.45rem;
  padding: 0;
  color: #64748b;
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.seg {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 0.2rem;
}
.seg legend {
  grid-column: 1 / -1;
}
.seg label {
  position: relative;
  padding: 0.35rem 0;
  border-radius: 0.5rem;
  background: rgba(148, 163, 184, 0.08);
  color: #cbd5e1;
  font-size: 0.8125rem;
  text-align: center;
  cursor: pointer;
}
.seg label:has(input:checked) {
  background: rgba(34, 211, 238, 0.2);
  color: #ecfeff;
  font-weight: 600;
}
.seg label:focus-within,
.chip:focus-within,
.switch:focus-within {
  outline: 2px solid #67e8f9;
  outline-offset: 1px;
}
.seg input,
.chip input,
.switch input {
  position: absolute;
  opacity: 0;
  pointer-events: none;
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem;
}
.chip {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.2rem 0.55rem;
  border: 1px solid rgba(148, 163, 184, 0.16);
  border-radius: 0.5rem;
  color: #64748b;
  font-size: 0.8125rem;
  cursor: pointer;
  user-select: none;
}
.chip:has(input:checked) {
  border-color: rgba(148, 163, 184, 0.32);
  background: rgba(148, 163, 184, 0.08);
  color: #e2e8f0;
}
.chip:has(input:disabled) {
  opacity: 0.4;
}
.chip i,
.over i {
  flex-shrink: 0;
  width: 0.55rem;
  height: 0.55rem;
  border-radius: 50%;
}
.chip:not(:has(input:checked)) i {
  opacity: 0.35;
}
.n {
  color: #64748b;
  font-size: 0.6875rem;
  font-variant-numeric: tabular-nums;
}
.switch {
  position: relative;
  display: flex;
  align-items: center;
  gap: 0.6rem;
  margin-top: 1rem;
  color: #e2e8f0;
  font-size: 0.875rem;
  cursor: pointer;
}
.knob {
  position: relative;
  flex-shrink: 0;
  width: 2.2rem;
  height: 1.25rem;
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.3);
  transition: background 0.15s;
}
.knob::after {
  content: '';
  position: absolute;
  top: 0.15rem;
  left: 0.15rem;
  width: 0.95rem;
  height: 0.95rem;
  border-radius: 50%;
  background: #f8fafc;
  transition: transform 0.15s;
}
.switch input:checked + .knob {
  background: #06b6d4;
}
.switch input:checked + .knob::after {
  transform: translateX(0.95rem);
}
.hint {
  margin: 0.5rem 0 0;
  color: #64748b;
  font-size: 0.75rem;
}
.reset {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  margin-top: 0.8rem;
  padding: 0.35rem 0.7rem;
  border: 1px solid rgba(148, 163, 184, 0.25);
  border-radius: 0.6rem;
  background: transparent;
  color: #e2e8f0;
  font: inherit;
  font-size: 0.8125rem;
  cursor: pointer;
}
.reset .mi {
  font-size: 1rem;
}
.over {
  margin-top: 0.75rem;
}
.el {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  line-height: 1.2;
}
.el strong {
  color: #f1f5f9;
  font-size: 0.9375rem;
  font-variant-numeric: tabular-nums;
}
.el span {
  color: #64748b;
  font-size: 0.75rem;
}
</style>
