<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import type { SkeletonKind } from '../../lib/chartKind'
import ChartSkeleton from './ChartSkeleton.vue'

withDefaults(defineProps<{ kind?: SkeletonKind }>(), { kind: 'hbar' })
</script>

<template>
  <div class="info-skeleton" role="status" aria-label="載入中">
    <div class="left">
      <span class="skeleton title"></span>
      <span class="skeleton sub"></span>
      <span class="skeleton city"></span>
      <div class="chart"><ChartSkeleton :kind="kind" /></div>
    </div>
    <div class="right">
      <span class="skeleton heading"></span>
      <span
        v-for="w in [100, 96, 88, 60]"
        :key="w"
        class="skeleton line"
        :style="{ width: `${w}%` }"
      ></span>
      <span class="skeleton heading"></span>
      <span
        v-for="w in [100, 70]"
        :key="`b${w}`"
        class="skeleton line"
        :style="{ width: `${w}%` }"
      ></span>
      <span class="skeleton heading"></span>
      <div class="history"><ChartSkeleton kind="line" /></div>
      <div class="buttons">
        <span class="skeleton button"></span>
        <span class="skeleton button"></span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.info-skeleton {
  display: grid;
  gap: var(--font-ms);
  width: min(51.25rem, 100%);
  padding: var(--font-m);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
}
@media (min-width: 51.25em) {
  .info-skeleton {
    grid-template-columns: 3fr 2fr;
    height: 27.5rem;
  }
  .right {
    padding-left: var(--font-ms);
    border-left: 1px solid var(--border);
  }
}
:root[data-font] .info-skeleton {
  grid-template-columns: none;
  height: auto;
}
:root[data-font] .right {
  padding-left: 0;
  border-left: 0;
}
@media (min-width: 64em) {
  :root[data-font='large'] .info-skeleton {
    grid-template-columns: 3fr 2fr;
    height: 27.5rem;
  }
  :root[data-font='large'] .right {
    padding-left: var(--font-ms);
    border-left: 1px solid var(--border);
  }
}
@media (min-width: 77em) {
  :root[data-font='xlarge'] .info-skeleton {
    grid-template-columns: 3fr 2fr;
    height: 27.5rem;
  }
  :root[data-font='xlarge'] .right {
    padding-left: var(--font-ms);
    border-left: 1px solid var(--border);
  }
}
.left,
.right {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-height: 0;
}
.title {
  width: 50%;
  height: 1.1rem;
}
.sub {
  width: 30%;
  height: 0.65rem;
}
.city {
  width: 2.2rem;
  height: 0.9rem;
}
.chart {
  flex: 1;
  min-height: 260px;
  padding-top: 8px;
}
.heading {
  width: 40%;
  height: 0.9rem;
  margin-top: 6px;
}
.line {
  height: 0.6rem;
}
.history {
  height: 120px;
}
.buttons {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: auto;
}
.button {
  width: 3.5rem;
  height: 1.4rem;
}
</style>
