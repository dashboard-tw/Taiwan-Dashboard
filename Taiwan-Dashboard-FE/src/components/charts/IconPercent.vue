<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { formatNumber } from '../../lib/format'

const props = defineProps<{
  names: [string, string]
  colors: [string, string]
  periods: { label: string; a: number; b: number }[]
  decimals: number
  unit: string
  label: string
}>()

const TOTAL = 50
const picked = ref(0)
watch(
  () => props.periods.length,
  () => (picked.value = 0),
)
const period = computed(() => props.periods[picked.value] ?? props.periods[0])
const sum = computed(() => (period.value ? period.value.a + period.value.b : 0))
const shareA = computed(() => (sum.value ? (period.value!.a / sum.value) * 100 : 0))
const filledA = computed(() => Math.round((shareA.value / 100) * TOTAL))
const pct = (v: number) => `${formatNumber(v, v % 1 ? 1 : 0)}`
const summary = computed(() =>
  period.value
    ? `${period.value.label}：${props.names[0]} ${pct(shareA.value)}%，${props.names[1]} ${pct(100 - shareA.value)}%`
    : props.label,
)

const ready = ref(false)
onMounted(() => requestAnimationFrame(() => (ready.value = true)))
</script>

<template>
  <figure v-if="period" class="icon-percent">
    <div class="shares">
      <p v-for="(n, i) in names" :key="n" class="share">
        <span class="name">{{ n }}</span>
        <strong :style="{ color: colors[i] }"
          >{{ pct(i === 0 ? shareA : 100 - shareA) }}<small>%</small></strong
        >
        <span class="count"
          >{{ formatNumber(i === 0 ? period.a : period.b, decimals)
          }}{{ unit ? ` ${unit}` : '' }}</span
        >
      </p>
    </div>
    <div v-if="periods.length > 1" class="periods" role="group" :aria-label="`${label}的期間`">
      <button
        v-for="(p, i) in periods"
        :key="p.label"
        type="button"
        :aria-pressed="i === picked"
        @click="picked = i"
      >
        {{ p.label }}
      </button>
    </div>
    <div class="grid" :class="{ ready }" role="img" :aria-label="summary">
      <svg
        v-for="i in TOTAL"
        :key="`${picked}-${i}`"
        viewBox="0 0 16 24"
        aria-hidden="true"
        :style="{ color: i <= filledA ? colors[0] : colors[1], animationDelay: `${i * 12}ms` }"
      >
        <circle cx="8" cy="4" r="3.6" fill="currentColor" />
        <path d="M3 10.5a5 5 0 0 1 10 0V17h-2.4v7H5.4v-7H3z" fill="currentColor" />
      </svg>
    </div>
  </figure>
</template>

<style scoped>
.icon-percent {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  height: 100%;
  margin: 0;
}
.shares {
  display: flex;
  justify-content: space-around;
}
.share {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin: 0;
}
.name {
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.share strong {
  font-size: 1.5rem;
  font-weight: 600;
  line-height: 1.2;
}
.share small {
  margin-left: 0.1rem;
  font-size: 0.875rem;
}
.count {
  color: var(--text-secondary);
  font-size: 0.75rem;
}
.periods {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.35rem;
}
.periods button {
  padding: 0.1rem 0.5rem;
  border: 1px solid var(--border-strong);
  border-radius: 5px;
  background: transparent;
  color: var(--text-secondary);
  font-size: 0.75rem;
  cursor: pointer;
}
.periods button[aria-pressed='true'] {
  border-color: var(--text-primary);
  background: var(--surface-muted);
  color: var(--text-primary);
}
.grid {
  display: grid;
  flex: 1;
  grid-template-columns: repeat(10, minmax(0, 1fr));
  align-content: center;
  justify-items: center;
  gap: 0.6rem 0.25rem;
  min-height: 0;
}
.grid svg {
  width: 100%;
  max-width: 1.25rem;
  height: auto;
  opacity: 0;
  transform: translateY(0.4rem);
}
.grid.ready svg {
  animation: rise 0.3s ease-out forwards;
}
@keyframes rise {
  to {
    opacity: 1;
    transform: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .grid svg,
  .grid.ready svg {
    opacity: 1;
    transform: none;
    animation: none;
  }
}
</style>
