<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { SkeletonKind } from '../../lib/chartKind'
import TaiwanLogo from '../layout/TaiwanLogo.vue'

defineProps<{ kind: SkeletonKind }>()
// 跟 lib/countyShapes.ts 的地圖尺寸一致
const WIDTH = 440
const HEIGHT = 580
const INSET = { w: 132, h: 120, gap: 8 }

const BARS = [92, 80, 71, 64, 57, 49, 42, 35]
const COLS = [55, 82, 68, 90, 47, 74, 60, 38, 66, 52]
const HEAT = Array.from({ length: 48 }, (_, i) => 0.35 + ((i * 37) % 11) / 18)
function hex(r: number, scale: number[] = [1, 1, 1, 1, 1, 1]): string {
  return scale
    .map((s, i) => {
      const a = -Math.PI / 2 + (i * Math.PI) / 3
      return `${(100 + Math.cos(a) * r * s).toFixed(1)},${(80 + Math.sin(a) * r * s).toFixed(1)}`
    })
    .join(' ')
}
const WAFFLE = Array.from({ length: 100 }, (_, i) =>
  i < 46 ? 1 : i < 74 ? 0.75 : i < 90 ? 0.55 : 0.4,
)
</script>

<template>
  <div class="chart-skeleton" aria-hidden="true">
    <div v-if="kind === 'hbar'" class="hbar">
      <div v-for="(w, i) in BARS" :key="i" class="row">
        <span class="b label"></span>
        <span class="b bar" :style="{ width: `${w}%` }"></span>
      </div>
    </div>

    <div v-else-if="kind === 'column'" class="column">
      <div class="cols">
        <span v-for="(h, i) in COLS" :key="i" class="b col" :style="{ height: `${h}%` }"></span>
      </div>
      <span class="b axis"></span>
    </div>

    <svg
      v-else-if="kind === 'line' || kind === 'area'"
      class="svg"
      viewBox="0 0 300 150"
      preserveAspectRatio="none"
    >
      <line v-for="y in [25, 60, 95, 130]" :key="y" x1="20" x2="300" :y1="y" :y2="y" class="grid" />
      <path
        v-if="kind === 'area'"
        class="fill"
        d="M20 130 L20 95 C60 90 80 60 120 70 S180 100 220 80 S270 45 300 55 L300 130 Z"
      />
      <path class="stroke" d="M20 95 C60 90 80 60 120 70 S180 100 220 80 S270 45 300 55" />
      <path
        v-if="kind === 'line'"
        class="stroke faint"
        d="M20 118 C60 115 90 105 130 110 S190 120 230 108 S280 100 300 102"
      />
    </svg>

    <div v-else-if="kind === 'donut' || kind === 'gauge'" class="ring-wrap">
      <span :class="['ring', { gauge: kind === 'gauge' }]"><span class="hole"></span></span>
      <span class="chips"><span v-for="i in 4" :key="i" class="b chip"></span></span>
    </div>

    <svg v-else-if="kind === 'radar'" class="svg" viewBox="0 0 200 160">
      <polygon v-for="r in [70, 50, 30]" :key="r" :points="hex(r)" class="grid" />
      <polygon :points="hex(52, [0.9, 0.7, 1, 0.6, 0.85, 0.75])" class="fill" />
    </svg>

    <div v-else-if="kind === 'treemap'" class="treemap">
      <span class="b t1"></span>
      <span class="b t2"></span>
      <span class="b t3"></span>
      <span class="b t4"></span>
      <span class="b t5"></span>
      <span class="b t6"></span>
    </div>

    <div v-else-if="kind === 'heatmap'" class="heatmap">
      <span v-for="(o, i) in HEAT" :key="i" class="b cell" :style="{ opacity: o }"></span>
    </div>

    <div v-else-if="kind === 'waffle'" class="waffle">
      <div class="dots">
        <span v-for="(o, i) in WAFFLE" :key="i" class="b dot" :style="{ opacity: o }"></span>
      </div>
      <div class="keys"><span v-for="i in 5" :key="i" class="b key"></span></div>
    </div>

    <div v-else-if="kind === 'icons'" class="icons">
      <div class="shares">
        <span class="b big"></span>
        <span class="b big"></span>
      </div>
      <div class="people">
        <span v-for="i in 30" :key="i" class="b person"></span>
      </div>
    </div>

    <div v-else-if="kind === 'multiples'" class="multiples">
      <span v-for="i in 9" :key="i" class="b tile"></span>
    </div>

    <div v-else-if="kind === 'number'" class="number">
      <div v-for="i in 4" :key="i" class="stat">
        <span class="b small"></span>
        <span class="b value"></span>
      </div>
    </div>

    <div v-else-if="kind === 'list'" class="list">
      <div v-for="i in 5" :key="i" class="item">
        <span class="b line1"></span>
        <span class="b line2"></span>
      </div>
    </div>

    <svg v-else-if="kind === 'sankey'" class="svg" viewBox="0 0 300 160">
      <rect x="60" y="10" width="8" height="60" class="solid" />
      <rect x="60" y="78" width="8" height="40" class="solid" />
      <rect x="60" y="126" width="8" height="24" class="solid" />
      <rect x="232" y="10" width="8" height="90" class="solid" />
      <rect x="232" y="108" width="8" height="42" class="solid" />
      <path class="fill" d="M68 10 C150 10 150 10 232 10 L232 70 C150 70 150 70 68 70 Z" />
      <path class="fill" d="M68 78 C150 78 150 70 232 70 L232 100 C150 100 150 118 68 118 Z" />
      <path class="fill" d="M68 126 C150 126 150 108 232 108 L232 150 C150 150 150 150 68 150 Z" />
    </svg>

    <div v-else-if="kind === 'image'" class="image b"></div>

    <div v-else class="map">
      <svg class="map-svg" :viewBox="`0 0 ${WIDTH} ${HEIGHT}`">
        <rect
          v-for="i in 2"
          :key="i"
          class="inset"
          x="4"
          :y="4 + (i - 1) * (INSET.h + INSET.gap)"
          :width="INSET.w"
          :height="INSET.h"
          rx="6"
        />
        <TaiwanLogo
          class="island"
          x="114.3"
          y="8.05"
          width="309.6"
          height="565"
          preserveAspectRatio="none"
        />
      </svg>
      <div class="map-total">
        <span class="b small"></span>
        <span class="b value"></span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.chart-skeleton {
  position: relative;
  height: 100%;
  min-height: 140px;
  overflow: hidden;
}
.chart-skeleton::after {
  content: '';
  position: absolute;
  inset: 0;
  transform: translateX(-100%);
  background: linear-gradient(
    90deg,
    transparent,
    color-mix(in srgb, var(--text-primary) 7%, transparent),
    transparent
  );
  animation: skeleton-sweep 1.4s ease-in-out infinite;
  pointer-events: none;
}
@keyframes skeleton-sweep {
  to {
    transform: translateX(100%);
  }
}
.b {
  display: block;
  border-radius: 3px;
  background: var(--surface-muted);
}
.hbar {
  display: flex;
  flex-direction: column;
  justify-content: space-evenly;
  height: 100%;
}
.row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.label {
  flex-shrink: 0;
  width: 3.5rem;
  height: 0.6rem;
}
.bar {
  height: 0.9rem;
}
.column {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 0.5rem 0.25rem 0;
}
.cols {
  display: flex;
  flex: 1;
  align-items: flex-end;
  gap: 6%;
  padding: 0 4%;
}
.col {
  flex: 1;
  border-radius: 4px 4px 0 0;
}
.axis {
  height: 0.5rem;
  margin-top: 0.4rem;
  opacity: 0.6;
}
.svg {
  display: block;
  width: 100%;
  height: 100%;
}
.grid {
  fill: none;
  stroke: var(--surface-muted);
  stroke-width: 1;
}
.stroke {
  fill: none;
  stroke: var(--surface-muted);
  stroke-width: 4;
  stroke-linecap: round;
}
.stroke.faint {
  opacity: 0.6;
}
.fill {
  fill: var(--surface-muted);
  opacity: 0.7;
}
.solid {
  fill: var(--surface-muted);
}
.ring-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.75rem;
  height: 100%;
}
.ring {
  display: grid;
  place-items: center;
  width: min(9.5rem, 55%);
  aspect-ratio: 1;
  border-radius: 50%;
  background: var(--surface-muted);
}
.ring.gauge {
  background: conic-gradient(var(--surface-muted) 0 75%, transparent 75% 100%);
}
.hole {
  width: 66%;
  aspect-ratio: 1;
  border-radius: 50%;
  background: var(--surface);
}
.chips {
  display: flex;
  gap: 0.5rem;
}
.chip {
  width: 2.5rem;
  height: 0.6rem;
}
.treemap {
  display: grid;
  grid-template-columns: 2fr 1.3fr 1fr;
  grid-template-rows: 1.4fr 1fr 0.8fr;
  gap: 3px;
  height: 100%;
}
.t1 {
  grid-row: 1 / 4;
}
.t2 {
  grid-column: 2 / 4;
}
.t3 {
  grid-row: 2 / 4;
}
.t4 {
  opacity: 0.8;
}
.t5,
.t6 {
  opacity: 0.6;
}
.t6 {
  display: none;
}
.heatmap {
  display: grid;
  grid-template-columns: repeat(8, 1fr);
  gap: 3px;
  align-content: center;
  height: 100%;
}
.cell {
  aspect-ratio: 1.6;
}
.waffle {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  height: 100%;
}
.dots {
  display: grid;
  grid-template-columns: repeat(10, 0.75rem);
  gap: 3px;
}
.dot {
  aspect-ratio: 1;
  border-radius: 2px;
}
.keys {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.key {
  width: 4rem;
  height: 0.6rem;
}
.icons {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  height: 100%;
  padding-top: 0.25rem;
}
.shares {
  display: flex;
  justify-content: space-around;
}
.big {
  width: 4rem;
  height: 1.6rem;
}
.people {
  display: grid;
  flex: 1;
  grid-template-columns: repeat(10, 1fr);
  gap: 0.5rem 0.4rem;
  align-content: center;
  justify-items: center;
}
.person {
  width: 0.8rem;
  height: 1.3rem;
  border-radius: 0.4rem 0.4rem 2px 2px;
}
.multiples {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 4px;
  height: 100%;
}
.tile {
  border-radius: 4px;
  opacity: 0.8;
}
.number {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 1.25rem 1rem;
  align-content: center;
  height: 100%;
  padding: 0 0.5rem;
}
.stat {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  padding-left: 0.6rem;
  border-left: 2px solid var(--surface-muted);
}
.small {
  width: 3.5rem;
  height: 0.6rem;
}
.value {
  width: 5rem;
  height: 1.6rem;
}
.list {
  display: flex;
  flex-direction: column;
  justify-content: space-evenly;
  height: 100%;
}
.item {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  padding-bottom: 0.5rem;
  border-bottom: 1px solid var(--surface-muted);
}
.line1 {
  width: 75%;
  height: 0.85rem;
}
.line2 {
  width: 45%;
  height: 0.55rem;
  opacity: 0.7;
}
.image {
  height: 100%;
  border-radius: 4px;
}
.map {
  position: relative;
  height: 100%;
}
.map-svg {
  display: block;
  width: 100%;
  height: 100%;
}
.inset {
  fill: transparent;
  stroke: var(--border-strong);
  stroke-dasharray: 3 3;
}
.map-total {
  position: absolute;
  bottom: 0;
  left: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.island {
  color: var(--surface-muted);
}
@media (prefers-reduced-motion: reduce) {
  .chart-skeleton::after {
    animation: none;
    display: none;
  }
}
</style>
