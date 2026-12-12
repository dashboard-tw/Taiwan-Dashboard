/*
 * 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
 * Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
 * SPDX-License-Identifier: AGPL-3.0-only
 */

import { computed, ref } from 'vue'
import { getApiClients, getOAuthApps, type ApiClientsState } from '../api/me'

const state = ref<ApiClientsState | null>(null)
const error = ref('')
const aiTools = ref<number | null>(null)

export const MB = 1024 * 1024

export function mb(bytes: number) {
  return bytes >= 100 * MB ? Math.round(bytes / MB).toString() : (bytes / MB).toFixed(1)
}

export function time(iso: string | null | undefined) {
  if (!iso) return '尚未使用'
  return new Date(iso).toLocaleString('zh-TW', {
    timeZone: 'Asia/Taipei',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}

export function useApiClients() {
  async function load() {
    try {
      state.value = await getApiClients()
      error.value = ''
    } catch {
      error.value = '無法載入 API 憑證，請重新整理。'
    }
  }
  async function loadAiTools() {
    try {
      aiTools.value = (await getOAuthApps()).length
    } catch {
      aiTools.value = null
    }
  }

  const clients = computed(() => state.value?.clients ?? [])
  const limits = computed(
    () => state.value?.limits ?? { PerDay: 600, PerMinute: 30, BytesPerDay: 300 * MB },
  )
  const dev = computed(() => !!state.value?.dev)
  const maxClients = computed(() => state.value?.max_clients ?? 3)
  const survey = computed(() => state.value?.survey ?? null)
  const surveyCurrent = computed(
    () =>
      dev.value || (!!survey.value && survey.value.terms_version === state.value?.terms_version),
  )

  const totals = computed(() => {
    const u = state.value?.usage ?? []
    return {
      requests: u.reduce((a, d) => a + d.requests, 0),
      bytes: u.reduce((a, d) => a + d.bytes, 0),
      rejected: u.reduce((a, d) => a + (d.rejected ?? 0), 0),
      prev: state.value?.usage_prev_total ?? 0,
    }
  })
  const keyTotals = computed(() => {
    const sums = new Map<number, { requests: number; bytes: number; rejected: number }>()
    for (const u of state.value?.usage_by_key ?? []) {
      const t = sums.get(u.key_id) ?? { requests: 0, bytes: 0, rejected: 0 }
      t.requests += u.requests
      t.bytes += u.bytes
      t.rejected += u.rejected
      sums.set(u.key_id, t)
    }
    return clients.value.map((c) => ({
      id: c.id,
      name: c.name,
      enabled: c.enabled,
      ...(sums.get(c.id) ?? { requests: 0, bytes: 0, rejected: 0 }),
    }))
  })
  const toolTotals = computed(() => {
    const sums = new Map<string, number>()
    for (const u of state.value?.mcp_usage ?? [])
      sums.set(u.tool, (sums.get(u.tool) ?? 0) + u.calls)
    return [...sums].map(([tool, calls]) => ({ tool, calls })).sort((a, b) => b.calls - a.calls)
  })

  return {
    state,
    error,
    aiTools,
    load,
    loadAiTools,
    clients,
    limits,
    dev,
    maxClients,
    survey,
    surveyCurrent,
    totals,
    keyTotals,
    toolTotals,
  }
}
