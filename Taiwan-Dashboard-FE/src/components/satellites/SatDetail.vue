<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  GROUPS,
  ORBITS,
  TAIWAN_OWNER,
  displayName,
  orbitShape,
  ownerName,
  siteName,
  type Meta,
  type Pass,
  type SatState,
} from '../../lib/satellites'
import { compass, fmt, num } from '../../lib/satView'

const props = defineProps<{
  meta: Meta
  index: number
  state: SatState | null
  passes: Pass[] | null
  following: boolean
  showTrack: boolean
  accent: string
  now: number
}>()
const emit = defineEmits<{ close: []; follow: []; track: []; copy: [] }>()

const copied = ref(false)

const sat = computed(() => {
  const m = props.meta
  const i = props.index
  const raw = m.names[i]!
  const shape = orbitShape(m.mm[i]!, m.ecc[i]!)
  return {
    raw,
    name: displayName(raw),
    norad: m.norad[i]!,
    orbit: ORBITS[m.orbit[i]!]!.label,
    group: GROUPS[m.group[i]!]!.label,
    taiwan: m.owners[i] === TAIWAN_OWNER,
    owner: ownerName(m.owners[i]!),
    launch: m.launch[i] || '',
    site: siteName(m.site[i]!),
    inc: m.inc[i]!,
    perDay: m.mm[i]!,
    ...shape,
  }
})

const years = computed(() => {
  const l = sat.value.launch
  if (!l) return ''
  const y = (props.now - Date.parse(l)) / (365.25 * 86400_000)
  return y >= 1 ? `${Math.floor(y)} 年` : `${Math.max(1, Math.floor(y * 12))} 個月`
})

const view = computed(() => {
  const s = props.state
  if (!s) return null
  return {
    up: s.elevation >= 0,
    text: s.elevation >= 0 ? `仰角 ${num(s.elevation)} 度，${compass(s.azimuth)}方` : '在地平線下',
  }
})

const lat = (v: number) => `${num(Math.abs(v), 2)}°${v >= 0 ? 'N' : 'S'}`
const lon = (v: number) => `${num(Math.abs(v), 2)}°${v >= 0 ? 'E' : 'W'}`

const passView = computed(() =>
  (props.passes ?? []).slice(0, 5).map((p) => ({
    key: p.start,
    day: fmt(p.start, { month: 'numeric', day: 'numeric', weekday: 'short' }),
    time: fmt(p.start, { hour: '2-digit', minute: '2-digit' }),
    mins: Math.max(1, Math.round((p.end - p.start) / 60_000)),
    max: p.maxElevation,
    visible: p.visible,
  })),
)

function copy() {
  emit('copy')
  copied.value = true
  setTimeout(() => (copied.value = false), 1600)
}
</script>

