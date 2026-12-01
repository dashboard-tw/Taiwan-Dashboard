<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { formatNumber } from '../../lib/format'
import AnimatedNumber from './AnimatedNumber.vue'

// 數字增加時滾動到新值，旁邊短暫浮出「+增加量」，像新聞台的開票跑數字。
// 增加量只是視覺提示，不給輔助科技讀，避免每次更新都被打斷。
const props = defineProps<{ value: number | null; decimals?: number }>()

const delta = ref(0)
const key = ref(0)
let timer = 0

watch(
  () => props.value,
  (now, before) => {
    if (now == null || before == null || now <= before) return
    delta.value = now - before
    key.value++
    clearTimeout(timer)
    timer = window.setTimeout(() => (delta.value = 0), 2200)
  },
)
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <span class="tick"
    ><span v-if="delta > 0" :key="`f${key}`" class="flash" aria-hidden="true"></span
    ><AnimatedNumber :value="value" :decimals="decimals ?? 0" /><span
      v-if="delta > 0"
      :key="`d${key}`"
      class="delta"
      aria-hidden="true"
      >+{{ formatNumber(delta, decimals ?? 0) }}</span
    ></span
  >
</template>

<style scoped>
.tick {
  position: relative;
  z-index: 0;
  display: inline-block;
}
.flash {
  position: absolute;
  inset: -1px -3px;
  z-index: -1;
  border-radius: 3px;
  animation: flash 1.2s ease-out forwards;
}
.delta {
  position: absolute;
  right: 0;
  bottom: 100%;
  color: #1a7f37;
  font-size: 0.75em;
  font-weight: 700;
  white-space: nowrap;
  pointer-events: none;
  animation: rise 2.2s ease-out forwards;
}
@keyframes flash {
  from {
    background: rgb(255 214 0 / 55%);
  }
  to {
    background: transparent;
  }
}
@keyframes rise {
  0% {
    opacity: 0;
    transform: translateY(4px);
  }
  15% {
    opacity: 1;
    transform: translateY(0);
  }
  75% {
    opacity: 1;
  }
  100% {
    opacity: 0;
    transform: translateY(-6px);
  }
}
@media (prefers-reduced-motion: reduce) {
  .flash,
  .delta {
    animation: none;
  }
  .delta {
    display: none;
  }
}
</style>
