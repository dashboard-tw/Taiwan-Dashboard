<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useSeen } from '../../composables/useSeen'
import { formatNumber } from '../../lib/format'
import { levelIn, type Level } from '../../lib/levels'

const props = defineProps<{
  labels: string[]
  values: (number | null)[]
  levels: Level[]
  decimals: number
  unit: string
  label: string
}>()

const cuts = computed(() =>
  props.levels.map((l) => l.min).filter((m) => Number.isFinite(m) && m > 0),
)
const top = computed(() => {
  const vs = props.values.filter((v): v is number => v !== null)
  const lastCut = cuts.value[cuts.value.length - 1] ?? 0
  const hi = Math.max(lastCut * 1.5, ...vs.map((v) => v * 1.1))
  const step = 10 ** Math.floor(Math.log10(hi || 1))
  return Math.ceil(hi / step) * step
})
const pct = (v: number) => `${Math.max(0, Math.min(100, (v / top.value) * 100))}%`

const bands = computed(() =>
  props.levels.map((l, i) => {
    const from = Math.max(0, Number.isFinite(l.min) ? l.min : 0)
    const to = props.levels[i + 1]?.min ?? top.value
    return {
      left: pct(from),
      width: `calc(${pct(Math.min(to, top.value))} - ${pct(from)})`,
      color: l.color,
    }
  }),
)

const rows = computed(() =>
  props.labels.map((label, i) => {
    const v = props.values[i] ?? null
    const lv = v === null ? null : levelIn(props.levels, v)
    return { label, v, level: lv }
  }),
)

function fmt(v: number | null): string {
  return v === null ? '—' : `${formatNumber(v, props.decimals)}${props.unit}`
}

const root = ref<HTMLElement | null>(null)
const ready = useSeen(root)
</script>

<template>
  <div ref="root" class="threshold" :class="{ ready }">
    <div class="axis" aria-hidden="true">
      <span v-for="c in cuts" :key="c" :style="{ left: pct(c) }"
        >{{ formatNumber(c, 0) }}{{ unit }}</span
      >
    </div>
    <ul :aria-label="label">
      <li v-for="(r, i) in rows" :key="r.label">
        <span class="name">{{ r.label }}</span>
        <span class="track">
          <i
            v-for="(b, bi) in bands"
            :key="bi"
            class="band"
            :style="{ left: b.left, width: b.width, background: b.color }"
          ></i>
          <i v-for="c in cuts" :key="c" class="cut" :style="{ left: pct(c) }"></i>
          <i
            v-if="r.v !== null"
            class="bar"
            :style="{
              width: pct(r.v),
              background: r.level?.color,
              transitionDelay: `${i * 40}ms`,
            }"
          ></i>
        </span>
        <span class="val" :style="{ color: r.level?.color }">{{ fmt(r.v) }}</span>
        <span class="visually-hidden">{{ r.level?.label }}</span>
      </li>
    </ul>
    <p class="legend">
      <span v-for="l in levels" :key="l.label"
        ><i :style="{ background: l.color }"></i>{{ l.label }}</span
      >
    </p>
  </div>
</template>

<style scoped>
.threshold {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow-y: auto;
  scrollbar-width: thin;
  font-size: 0.75rem;
}
.axis {
  position: relative;
  height: 1rem;
  margin: 0 3.6rem 0 3.4rem;
  color: var(--text-muted);
  font-size: 0.6875rem;
}
.axis span {
  position: absolute;
  transform: translateX(-50%);
  white-space: nowrap;
}
ul {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: grid;
  grid-template-columns: 3rem 1fr 3.2rem;
  gap: 0.4rem;
  align-items: center;
}
.name {
  color: var(--text-secondary);
  text-align: right;
  white-space: nowrap;
}
.track {
  position: relative;
  height: 0.9rem;
  border-radius: 3px;
  overflow: hidden;
  background: var(--surface-muted);
}
.band {
  position: absolute;
  top: 0;
  bottom: 0;
  opacity: 0.16;
}
.cut {
  position: absolute;
  top: -2px;
  bottom: -2px;
  width: 1px;
  background: var(--text-muted);
  opacity: 0.6;
}
.bar {
  position: absolute;
  top: 0.2rem;
  bottom: 0.2rem;
  left: 0;
  max-width: 0;
  border-radius: 2px;
  transition: max-width 0.7s ease-out;
}
.ready .bar {
  max-width: 100%;
}
.val {
  font-variant-numeric: tabular-nums;
  font-weight: 700;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 0.8rem;
  justify-content: center;
  margin: 8px 0 0;
  color: var(--text-muted);
  font-size: 0.6875rem;
}
.legend i {
  display: inline-block;
  width: 0.6rem;
  height: 0.6rem;
  margin-right: 0.25rem;
  vertical-align: -1px;
  border-radius: 2px;
}
@media (prefers-reduced-motion: reduce) {
  .bar {
    max-width: 100%;
    transition: none;
  }
}
</style>
