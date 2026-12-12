<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { API_LIMITS } from '../../lib/apiLimits'
import { computed, onMounted, ref } from 'vue'
import { getApiClients, type ApiClientsState } from '../../api/me'
import type { MyApp } from '../../api/apps'
import MyApps from '../../components/MyApps.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import './me.css'

usePageTitle('我的應用')

const state = ref<ApiClientsState | null>(null)
async function load() {
  try {
    state.value = await getApiClients()
  } catch {}
}
onMounted(load)

const apps = ref<MyApp[]>([])

const MB = 1024 * 1024
const { free: FREE, partner: PARTNER } = API_LIMITS
const size = (b: number) =>
  b >= 1024 * MB ? `${+(b / 1024 / MB).toFixed(1)} GB` : `${Math.round(b / MB)} MB`
const rows = computed(() => {
  const f =
    (state.value?.tier === 'free' ? state.value.limits : null) ??
    ({ PerDay: FREE.perDay, PerMinute: FREE.perMinute, BytesPerDay: FREE.mbPerDay * MB } as const)
  const p = state.value?.partner_limits ?? {
    PerDay: PARTNER.perDay,
    PerMinute: PARTNER.perMinute,
    BytesPerDay: PARTNER.mbPerDay * MB,
  }
  return [
    {
      label: '每天次數',
      free: f.PerDay.toLocaleString(),
      partner: p.PerDay.toLocaleString(),
      pct: (f.PerDay / p.PerDay) * 100,
    },
    {
      label: '每分鐘次數',
      free: String(f.PerMinute),
      partner: String(p.PerMinute),
      pct: (f.PerMinute / p.PerMinute) * 100,
    },
    {
      label: '每天流量',
      free: size(f.BytesPerDay),
      partner: size(p.BytesPerDay),
      pct: (f.BytesPerDay / p.BytesPerDay) * 100,
    },
  ]
})
const isPartner = computed(() => state.value?.tier === 'partner')
const hasClient = computed(() => (state.value ? state.value.clients.length > 0 : null))

const counts = computed(() => ({
  total: apps.value.length,
  live: apps.value.filter((a) => a.published && a.status !== 'removed').length,
  pending: apps.value.filter((a) => a.status === 'pending').length,
  rejected: apps.value.filter((a) => a.status === 'rejected').length,
}))
</script>

<template>
  <div class="page me">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">apps</span>我的應用</h1>
      <div class="tools">
        <RouterLink to="/showcase/app">應用活化</RouterLink>
      </div>
    </div>

    <div class="grid">
      <MyApps class="s8" :has-client="hasClient" @changed="load" @apps="apps = $event" />

      <div class="s4 stack">
        <div class="minis">
          <div class="stat">
            <span class="stat-label"><span class="chip mi" aria-hidden="true">apps</span>申請</span>
            <span class="stat-value">{{ counts.total }}</span>
          </div>
          <div class="stat tone-2">
            <span class="stat-label"
              ><span class="chip mi" aria-hidden="true">check_circle</span>上架中</span
            >
            <span class="stat-value">{{ counts.live }}</span>
          </div>
          <div class="stat tone-3">
            <span class="stat-label"
              ><span class="chip mi" aria-hidden="true">hourglass_top</span>審核中</span
            >
            <span class="stat-value">{{ counts.pending }}</span>
          </div>
          <div class="stat tone-5">
            <span class="stat-label"
              ><span class="chip mi" aria-hidden="true">error</span>未通過</span
            >
            <span class="stat-value">{{ counts.rejected }}</span>
          </div>
        </div>

        <section class="panel">
          <div class="panel-head">
            <h2>額度</h2>
            <span class="badge">{{ isPartner ? '目前：合作額度' : '目前：一般額度' }}</span>
          </div>
          <ul class="quota">
            <li v-for="r in rows" :key="r.label">
              <div class="quota-row">
                <span class="muted">{{ r.label }}</span>
                <span
                  >{{ r.free }} → <strong>{{ r.partner }}</strong></span
                >
              </div>
              <span class="meter"
                ><span :style="{ width: `${isPartner ? 100 : r.pct}%` }"></span
              ></span>
            </li>
          </ul>
          <p class="muted small">應用上架後額度自動提高，下架後恢復一般額度。</p>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.page .stack {
  align-self: start;
}
.quota {
  margin: 0 0 0.75rem;
  padding: 0;
  list-style: none;
}
.quota li + li {
  margin-top: 0.875rem;
}
.quota-row {
  display: flex;
  justify-content: space-between;
  gap: 0.5rem;
  font-variant-numeric: tabular-nums;
}
.quota-row strong {
  color: var(--accent);
}
.quota .meter {
  display: block;
  margin-top: 6px;
  --tone: var(--accent);
}
</style>
