// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { computed, readonly, ref } from 'vue'
import { getComponentData } from '../api/client'
import type { Series } from '../api/types'

// 強震、海嘯警報、大豪雨這類重大警報期間，側邊欄顯示警報專區，跟颱風專區同一種做法
const CHECK_MS = 60_000

const alerts = ref<string[]>([])
const loaded = ref(false)
let started = false
let testing = false

// 警報測試頁用：只改這個分頁的畫面，重新整理就恢復
export function setTestAlerts(list: string[] | null) {
  testing = list !== null
  alerts.value = list ?? []
  if (!testing) void check()
}

async function check() {
  if (testing) return
  try {
    const r = await getComponentData('disaster-active', 'data', {}, true)
    alerts.value = ((r.data as Series[])[0]?.data ?? []).map((p) => String(p.x))
  } catch {
  } finally {
    loaded.value = true
  }
}

function start() {
  if (started || typeof window === 'undefined') return
  started = true
  void check()
  window.setInterval(() => {
    if (document.visibilityState === 'visible') void check()
  }, CHECK_MS)
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') void check()
  })
}

export function useDisasterAlert() {
  start()
  const active = computed(() => alerts.value.length > 0)
  // 每則的格式是「強震｜…」，取前段當摘要
  const detail = computed(() => [...new Set(alerts.value.map((a) => a.split('｜')[0]))].join('、'))
  return { active, detail, items: readonly(alerts), loaded: readonly(loaded) }
}
