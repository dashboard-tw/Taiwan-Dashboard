<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, markRaw, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import BrandMark from '../components/layout/BrandMark.vue'
import SatDetail from '../components/satellites/SatDetail.vue'
import SatPanel from '../components/satellites/SatPanel.vue'
import SatSearch from '../components/satellites/SatSearch.vue'
import SatTimeline from '../components/satellites/SatTimeline.vue'
import type { SatGlobe } from '../lib/satGlobe'
import {
  COUNTRIES,
  GROUPS,
  ORBITS,
  displayName,
  engineMeta,
  frame,
  groundTrack,
  loadSatellites,
  orbitRing,
  overheadList,
  passes,
  satState,
  type Meta,
  type Pass,
  type SatState,
} from '../lib/satellites'
import {
  ISS_COLOR,
  RANGE_MIN,
  TAIWAN_COLOR,
  allFilters,
  buildColors,
  buildMask,
  colorOf,
  fmt,
  tally,
  type ColorBy,
  type Filters,
} from '../lib/satView'

type Tab = 'explore' | 'filter' | 'overhead'
type Models = typeof import('../lib/satModels')

const route = useRoute()
const router = useRouter()
const narrow = window.matchMedia('(max-width: 48em)')

const app = ref<HTMLDivElement | null>(null)
const el = ref<HTMLDivElement | null>(null)
const search = ref<InstanceType<typeof SatSearch> | null>(null)
const meta = shallowRef<Meta | null>(null)
const counts = shallowRef<ReturnType<typeof tally> | null>(null)
const failed = ref(false)
const ready = ref(false)
const updatedAt = ref<string | null>(null)
const tab = ref<Tab | null>(narrow.matches ? null : 'explore')
const filters = shallowRef<Filters>(allFilters())
const colorBy = ref<ColorBy>('orbit')
const shown = ref(0)
const overhead = shallowRef<{ i: number; el: number; az: number }[] | null>(null)
const selected = ref<number | null>(null)
const selState = shallowRef<SatState | null>(null)
const selPasses = shallowRef<Pass[] | null>(null)
const following = ref(false)
const showTrack = ref(true)
const stalled = ref(false)
const hover = ref<{ name: string; sub: string; x: number; y: number } | null>(null)
const fullscreen = ref(false)

const playing = ref(true)
const speed = ref(1)
const clock = ref(Date.now())
const now = ref(Date.now())
let anchorSim = Date.now()
let anchorReal = Date.now()

let globe: SatGlobe | null = null
let models: Models | null = null
let ticker: ReturnType<typeof setInterval> | null = null
let slow: ReturnType<typeof setInterval> | null = null
let overTimer: ReturnType<typeof setInterval> | null = null
let trackT = 0
let ringAt = 0
let passesT = 0

function simTime() {
  return playing.value ? anchorSim + (Date.now() - anchorReal) * speed.value : anchorSim
}

function reanchor(at = simTime()) {
  anchorSim = at
  anchorReal = Date.now()
  clock.value = at
}

function stepFor(s: number) {
  return Math.min(2000 * s, 60_000)
}

const accent = computed(() => {
  const m = meta.value
  const i = selected.value
  if (!m || i === null) return '#67e8f9'
  const c = colorOf(m, i, colorBy.value)
  return c === ISS_COLOR ? '#67e8f9' : c
})

const legend = computed(() => {
  if (colorBy.value === 'country') return COUNTRIES.map((c) => ({ label: c.label, color: c.color }))
  if (colorBy.value === 'group')
    return GROUPS.filter((g) => g.id !== 9).map((g) => ({ label: g.label, color: g.color }))
  return [
    ...ORBITS.map((o) => ({ label: o.label, color: o.color })),
    { label: '臺灣', color: TAIWAN_COLOR },
  ]
})

function applyMask() {
  const m = meta.value
  if (!m || !globe) return
  const set =
    filters.value.onlyOverhead && overhead.value ? new Set(overhead.value.map((o) => o.i)) : null
  const { mask, count } = buildMask(m, filters.value, set)
  if (selected.value !== null) mask[selected.value] = 255
  globe.setVisible(mask)
  shown.value = count
}

async function refreshOverhead() {
  if (!meta.value || (tab.value !== 'overhead' && !filters.value.onlyOverhead)) return
  overhead.value = await overheadList(simTime())
  if (filters.value.onlyOverhead) applyMask()
}