<template>
  <section class="detail" aria-labelledby="sat-detail-title">
    <header :style="{ '--accent': accent }">
      <span class="dot" aria-hidden="true"></span>
      <div class="titles">
        <h2 id="sat-detail-title">{{ sat.name }}</h2>
        <p>
          <span v-if="sat.name !== sat.raw">{{ sat.raw }}</span>
          <span>編號 {{ sat.norad }}</span>
        </p>
      </div>
      <button type="button" class="close" aria-label="關閉" @click="emit('close')">
        <span class="mi" aria-hidden="true">close</span>
      </button>
    </header>
    <ul class="chips" aria-label="分類">
      <li>{{ sat.orbit }}</li>
      <li v-if="sat.group !== '其他'">{{ sat.group }}</li>
      <li>{{ sat.owner }}</li>
      <li v-if="sat.taiwan" class="tw">臺灣的衛星</li>
    </ul>

    <div class="actions">
      <button type="button" :aria-pressed="following" class="primary" @click="emit('follow')">
        <span class="mi" aria-hidden="true">{{ following ? 'zoom_out_map' : '3d_rotation' }}</span>
        {{ following ? '回到地球' : '近看 3D 模型' }}
      </button>
      <button type="button" :aria-pressed="showTrack" @click="emit('track')">
        <span class="mi" aria-hidden="true">route</span>地面軌跡
      </button>
      <button type="button" @click="copy">
        <span class="mi" aria-hidden="true">{{ copied ? 'check' : 'link' }}</span>
        {{ copied ? '已複製' : '複製連結' }}
      </button>
    </div>

    <div class="scroll">
      <div class="live" aria-live="off">
        <div>
          <span class="k">高度</span>
          <strong>{{ state ? num(state.alt) : '—' }}</strong
          ><span class="u">公里</span>
        </div>
        <div>
          <span class="k">速度</span>
          <strong>{{ state ? num(state.speed, 2) : '—' }}</strong
          ><span class="u">公里/秒</span>
        </div>
        <div>
          <span class="k">位置</span>
          <strong class="sm">{{ state ? `${lat(state.lat)} ${lon(state.lon)}` : '—' }}</strong>
        </div>
        <div>
          <span class="k">日照</span>
          <strong class="sm">
            <span
              class="mi"
              aria-hidden="true"
              :style="{ color: state?.sunlit ? '#fbbf24' : '#64748b' }"
              >{{ state?.sunlit ? 'light_mode' : 'dark_mode' }}</span
            >{{ state ? (state.sunlit ? '照得到太陽' : '在地球陰影裡') : '—' }}
          </strong>
        </div>
      </div>

      <div v-if="view" :class="['sky', { up: view.up }]">
        <span class="mi" aria-hidden="true">{{ view.up ? 'visibility' : 'visibility_off' }}</span>
        <span>從臺灣看：{{ view.text }}</span>
      </div>

      <h3>軌道</h3>
      <dl>
        <dt>近地點</dt>
        <dd>{{ num(sat.perigee) }} 公里</dd>
        <dt>遠地點</dt>
        <dd>{{ num(sat.apogee) }} 公里</dd>
        <dt>傾角</dt>
        <dd>{{ num(sat.inc, 1) }} 度</dd>
        <dt>繞地球一圈</dt>
        <dd>
          {{ sat.period >= 120 ? `${num(sat.period / 60, 1)} 小時` : `${num(sat.period, 1)} 分鐘` }}
        </dd>
        <dt>每天繞行</dt>
        <dd>{{ num(sat.perDay, 2) }} 圈</dd>
      </dl>

      <h3>發射</h3>
      <dl>
        <dt>日期</dt>
        <dd>{{ sat.launch || '未知' }}</dd>
        <dt>地點</dt>
        <dd>{{ sat.site }}</dd>
        <template v-if="years">
          <dt>在太空</dt>
          <dd>{{ years }}</dd>
        </template>
      </dl>

      <h3>接下來經過臺灣</h3>
      <p v-if="passes === null" class="muted">計算中</p>
      <p v-else-if="!passes.length && view?.up" class="muted">一直在臺灣上空</p>
      <p v-else-if="!passes.length" class="muted">三天內不會經過</p>
      <ol v-else class="passes">
        <li v-for="p in passView" :key="p.key">
          <span class="when">
            <strong>{{ p.time }}</strong
            ><span>{{ p.day }}</span>
          </span>
          <span class="meta">最高 {{ p.max }} 度・{{ p.mins }} 分鐘</span>
          <span v-if="p.visible" class="eye">肉眼可見</span>
        </li>
      </ol>
    </div>
  </section>
</template>

