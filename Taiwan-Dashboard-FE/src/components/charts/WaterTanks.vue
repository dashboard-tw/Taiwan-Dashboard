<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useSeen } from '../../composables/useSeen'
import { formatNumber } from '../../lib/format'
import AnimatedNumber from './AnimatedNumber.vue'

const props = defineProps<{
  items: { label: string; value: number | null }[]
  decimals: number
  unit: string
  label: string
}>()

const MAX_ITEMS = 8
const RISE_MS = 1200
const STAGGER_MS = 60

const reduced =
  typeof window !== 'undefined' && !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches

function tankColor(v: number): string {
  if (v < 20) return '#dc2626'
  if (v < 50) return '#f59e0b'
  if (v < 80) return '#3b82f6'
  return '#1d4ed8'
}

const tanks = computed(() =>
  props.items.slice(0, MAX_ITEMS).map((it) => {
    const v = it.value !== null && Number.isFinite(it.value) ? it.value : null
    return {
      label: it.label,
      short: it.label.replace(/水庫$/, ''),
      value: v,
      level: v === null ? 0 : Math.min(Math.max(v, 0), 100),
      color: v === null ? 'transparent' : tankColor(v),
    }
  }),
)

const withUnit = (text: string) =>
  props.unit ? `${text}${props.unit === '%' ? '' : ' '}${props.unit}` : text

function describe(it: { label: string; value: number | null }): string {
  const head = props.label ? `${it.label} ${props.label}` : it.label
  if (it.value === null) return `${head} 沒有資料`
  const decimals = Number.isInteger(it.value) ? 0 : props.decimals
  return `${head} ${withUnit(formatNumber(it.value, decimals))}`
}

const risen = ref(reduced)
const intro = ref(!reduced)
let frame = 0
let introTimer: number | undefined

const root = ref<HTMLElement | null>(null)
const seen = useSeen(root)

watch(
  seen,
  () => {
    if (reduced || !seen.value) return
    const raf = typeof requestAnimationFrame === 'undefined' ? null : requestAnimationFrame
    if (!raf) {
      risen.value = true
      intro.value = false
      return
    }
    frame = raf(() => {
      frame = raf(() => (risen.value = true))
    })
    introTimer = window.setTimeout(
      () => (intro.value = false),
      RISE_MS + MAX_ITEMS * STAGGER_MS + 100,
    )
  },
  { flush: 'sync' },
)
onBeforeUnmount(() => {
  if (typeof cancelAnimationFrame !== 'undefined') cancelAnimationFrame(frame)
  window.clearTimeout(introTimer)
})
</script>

<template>
  <ul ref="root" class="tanks" :class="{ intro }" :aria-label="label">
    <li v-for="(t, i) in tanks" :key="t.label" :style="{ '--i': i }">
      <span class="visually-hidden">{{ describe(t) }}</span>
      <span class="value" aria-hidden="true"
        ><AnimatedNumber
          :value="risen || t.value === null ? t.value : 0"
          :decimals="decimals"
        /><small v-if="unit && t.value !== null">{{
          unit === '%' ? unit : ` ${unit}`
        }}</small></span
      >
      <span class="tank" :class="{ empty: t.value === null }" aria-hidden="true">
        <span
          class="water"
          :style="{
            background: t.color,
            transform: `translateY(${100 - (risen ? t.level : 0)}%)`,
          }"
        >
          <svg class="wave" viewBox="0 0 48 6" preserveAspectRatio="none">
            <path d="M0 3 Q6 0.5 12 3 T24 3 T36 3 T48 3" />
          </svg>
        </span>
      </span>
      <span class="name" aria-hidden="true">{{ t.short }}</span>
    </li>
  </ul>
</template>

<style scoped>
.tanks {
  display: flex;
  flex-wrap: wrap;
  align-content: safe center;
  justify-content: center;
  gap: 0.35rem 0.75rem;
  height: 100%;
  margin: 0;
  padding: 0.25rem 0;
  overflow-y: auto;
  scrollbar-width: thin;
  list-style: none;
}
.tanks li {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.2rem;
  width: 3.75rem;
}
.value {
  color: var(--text-primary);
  font-size: var(--font-ms);
  font-weight: 600;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.value small {
  color: var(--text-muted);
  font-size: var(--font-s);
  font-weight: 400;
}
.tank {
  position: relative;
  box-sizing: border-box;
  width: 2.6rem;
  height: 2.9rem;
  overflow: hidden;
  isolation: isolate;
  border: 2px solid var(--border-strong);
  border-radius: 0.4rem 0.4rem 0.7rem 0.7rem;
  background: color-mix(in srgb, var(--surface-muted) 55%, var(--surface));
}
.tank::after {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  width: 0.4rem;
  background: repeating-linear-gradient(
    to top,
    transparent 0 calc(25% - 1px),
    color-mix(in srgb, var(--text-muted) 45%, transparent) calc(25% - 1px) 25%
  );
  content: '';
}
.tank.empty {
  border-style: dashed;
}
.water {
  position: absolute;
  inset: 0;
  transition: transform 1.2s cubic-bezier(0.22, 1, 0.36, 1);
}
.tanks.intro .water {
  transition-delay: calc(var(--i) * 60ms);
}
.wave {
  position: absolute;
  top: 0.2rem;
  left: 0;
  width: 100%;
  height: 0.375rem;
  fill: none;
  stroke: var(--surface);
  stroke-width: 1.2;
  stroke-opacity: 0.45;
  vector-effect: non-scaling-stroke;
}
.name {
  max-width: 100%;
  color: var(--text-secondary);
  font-size: var(--font-s);
  line-height: 1.3;
  text-align: center;
  overflow-wrap: anywhere;
}
@media (prefers-reduced-motion: reduce) {
  .water {
    transition: none;
  }
}
</style>