async function refreshTrack() {
  const m = meta.value
  const i = selected.value
  if (!m || i === null || !globe) return
  const norad = m.norad[i]!
  const t = simTime()
  trackT = t
  if (showTrack.value) {
    const tr = await groundTrack(norad, t)
    if (selected.value === i) globe.setTrack(tr.pts, tr.split)
  } else globe.setTrack(null, 0)
}

async function refreshRing() {
  const m = meta.value
  const i = selected.value
  if (!m || i === null || !globe) return
  const t = simTime()
  ringAt = Date.now()
  const r = await orbitRing(m.norad[i]!, t)
  if (selected.value === i) globe.setRing(r, t)
}

async function refreshState() {
  const m = meta.value
  const i = selected.value
  if (!m || i === null) return
  const s = await satState(m.norad[i]!, simTime())
  if (selected.value === i) selState.value = s
}

async function refreshPasses() {
  const m = meta.value
  const i = selected.value
  if (!m || i === null) return
  const t = simTime()
  passesT = t
  selPasses.value = null
  const p = await passes(m.norad[i]!, t, 72)
  if (selected.value === i) selPasses.value = p
}

async function select(i: number | null, fly = false) {
  const m = meta.value
  if (!m || !globe) return
  if (i === selected.value && i !== null) {
    if (fly) globe.lookAtIndex(i)
    return
  }
  if (following.value) {
    following.value = false
    globe.follow(false)
  }
  selected.value = i
  selState.value = null
  selPasses.value = null
  globe.select(i)
  applyMask()
  void router.replace({ query: i === null ? {} : { sat: String(m.norad[i]) } })
  if (i === null) return
  if (narrow.matches) tab.value = null
  globe.setAccent(accent.value)
  if (models) {
    const kind = models.modelKind(m.norad[i]!, m.names[i]!)
    globe.setModel(markRaw(models.buildModel(kind)))
  }
  if (fly) globe.lookAtIndex(i)
  await Promise.all([refreshRing(), refreshTrack(), refreshState(), refreshPasses()])
}

function selectNorad(norad: number) {
  const i = meta.value?.norad.indexOf(norad) ?? -1
  if (i >= 0) void select(i, true)
}

function toggleFollow() {
  if (!globe || selected.value === null) return
  following.value = !following.value
  globe.follow(following.value)
}

function toggleTrack() {
  showTrack.value = !showTrack.value
  void refreshTrack()
}

function copyLink() {
  void navigator.clipboard?.writeText(window.location.href)
}

function jumped() {
  globe?.resetFrames()
  void refreshRing()
  void refreshTrack()
  void refreshState()
  void refreshOverhead()
  if (Math.abs(simTime() - passesT) > 3600_000) void refreshPasses()
}

function setSpeed(v: number) {
  reanchor()
  speed.value = v
  playing.value = true
  if (globe) globe.step = stepFor(v)
  globe?.resetFrames()
}

function togglePlay() {
  reanchor()
  playing.value = !playing.value
}

function goLive() {
  speed.value = 1
  playing.value = true
  if (globe) globe.step = stepFor(1)
  reanchor(Date.now())
  jumped()
}

function seek(minutes: number) {
  reanchor(Date.now() + Math.max(-RANGE_MIN, Math.min(RANGE_MIN, minutes)) * 60_000)
  jumped()
}

function togglePanel(t: Tab) {
  tab.value = tab.value === t ? null : t
  if (tab.value === 'overhead') void refreshOverhead()
  if (tab.value && narrow.matches && selected.value !== null) void select(null)
}

function toggleFullscreen() {
  if (document.fullscreenElement) void document.exitFullscreen()
  else void app.value?.requestFullscreen?.()
}

function onFullscreen() {
  fullscreen.value = !!document.fullscreenElement
}

function onKey(e: KeyboardEvent) {
  const t = e.target as HTMLElement
  if (t.closest('input, textarea, select, [contenteditable="true"]')) return
  if (e.ctrlKey || e.metaKey || e.altKey) return
  if (e.key === '/') {
    e.preventDefault()
    search.value?.focus()
  } else if (e.key === ' ' && !t.closest('button, a, summary')) {
    e.preventDefault()
    togglePlay()
  } else if (e.key === 'Escape') {
    if (following.value) toggleFollow()
    else if (selected.value !== null) void select(null)
    else tab.value = null
  } else if (e.key === 'f' || e.key === 'F') toggleFollow()
  else if (e.key === '+' || e.key === '=') globe?.zoom(0.7)
  else if (e.key === '-') globe?.zoom(1.4)
  else if (e.key === 'h' || e.key === 'H') globe?.goHome()
}

