// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { computed, readonly, ref } from 'vue'
import { getComponentData } from '../api/client'
import type { Series } from '../api/types'

// 選舉期間（投票日當天到隔天）側邊欄顯示選舉專區，跟颱風專區同一種做法
const CHECK_MS = 60_000

const name = ref<string | null>(null)
const loaded = ref(false)
let started = false

async function check() {
  try {
    const r = await getComponentData('vote-active', 'data', {}, true)
    const first = (r.data as Series[])[0]?.data?.[0]
    name.value = first ? String(first.x) : null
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

export function useElectionAlert() {
  start()
  const active = computed(() => !!name.value)
  return { active, name: readonly(name), loaded: readonly(loaded) }
}