<style scoped>
.detail {
  display: flex;
  flex-direction: column;
  min-height: 0;
  max-height: 100%;
}
header {
  display: flex;
  align-items: flex-start;
  gap: 0.7rem;
  padding: 1rem 1rem 0.5rem;
}
.dot {
  flex-shrink: 0;
  width: 0.75rem;
  height: 0.75rem;
  margin-top: 0.45rem;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 0.8rem var(--accent);
}
.titles {
  flex: 1;
  min-width: 0;
}
h2 {
  margin: 0;
  color: #f8fafc;
  font-size: 1.25rem;
  font-weight: 650;
  line-height: 1.3;
}
.titles p {
  display: flex;
  flex-wrap: wrap;
  gap: 0 0.7rem;
  margin: 0.15rem 0 0;
  color: #64748b;
  font-size: 0.8125rem;
}
.close {
  padding: 0.25rem;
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
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  margin: 0;
  padding: 0 1rem 0.75rem;
  list-style: none;
}
.chips li {
  padding: 0.1rem 0.55rem;
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 999px;
  color: #cbd5e1;
  font-size: 0.75rem;
}
.chips .tw {
  border-color: rgba(250, 204, 21, 0.45);
  color: #fde047;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  padding: 0 1rem 0.85rem;
}
.actions button {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  padding: 0.4rem 0.7rem;
  border: 1px solid rgba(148, 163, 184, 0.22);
  border-radius: 0.6rem;
  background: rgba(148, 163, 184, 0.06);
  color: #e2e8f0;
  font: inherit;
  font-size: 0.8125rem;
  cursor: pointer;
}
.actions button:hover {
  border-color: rgba(148, 163, 184, 0.4);
}
.actions button[aria-pressed='true'] {
  border-color: rgba(34, 211, 238, 0.5);
  background: rgba(34, 211, 238, 0.12);
  color: #a5f3fc;
}
.actions .primary {
  border-color: transparent;
  background: linear-gradient(135deg, #22d3ee, #0891b2);
  color: #021018;
  font-weight: 600;
}
.actions .primary[aria-pressed='true'] {
  background: linear-gradient(135deg, #22d3ee, #0891b2);
  color: #021018;
}
.actions .mi {
  font-size: 1.05rem;
}
.scroll {
  min-height: 0;
  padding: 0 1rem 1rem;
  overflow-y: auto;
  scrollbar-width: thin;
  scrollbar-color: rgba(148, 163, 184, 0.3) transparent;
}
.live {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.45rem;
}
.live > div {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0 0.25rem;
  padding: 0.55rem 0.65rem;
  border: 1px solid rgba(148, 163, 184, 0.1);
  border-radius: 0.7rem;
  background: rgba(15, 23, 42, 0.6);
}
.k {
  width: 100%;
  color: #64748b;
  font-size: 0.75rem;
}
.live strong {
  color: #f8fafc;
  font-size: 1.25rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.live strong.sm {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  font-size: 0.875rem;
  font-weight: 500;
}
.live strong .mi {
  font-size: 1.05rem;
}
.u {
  color: #94a3b8;
  font-size: 0.75rem;
}
.sky {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  margin-top: 0.45rem;
  padding: 0.5rem 0.65rem;
  border-radius: 0.7rem;
  background: rgba(100, 116, 139, 0.12);
  color: #94a3b8;
  font-size: 0.8125rem;
}
.sky.up {
  background: rgba(16, 185, 129, 0.12);
  color: #6ee7b7;
}
.sky .mi {
  font-size: 1.1rem;
}
h3 {
  margin: 1.1rem 0 0.4rem;
  color: #64748b;
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.08em;
}
dl {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 0.4rem 1rem;
  margin: 0;
  font-size: 0.875rem;
}
dt {
  color: #94a3b8;
}
dd {
  margin: 0;
  color: #e2e8f0;
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.muted {
  margin: 0;
  color: #64748b;
  font-size: 0.875rem;
}
.passes {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.passes li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.2rem 0.6rem;
  padding: 0.5rem 0.65rem;
  border: 1px solid rgba(148, 163, 184, 0.1);
  border-radius: 0.7rem;
  background: rgba(15, 23, 42, 0.5);
  font-size: 0.8125rem;
}
.when {
  display: flex;
  align-items: baseline;
  gap: 0.4rem;
  min-width: 7.5em;
}
.when strong {
  color: #f1f5f9;
  font-size: 1rem;
  font-variant-numeric: tabular-nums;
}
.when span,
.meta {
  color: #94a3b8;
}
.eye {
  margin-left: auto;
  padding: 0 0.45rem;
  border-radius: 999px;
  background: rgba(250, 204, 21, 0.14);
  color: #fde047;
  font-size: 0.75rem;
}
</style>