function tick() {
  clock.value = simTime()
  now.value = Date.now()
}

function slowTick() {
  if (document.hidden || selected.value === null) return
  void refreshState()
  if (Math.abs(simTime() - trackT) > 180_000) void refreshTrack()
  if (Date.now() - ringAt > 20_000) void refreshRing()
}

const updatedLabel = computed(() =>
  updatedAt.value
    ? fmt(Date.parse(updatedAt.value), {
        month: 'numeric',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      })
    : '',
)

onMounted(async () => {
  window.addEventListener('keydown', onKey)
  document.addEventListener('fullscreenchange', onFullscreen)
  document.title = '衛星地圖｜臺灣儀表板'
  try {
    const [{ SatGlobe }, mod, f, mt] = await Promise.all([
      import('../lib/satGlobe'),
      import('../lib/satModels'),
      loadSatellites(),
      engineMeta(),
    ])
    if (!el.value) return
    models = mod
    const m = markRaw(mt)
    globe = new SatGlobe(el.value)
    globe.step = stepFor(speed.value)
    globe.clock = simTime
    globe.onPick = (i) => void select(i)
    globe.onFollowEnd = () => (following.value = false)
    globe.onStall = (s) => (stalled.value = s)
    globe.onHover = (i, x, y) => {
      if (i === null || !app.value) return (hover.value = null)
      const r = app.value.getBoundingClientRect()
      hover.value = {
        name: displayName(m.names[i]!),
        sub: `${ORBITS[m.orbit[i]!]!.label}・${GROUPS[m.group[i]!]!.label}`,
        x: x - r.left,
        y: y - r.top,
      }
    }
    globe.setCount(m.norad.length)
    globe.setColors(buildColors(m, colorBy.value))
    globe.setSource((t) => frame(t))
    updatedAt.value = f.updated_at
    counts.value = tally(m)
    meta.value = m
    applyMask()
    ticker = setInterval(tick, 250)
    slow = setInterval(slowTick, 1000)
    overTimer = setInterval(() => void refreshOverhead(), 5000)
    const wait = () => {
      if (globe?.ready) ready.value = true
      else if (globe) requestAnimationFrame(wait)
    }
    wait()
    const q = Number(route.query.sat)
    if (q) selectNorad(q)
  } catch {
    failed.value = true
  }
})

watch(colorBy, (by) => {
  if (!meta.value || !globe) return
  globe.setColors(buildColors(meta.value, by))
  globe.setAccent(accent.value)
})
watch(filters, () => {
  applyMask()
  if (filters.value.onlyOverhead && !overhead.value) void refreshOverhead()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  document.removeEventListener('fullscreenchange', onFullscreen)
  if (ticker) clearInterval(ticker)
  if (slow) clearInterval(slow)
  if (overTimer) clearInterval(overTimer)
  globe?.dispose()
  globe = null
})
</script>

