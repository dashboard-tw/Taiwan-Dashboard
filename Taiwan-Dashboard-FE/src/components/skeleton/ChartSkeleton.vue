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

const BARS = [82, 78, 72, 70, 62, 55, 48, 41]
const COLS = [55, 82, 68, 90, 47, 74, 60, 38, 66, 52]
const HEAT = Array.from({ length: 24 * 9 }, (_, i) => 0.35 + ((i * 37) % 11) / 18)
const CAL = Array.from({ length: 7 * 22 }, (_, i) => 0.35 + ((i * 29) % 13) / 20)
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

    <div v-else-if="kind === 'line'" class="plot line-plot">
      <svg class="svg" viewBox="0 0 300 150" preserveAspectRatio="none">
        <line
          v-for="y in [0, 50, 100, 150]"
          :key="y"
          x1="27"
          x2="300"
          :y1="y"
          :y2="y"
          class="grid"
        />
        <path class="stroke" d="M27 100 C66 93 86 50 125 64 S183 107 222 79.1 S271 29.1 300 43" />
        <path
          class="stroke faint"
          d="M27 132.6 C66 129.1 95 114 134 120.9 S193 136 232 118.6 S281 110.5 300 110.5"
        />
      </svg>
    </div>
    <div v-else-if="kind === 'area'" class="plot area-plot">
      <svg class="svg" viewBox="0 0 300 150" preserveAspectRatio="none">
        <line
          v-for="y in [0, 50, 100, 150]"
          :key="y"
          x1="14"
          x2="300"
          :y1="y"
          :y2="y"
          class="grid"
        />
        <path
          class="fill"
          d="M14 150 L14 99.5 C56 93.2 76 50.5 118 64.7 S180 107.4 222 78.9 S272 28.4 300 42.6 L300 150 Z"
        />
        <path
          class="stroke"
          d="M14 99.5 C56 93.2 76 50.5 118 64.7 S180 107.4 222 78.9 S272 28.4 300 42.6"
        />
      </svg>
      <span class="area-legend"><span></span><span></span></span>
    </div>
    <div v-else-if="kind === 'donut' || kind === 'gauge'" :class="['ring-wrap', kind]">
      <div class="ring-box">
        <span :class="['ring', { gauge: kind === 'gauge' }]"><span class="hole"></span></span>
      </div>
      <span v-if="kind === 'donut'" class="chips"
        ><span v-for="i in 3" :key="i" class="b chip"></span
      ></span>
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
      <span class="b heat-head"></span>
      <div class="heat-rows">
        <template v-for="r in 9" :key="r">
          <span class="b heat-label"></span>
          <span
            v-for="c in 24"
            :key="c"
            class="b cell"
            :style="{ opacity: HEAT[(r - 1) * 24 + c - 1] }"
          ></span>
        </template>
      </div>
      <span class="b heat-scale"></span>
    </div>
    <div v-else-if="kind === 'calendar'" class="calendar">
      <div class="cal-plot">
        <div class="cal-board">
          <span v-for="(o, i) in CAL" :key="i" class="b cal-cell" :style="{ opacity: o }"></span>
        </div>
      </div>
      <span class="b cal-legend"></span>
    </div>
    <div v-else-if="kind === 'tanks'" class="tanks">
      <div v-for="i in 6" :key="i" class="tank">
        <span class="b tank-body"></span>
        <span class="b tank-label"></span>
      </div>
    </div>

    <div v-else-if="kind === 'waffle'" class="waffle">
      <div class="dots">
        <span v-for="(o, i) in WAFFLE" :key="i" class="b dot" :style="{ opacity: o }"></span>
      </div>
      <div class="keys"><span v-for="i in 7" :key="i" class="b key"></span></div>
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

    <div v-else-if="kind === 'image'" class="image">
      <span class="b image-view"></span>
      <span class="b image-controls"></span>
    </div>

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
      <div class="map-overlay">
        <div class="map-total">
          <span class="b small"></span>
          <span class="b value"></span>
        </div>
        <span v-for="i in 4" :key="i" class="map-key"><span class="b"></span></span>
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
  gap: 9px;
  height: 100%;
  padding: 34px 40px 0 20px;
}
.row {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 10px;
}
.label {
  flex-shrink: 0;
  width: 30px;
  height: 0.6rem;
}
.bar {
  height: 20px;
}
.column {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 30px 4px 0 40px;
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
  flex-shrink: 0;
  height: 8px;
  margin-top: 6px;
  opacity: 0.6;
}
.svg {
  display: block;
  width: 100%;
  height: 100%;
}
.plot {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.plot .svg {
  flex: 1;
  min-height: 0;
  overflow: visible;
}
.line-plot {
  padding: 30px 0 21px;
}
.area-plot {
  padding-top: 30px;
}
.area-legend {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  gap: 6%;
  height: 24px;
  margin-top: 21px;
}
.area-legend > span {
  width: 12%;
  height: 6px;
  border-radius: 2px;
  background: var(--surface-muted);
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
  height: 100%;
}
.ring-box {
  display: grid;
  flex: 1;
  place-items: center;
  min-height: 0;
}
.ring {
  display: grid;
  place-items: center;
  height: 95%;
  aspect-ratio: 1;
  border-radius: 50%;
  background: var(--surface-muted);
}
.ring-wrap.gauge .ring {
  height: 56%;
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
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  gap: 10px;
  height: 18px;
  margin-top: 4px;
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
  padding-top: 24px;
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
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 2px;
}
.heat-head {
  flex-shrink: 0;
  height: 19px;
  opacity: 0.6;
}
.heat-rows {
  display: grid;
  flex: 1;
  grid-template-columns: 58px repeat(24, 1fr);
  grid-auto-rows: 24px;
  gap: 2px;
  align-content: start;
  min-height: 0;
  margin-top: 4px;
  overflow: hidden;
}
.heat-label {
  height: 0.6rem;
  align-self: center;
  margin-right: 8px;
}
.cell {
  border-radius: 2px;
}
.heat-scale {
  flex-shrink: 0;
  height: 17px;
  margin-top: 6px;
  opacity: 0.6;
}
.calendar {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.cal-plot {
  display: grid;
  flex: 1;
  place-items: center;
  min-height: 0;
  padding: 0 12px;
}
.cal-board {
  display: grid;
  grid-template-rows: repeat(7, auto);
  grid-template-columns: repeat(22, 1fr);
  grid-auto-flow: column;
  gap: 2px;
  width: 100%;
}
.cal-cell {
  aspect-ratio: 1;
  border-radius: 2px;
}
.cal-legend {
  flex-shrink: 0;
  width: 40%;
  height: 18px;
  margin: 8px auto 0;
  opacity: 0.6;
}
.tanks {
  display: flex;
  flex-wrap: wrap;
  align-content: safe center;
  justify-content: center;
  gap: 0.35rem 0.75rem;
  height: 100%;
  overflow: hidden;
  padding: 0.25rem 0;
}
.tank {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  width: 3.75rem;
  height: 88px;
}
.tank-body {
  flex: 1;
  width: 100%;
  border-radius: 6px;
}
.tank-label {
  width: 70%;
  height: 0.6rem;
}
.waffle {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  height: 100%;
  padding: 0.25rem 0;
}
.dots {
  display: grid;
  grid-template-columns: repeat(10, 1fr);
  gap: 3px;
  height: min(10rem, 82%);
  max-width: 48%;
  aspect-ratio: 1;
}
.dot {
  aspect-ratio: 1;
  border-radius: 2px;
}
.keys {
  display: flex;
  flex-direction: column;
  gap: 5px;
  width: 8rem;
  max-width: 48%;
}
.key {
  width: 100%;
  height: 18px;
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
  grid-auto-rows: 74px;
  gap: 6px;
  align-content: start;
  height: 100%;
}
.tile {
  border-radius: 4px;
  opacity: 0.8;
}
.number {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 8px 12px;
  align-content: center;
  height: 100%;
  padding: 4px 0;
}
.stat {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 0.4rem;
  height: 66px;
  padding: 6px 12px;
  border-left: 3px solid var(--surface-muted);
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
  height: 100%;
}
.item {
  display: flex;
  flex-shrink: 0;
  flex-direction: column;
  gap: 8px;
  padding: 13px 2px;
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
  display: flex;
  flex-direction: column;
  height: 100%;
}
.image-view {
  flex: 1;
  border-radius: 4px;
}
.image-controls {
  flex-shrink: 0;
  height: 24px;
  margin-top: 6px;
  opacity: 0.6;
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
.map-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.map-total {
  display: flex;
  flex-direction: column;
  gap: 6px;
  height: 42px;
}
.map-key {
  display: flex;
  align-items: center;
  height: 1.05rem;
  margin-top: -4px;
}
.map-overlay > .map-total + .map-key {
  margin-top: 0;
}
.map-key .b {
  width: 3rem;
  height: 0.55rem;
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
