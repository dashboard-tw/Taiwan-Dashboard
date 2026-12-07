<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

const props = defineProps<{
  axes: { label: string; a: number; b: number }[]
  nameA: string
  nameB: string
}>()

const C = 130
const R = 92
const n = computed(() => props.axes.length)
function point(i: number, score: number): [number, number] {
  const ang = -Math.PI / 2 + (i / n.value) * Math.PI * 2
  const r = (score / 100) * R
  return [C + Math.cos(ang) * r, C + Math.sin(ang) * r]
}
const rings = [25, 50, 75, 100]
function ring(score: number): string {
  return props.axes.map((_, i) => point(i, score).join(',')).join(' ')
}
const polyA = computed(() => props.axes.map((x, i) => point(i, x.a).join(',')).join(' '))
const polyB = computed(() => props.axes.map((x, i) => point(i, x.b).join(',')).join(' '))
function labelPos(i: number) {
  const [x, y] = point(i, 122)
  const anchor = Math.abs(x - C) < 6 ? 'middle' : x > C ? 'start' : 'end'
  return { x, y: y + 4, anchor }
}
const summary = computed(() =>
  props.axes
    .map((x) => `${x.label}：${props.nameA} ${Math.round(x.a)}，${props.nameB} ${Math.round(x.b)}`)
    .join('。'),
)

const ready = ref(false)
onMounted(() => requestAnimationFrame(() => (ready.value = true)))
</script>

<template>
  <figure class="radar">
    <svg viewBox="0 0 260 260" :class="{ ready }" role="img" :aria-label="summary">
      <polygon v-for="r in rings" :key="r" :points="ring(r)" class="ring" />
      <line
        v-for="(x, i) in axes"
        :key="x.label"
        :x1="C"
        :y1="C"
        :x2="point(i, 100)[0]"
        :y2="point(i, 100)[1]"
        class="spoke"
      />
      <polygon :points="polyB" class="shape b" />
      <polygon :points="polyA" class="shape a" />
      <text
        v-for="(x, i) in axes"
        :key="`t${x.label}`"
        :x="labelPos(i).x"
        :y="labelPos(i).y"
        :text-anchor="labelPos(i).anchor"
      >
        {{ x.label }}
      </text>
    </svg>
    <figcaption>
      <span><i class="a"></i>{{ nameA }}</span>
      <span><i class="b"></i>{{ nameB }}</span>
      <span>越外圈越好</span>
    </figcaption>
  </figure>
</template>

<style scoped>
.radar {
  margin: 0;
}
svg {
  display: block;
  width: 100%;
  max-width: 22rem;
  margin: 0 auto;
  overflow: visible;
  font-size: 0.625rem;
}
.ring {
  fill: none;
  stroke: var(--border);
}
.spoke {
  stroke: var(--border);
}
.shape {
  stroke-width: 2;
  transform-origin: 130px 130px;
  transform: scale(0);
  transition: transform 0.6s ease-out;
}
.shape.b {
  transition-delay: 0.15s;
}
.ready .shape {
  transform: scale(1);
}
.shape.a {
  fill: color-mix(in srgb, var(--accent) 22%, transparent);
  stroke: var(--accent);
}
.shape.b {
  fill: color-mix(in srgb, var(--warning-text) 22%, transparent);
  stroke: var(--warning-text);
}
text {
  fill: var(--text-secondary);
}
figcaption {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 1rem;
  justify-content: center;
  margin-top: 0.4rem;
  color: var(--text-muted);
  font-size: var(--font-s);
}
figcaption i {
  display: inline-block;
  width: 0.7rem;
  height: 0.7rem;
  margin-right: 0.3rem;
  vertical-align: -1px;
  border-radius: 2px;
}
figcaption i.a {
  background: var(--accent);
}
figcaption i.b {
  background: var(--warning-text);
}
@media (prefers-reduced-motion: reduce) {
  .shape {
    transform: none;
    transition: none;
  }
}
</style>