<template>
  <div ref="app" class="app">
    <a class="skip" href="#sat-main">跳到主要內容</a>
    <RouterLink class="skip" to="/sitemap">網站導覽</RouterLink>

    <header class="top">
      <RouterLink to="/" class="brand" aria-label="回到臺灣儀表板首頁">
        <BrandMark class="logo" />
        <span class="brand-name">臺灣儀表板</span>
      </RouterLink>
      <span class="sep" aria-hidden="true">/</span>
      <div class="page-title">
        <h1><span class="mi" aria-hidden="true">public</span>衛星地圖</h1>
        <div class="tools">
          <SatSearch ref="search" :meta="meta" @select="(i) => select(i, true)" />
          <RouterLink to="/satellite" class="link">
            <span class="mi" aria-hidden="true">dashboard</span>
            <span class="hide-sm">衛星儀表板</span>
          </RouterLink>
        </div>
      </div>
    </header>

    <main id="sat-main" tabindex="-1" class="stage">
      <div
        ref="el"
        class="globe"
        role="img"
        aria-label="地球和運作中的衛星，可以拖曳旋轉、滾輪縮放"
      ></div>

      <Transition name="fade">
        <div v-if="!ready || failed" class="loading" role="status">
          <span v-if="!failed" class="spinner" aria-hidden="true"></span>
          <p>{{ failed ? '暫時無法取得衛星資料' : '正在計算衛星位置' }}</p>
        </div>
      </Transition>

      <div class="rail" role="group" aria-label="面板">
        <button
          v-for="b in [
            { id: 'explore', icon: 'explore', label: '探索' },
            { id: 'filter', icon: 'tune', label: '篩選' },
            { id: 'overhead', icon: 'my_location', label: '臺灣上空' },
          ] as const"
          :key="b.id"
          type="button"
          :aria-pressed="tab === b.id"
          @click="togglePanel(b.id)"
        >
          <span class="mi" aria-hidden="true">{{ b.icon }}</span>
          <span class="lbl">{{ b.label }}</span>
        </button>
      </div>

      <Transition name="slide-l">
        <div v-if="tab" class="dock left glass">
          <SatPanel
            :tab="tab"
            :meta="meta"
            :counts="counts"
            :filters="filters"
            :color-by="colorBy"
            :shown="shown"
            :overhead="overhead"
            :selected="selected"
            @pick="(i) => select(i, true)"
            @pick-norad="selectNorad"
            @filters="(f) => (filters = f)"
            @color-by="(c) => (colorBy = c)"
            @close="tab = null"
          />
        </div>
      </Transition>

      <Transition name="slide-r">
        <div v-if="meta && selected !== null" :key="selected" class="dock right glass">
          <SatDetail
            :meta="meta"
            :index="selected"
            :state="selState"
            :passes="selPasses"
            :following="following"
            :show-track="showTrack"
            :accent="accent"
            :now="clock"
            @close="select(null)"
            @follow="toggleFollow"
            @track="toggleTrack"
            @copy="copyLink"
          />
        </div>
      </Transition>

      <div class="view-tools glass" role="group" aria-label="視角">
        <button type="button" aria-label="放大" title="放大" @click="globe?.zoom(0.7)">
          <span class="mi" aria-hidden="true">add</span>
        </button>
        <button type="button" aria-label="縮小" title="縮小" @click="globe?.zoom(1.4)">
          <span class="mi" aria-hidden="true">remove</span>
        </button>
        <button type="button" aria-label="回到臺灣" title="回到臺灣" @click="globe?.goHome()">
          <span class="mi" aria-hidden="true">home</span>
        </button>
        <button
          type="button"
          :aria-label="fullscreen ? '離開全螢幕' : '全螢幕'"
          :title="fullscreen ? '離開全螢幕' : '全螢幕'"
          @click="toggleFullscreen"
        >
          <span class="mi" aria-hidden="true">{{
            fullscreen ? 'fullscreen_exit' : 'fullscreen'
          }}</span>
        </button>
      </div>

      <div class="bottom">
        <ul class="legend glass" aria-label="圖例">
          <li v-for="l in legend" :key="l.label">
            <i
              :style="{ background: l.color, boxShadow: `0 0 0.4rem ${l.color}` }"
              aria-hidden="true"
            ></i
            >{{ l.label }}
          </li>
          <li><i class="iss" aria-hidden="true"></i>國際太空站</li>
        </ul>
        <div class="glass time-wrap">
          <SatTimeline
            :clock="clock"
            :now="now"
            :playing="playing"
            :speed="speed"
            :stalled="stalled"
            @toggle="togglePlay"
            @speed="setSpeed"
            @live="goLive"
            @seek="seek"
          />
        </div>
        <p class="credit">
          軌道資料來自 CelesTrak<template v-if="updatedLabel">，{{ updatedLabel }} 更新</template
          >。位置由本站推算，和實際可能有幾公里誤差。
        </p>
      </div>

      <div
        v-if="hover"
        class="tip"
        :style="{ transform: `translate(${hover.x + 14}px, ${hover.y + 14}px)` }"
        aria-hidden="true"
      >
        <strong>{{ hover.name }}</strong>
        <span>{{ hover.sub }}</span>
      </div>
    </main>
  </div>
</template>

