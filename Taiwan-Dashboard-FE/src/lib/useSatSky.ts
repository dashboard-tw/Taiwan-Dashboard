// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { onBeforeUnmount, onMounted, ref } from 'vue'
import { sky, type SkySat } from './satellites'

const INTERVAL = 5000

const list = ref<SkySat[] | null>(null)
const failed = ref(false)
let users = 0
let timer: ReturnType<typeof setInterval> | null = null
let busy = false

async function tick() {
  if (busy || document.hidden) return
  busy = true
  try {
    list.value = await sky(Date.now())
    failed.value = false
  } catch {
    failed.value = true
  } finally {
    busy = false
  }
}

// useSatSky 讓同一頁的卡片共用一份臺灣上空衛星的計算結果
export function useSatSky() {
  onMounted(() => {
    users++
    if (users === 1) {
      void tick()
      timer = setInterval(tick, INTERVAL)
    }
  })
  onBeforeUnmount(() => {
    users--
    if (users === 0 && timer) {
      clearInterval(timer)
      timer = null
    }
  })
  return { list, failed }
}
