<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { ISS, passes, type Pass } from '../../lib/satellites'

const list = ref<Pass[] | null>(null)
const failed = ref(false)
let timer: ReturnType<typeof setInterval> | null = null

const tz = { timeZone: 'Asia/Taipei' } as const

function when(t: number) {
  const d = new Date(t)
  const md = d.toLocaleDateString('zh-TW', { ...tz, month: '2-digit', day: '2-digit' })
  const wd = new Intl.DateTimeFormat('zh-TW', { ...tz, weekday: 'narrow' }).format(d)
  const hm = d.toLocaleTimeString('zh-TW', {
    ...tz,
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
  return `${md}（${wd}）${hm}`
}

async function load() {
  try {
    list.value = await passes(ISS, Date.now(), 72)
    failed.value = false
  } catch {
    failed.value = true
  }
}

onMounted(() => {
  void load()
  timer = setInterval(load, 10 * 60_000)
})
onBeforeUnmount(() => timer && clearInterval(timer))
</script>

<template>
  <div class="passes">
    <p v-if="failed && !list" class="muted center">暫時無法取得資料</p>
    <p v-else-if="list && !list.length" class="muted center">接下來 3 天沒有經過臺灣</p>
    <ul v-else-if="list">
      <li v-for="p in list" :key="p.start">
        <div>
          <strong>{{ when(p.start) }}</strong>
          <p>
            最高仰角 {{ p.maxElevation }} 度　{{
              Math.max(1, Math.round((p.end - p.start) / 60000))
            }}
            分鐘
          </p>
        </div>
        <span v-if="p.visible" class="badge">看得到</span>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.passes {
  height: 100%;
  overflow-y: auto;
  scrollbar-width: thin;
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 2px;
  border-bottom: 1px solid var(--border);
}
li p {
  margin: 2px 0 0;
  color: var(--text-muted);
  font-size: var(--font-s);
}
strong {
  font-variant-numeric: tabular-nums;
}
.badge {
  flex-shrink: 0;
  padding: 0 0.5rem;
  border: 1px solid #16a34a;
  border-radius: 999px;
  color: #15803d;
  font-size: var(--font-s);
}
.muted {
  margin: 0;
  color: var(--text-muted);
}
.center {
  display: grid;
  place-items: center;
  height: 100%;
}
</style>