<style scoped>
.app {
  position: relative;
  display: flex;
  flex-direction: column;
  height: 100vh;
  height: 100dvh;
  overflow: hidden;
  background: #010309;
  color: #e2e8f0;
  font-family: var(--font-sans);
}
.skip {
  z-index: 100;
}
.top {
  position: relative;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  height: 3.75rem;
  padding: 0 1rem;
  border-bottom: 1px solid rgba(148, 163, 184, 0.1);
  background: linear-gradient(180deg, rgba(2, 6, 18, 0.95), rgba(2, 6, 18, 0.8));
  backdrop-filter: blur(12px);
}
.brand {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.5rem;
  color: #e2e8f0;
  text-decoration: none;
}
.brand .logo {
  width: 1.9rem;
  height: 1.9rem;
}
.brand-name {
  font-size: 0.9375rem;
  font-weight: 600;
}
.sep {
  color: #334155;
  font-size: 1.25rem;
}
.page-title {
  display: flex;
  flex: 1;
  flex-wrap: nowrap;
  align-items: center;
  gap: 1rem;
  min-width: 0;
  min-height: 0;
  margin: 0;
  padding: 0;
  border: 0;
}
h1 {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.4rem;
  margin: 0;
  color: #f8fafc;
  font-size: 1.125rem;
  font-weight: 600;
}
h1 .mi {
  color: #22d3ee;
  font-size: 1.35rem;
}
.tools {
  display: flex;
  flex: 1;
  flex-wrap: nowrap;
  align-items: center;
  justify-content: flex-end;
  gap: 0.6rem;
  min-width: 0;
}
.link {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.35rem;
  height: 2.5rem;
  padding: 0 0.8rem;
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 0.75rem;
  color: #cbd5e1;
  font-size: 0.875rem;
  text-decoration: none;
}
.link:hover {
  border-color: rgba(148, 163, 184, 0.4);
  color: #f1f5f9;
}
.link .mi {
  font-size: 1.15rem;
}
.stage {
  position: relative;
  flex: 1;
  min-height: 0;
  outline: none;
}
.globe {
  position: absolute;
  inset: 0;
  cursor: grab;
}
.globe:active {
  cursor: grabbing;
}
.globe :deep(canvas) {
  display: block;
  width: 100%;
  height: 100%;
  touch-action: none;
}
.glass {
  border: 1px solid rgba(148, 163, 184, 0.14);
  border-radius: 1rem;
  background: rgba(8, 13, 26, 0.74);
  box-shadow:
    0 1.25rem 3rem rgba(0, 0, 0, 0.45),
    inset 0 1px 0 rgba(255, 255, 255, 0.04);
  backdrop-filter: blur(16px) saturate(140%);
}
.loading {
  position: absolute;
  inset: 0;
  z-index: 15;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  background: radial-gradient(circle at center, rgba(8, 20, 40, 0.6), #010309 70%);
  color: #94a3b8;
}
.loading p {
  margin: 0;
}
.spinner {
  width: 2.75rem;
  height: 2.75rem;
  border: 3px solid rgba(34, 211, 238, 0.15);
  border-top-color: #22d3ee;
  border-radius: 50%;
  animation: spin 0.9s linear infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
.rail {
  position: absolute;
  top: 1rem;
  left: 1rem;
  z-index: 6;
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  padding: 0.35rem;
  border: 1px solid rgba(148, 163, 184, 0.14);
  border-radius: 1rem;
  background: rgba(8, 13, 26, 0.74);
  backdrop-filter: blur(16px);
}
.rail button {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.1rem;
  width: 3.6rem;
  padding: 0.5rem 0.2rem 0.4rem;
  border: 0;
  border-radius: 0.7rem;
  background: transparent;
  color: #94a3b8;
  font: inherit;
  cursor: pointer;
  transition:
    background 0.15s,
    color 0.15s;
}
.rail button:hover {
  background: rgba(148, 163, 184, 0.1);
  color: #e2e8f0;
}
.rail button[aria-pressed='true'] {
  background: rgba(34, 211, 238, 0.16);
  color: #a5f3fc;
}
.rail .mi {
  font-size: 1.35rem;
}
.rail .lbl {
  font-size: 0.6875rem;
  white-space: nowrap;
}
.dock {
  position: absolute;
  z-index: 5;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.dock.left {
  top: 1rem;
  left: 5.6rem;
  bottom: 10.5rem;
  width: 20rem;
}
.dock.left > * {
  flex: 1;
}
.dock.right {
  top: 1rem;
  right: 1rem;
  bottom: 10.5rem;
  width: 22rem;
}
.dock.right > * {
  flex: 1;
}
.view-tools {
  position: absolute;
  top: 1rem;
  right: 1rem;
  z-index: 4;
  display: flex;
  flex-direction: column;
  padding: 0.25rem;
  border-radius: 0.8rem;
}
.dock.right ~ .view-tools {
  right: 24rem;
}
.view-tools button {
  display: grid;
  place-items: center;
  width: 2.3rem;
  height: 2.3rem;
  border: 0;
  border-radius: 0.55rem;
  background: transparent;
  color: #cbd5e1;
  cursor: pointer;
}
.view-tools button:hover {
  background: rgba(148, 163, 184, 0.12);
  color: #f8fafc;
}
.bottom {
  position: absolute;
  left: 1rem;
  right: 1rem;
  bottom: 0.75rem;
  z-index: 6;
  display: grid;
  grid-template-columns: 1fr minmax(0, 46rem) 1fr;
  align-items: end;
  gap: 1rem;
  pointer-events: none;
}
.bottom > * {
  pointer-events: auto;
}
.time-wrap {
  grid-column: 2;
}
.legend {
  grid-column: 1;
  justify-self: start;
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem 0.8rem;
  max-width: 17rem;
  margin: 0;
  padding: 0.6rem 0.8rem;
  border-radius: 0.8rem;
  list-style: none;
  color: #94a3b8;
  font-size: 0.75rem;
}
.legend li {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
}
.legend i {
  width: 0.55rem;
  height: 0.55rem;
  border-radius: 50%;
}
.legend i.iss {
  background: #fff;
  box-shadow: 0 0 0.4rem #fff;
}
.credit {
  grid-column: 3;
  justify-self: end;
  max-width: 16rem;
  margin: 0;
  color: #475569;
  font-size: 0.6875rem;
  text-align: right;
}
.tip {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 30;
  display: flex;
  flex-direction: column;
  padding: 0.4rem 0.65rem;
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 0.6rem;
  background: rgba(8, 13, 26, 0.92);
  pointer-events: none;
  white-space: nowrap;
}
.tip strong {
  color: #f8fafc;
  font-size: 0.875rem;
  font-weight: 600;
}
.tip span {
  color: #94a3b8;
  font-size: 0.75rem;
}
.fade-leave-active {
  transition: opacity 0.6s;
}
.fade-leave-to {
  opacity: 0;
}
.slide-l-enter-active,
.slide-l-leave-active,
.slide-r-enter-active,
.slide-r-leave-active {
  transition:
    opacity 0.22s,
    transform 0.22s cubic-bezier(0.2, 0.8, 0.2, 1);
}
.slide-l-enter-from,
.slide-l-leave-to {
  opacity: 0;
  transform: translateX(-1rem);
}
.slide-r-enter-from,
.slide-r-leave-to {
  opacity: 0;
  transform: translateX(1rem);
}
@media (prefers-reduced-motion: reduce) {
  .slide-l-enter-active,
  .slide-l-leave-active,
  .slide-r-enter-active,
  .slide-r-leave-active,
  .fade-leave-active {
    transition: none;
  }
  .spinner {
    animation-duration: 3s;
  }
}
@media (max-width: 90em) {
  .bottom {
    grid-template-columns: auto minmax(0, 1fr);
  }
  .credit {
    display: none;
  }
}
@media (max-width: 64em) {
  .legend {
    display: none;
  }
  .bottom {
    grid-template-columns: 1fr;
  }
  .time-wrap {
    grid-column: 1;
  }
  .dock.left,
  .dock.right {
    bottom: 9.5rem;
  }
}
@media (max-width: 48em) {
  .top {
    gap: 0.5rem;
    height: 3.5rem;
    padding: 0 0.6rem;
  }
  .brand-name,
  .sep,
  .hide-sm {
    display: none;
  }
  .page-title {
    gap: 0.5rem;
  }
  h1 {
    font-size: 1rem;
  }
  .link {
    padding: 0 0.6rem;
  }
  .rail {
    top: auto;
    left: 50%;
    bottom: 9.25rem;
    flex-direction: row;
    transform: translateX(-50%);
  }
  .rail button {
    width: 4.2rem;
  }
  .dock.left,
  .dock.right {
    top: auto;
    left: 0.5rem;
    right: 0.5rem;
    bottom: 13.75rem;
    width: auto;
    max-height: 40%;
  }
  .view-tools {
    top: 0.6rem;
    right: 0.6rem;
  }
  .dock.right ~ .view-tools {
    right: 0.6rem;
  }
  .bottom {
    left: 0.5rem;
    right: 0.5rem;
    bottom: 0.5rem;
  }
  .tip {
    display: none;
  }
}
@media (max-width: 30em) {
  h1 .mi {
    display: none;
  }
}
</style>
