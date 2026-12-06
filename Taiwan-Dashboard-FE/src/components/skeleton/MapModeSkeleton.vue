<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import type { SlotHint } from '../../lib/layoutHints'
import TaiwanLogo from '../layout/TaiwanLogo.vue'
import ChartSkeleton from './ChartSkeleton.vue'

const props = defineProps<{ slots: SlotHint[] }>()
const openIndex = Math.max(
  0,
  props.slots.findIndex((s) => s.layers),
)

// 跟 MapCanvas 一樣用 fitBounds 的算法，讓骨架的臺灣和正式地圖疊在同一個位置
const TAIWAN = [119.3, 21.85, 122.05, 25.35]
const ISLAND = [120.027, 21.896, 122.007, 25.301]
const mapEl = ref<HTMLElement | null>(null)
const islandStyle = ref<Record<string, string>>({ display: 'none' })
const mercY = (lat: number) => Math.log(Math.tan(Math.PI / 4 + (lat * Math.PI) / 360))
const rad = (lon: number) => (lon * Math.PI) / 180

function place() {
  const el = mapEl.value
  if (!el) return
  const W = el.clientWidth
  const H = el.clientHeight
  if (!W || !H) return
  const phone = window.matchMedia('(max-width: 47.4375em)').matches
  const pad = { t: 40, r: 40, b: 40 + (phone ? window.innerHeight * 0.45 : 0), l: 40 }
  const [w, s, e, n] = TAIWAN as [number, number, number, number]
  const k = Math.min(
    (W - pad.l - pad.r) / (rad(e) - rad(w)),
    (H - pad.t - pad.b) / (mercY(n) - mercY(s)),
  )
  const cx = pad.l + (W - pad.l - pad.r) / 2
  const cy = pad.t + (H - pad.t - pad.b) / 2
  const x = (lon: number) => cx + (rad(lon) - (rad(w) + rad(e)) / 2) * k
  const y = (lat: number) => cy - (mercY(lat) - (mercY(n) + mercY(s)) / 2) * k
  const [iw, is, ie, ine] = ISLAND as [number, number, number, number]
  const left = x(iw)
  const top = y(ine)
  const width = x(ie) - left
  const height = y(is) - top
  islandStyle.value = {
    left: `${left - (2 * width) / 137}px`,
    top: `${top - (2 * height) / 256}px`,
    width: `${(width * 141) / 137}px`,
    height: `${(height * 260) / 256}px`,
  }
}

let observer: ResizeObserver | null = null
onMounted(() => {
  place()
  observer = new ResizeObserver(place)
  if (mapEl.value) observer.observe(mapEl.value)
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <div class="map-skeleton" role="status" aria-label="載入中">
    <div class="side">
      <div v-for="(s, i) in slots" :key="i" class="item">
        <div class="head">
          <span class="skeleton title"></span>
          <span class="skeleton switch"></span>
        </div>
        <template v-if="i === openIndex">
          <span class="skeleton sub"></span>
          <div class="chart"><ChartSkeleton :kind="s.kind" /></div>
        </template>
      </div>
    </div>
    <div ref="mapEl" class="map">
      <span class="skeleton basemap"></span>
      <TaiwanLogo class="island" preserveAspectRatio="none" :style="islandStyle" />
    </div>
  </div>
</template>

<style scoped>
.map-skeleton {
  display: grid;
  grid-template-columns: 360px minmax(0, 1fr);
  gap: var(--font-m);
  height: calc(100vh - var(--header-h) - 3.2rem - var(--font-m) * 3);
  min-height: 420px;
}
.side {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 12px var(--font-m);
  border-radius: var(--radius);
  background: var(--surface);
}
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.title {
  width: 55%;
  height: 1rem;
}
.switch {
  width: 2.4rem;
  height: 1.3rem;
  border-radius: 1rem;
}
.sub {
  width: 35%;
  height: 0.65rem;
}
.chart {
  height: 260px;
  padding-top: 6px;
}
.map {
  position: relative;
  overflow: hidden;
  border-radius: var(--radius);
  background: var(--surface);
}
.basemap {
  position: absolute;
  top: 10px;
  left: 10px;
  width: 7rem;
  height: 1.4rem;
}
.island {
  position: absolute;
  color: var(--surface-muted);
  animation: pulse 1.4s ease-in-out infinite;
}
@keyframes pulse {
  50% {
    opacity: 0.55;
  }
}
@media (prefers-reduced-motion: reduce) {
  .island {
    animation: none;
  }
}
@media (max-width: 47.4375em) {
  .map-skeleton {
    display: block;
    position: fixed;
    inset: var(--header-h) 0 0 0;
    height: auto;
  }
  .map {
    position: absolute;
    inset: 0;
    border-radius: 0;
  }
  .side {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    z-index: 1;
    height: 50%;
    overflow: hidden;
    padding: 28px 12px 12px;
    border-radius: 12px 12px 0 0;
    background: var(--bg);
  }
}
</style>
