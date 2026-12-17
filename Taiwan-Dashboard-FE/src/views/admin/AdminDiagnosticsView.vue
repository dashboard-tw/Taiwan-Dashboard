<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  diagnosticRawUrl,
  getDiagnostics,
  type DiagnosticGroup,
  type DiagnosticRow,
} from '../../api/admin'
import { ApiError } from '../../api/client'
import BarRank from '../../components/dash/BarRank.vue'
import { usePageTitle } from '../../composables/usePageTitle'

usePageTitle('App 診斷')

const recent = ref<DiagnosticRow[]>([])
const groups = ref<DiagnosticGroup[]>([])
const loadError = ref('')
const loaded = ref(false)

const crashes = computed(() => recent.value.reduce((n, r) => n + r.crashes, 0))
const hangs = computed(() => recent.value.reduce((n, r) => n + r.hangs, 0))
const byVersion = computed(() => {
  const m = new Map<string, number>()
  for (const g of groups.value) m.set(g.app_version, (m.get(g.app_version) ?? 0) + g.crashes)
  return [...m].map(([label, value]) => ({ label, value })).slice(0, 8)
})
const byModel = computed(() => {
  const m = new Map<string, number>()
  for (const g of groups.value) m.set(g.device_model, (m.get(g.device_model) ?? 0) + g.crashes)
  return [...m]
    .map(([label, value]) => ({ label, value }))
    .sort((a, b) => b.value - a.value)
    .slice(0, 8)
})

onMounted(async () => {
  try {
    const d = await getDiagnostics()
    recent.value = d.recent
    groups.value = d.groups
  } catch (e) {
    loadError.value = e instanceof ApiError ? e.message : '讀取失敗，請再試一次'
  } finally {
    loaded.value = true
  }
})

function time(iso: string) {
  return new Date(iso).toLocaleString('zh-TW', {
    timeZone: 'Asia/Taipei',
    hour12: false,
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function size(n: number) {
  return n < 1024 ? `${n} B` : `${(n / 1024).toFixed(1)} KB`
}
</script>

<template>
  <div>
    <h1 class="page-title"><span class="mi" aria-hidden="true">bug_report</span>App 診斷</h1>
    <p v-if="loadError" class="notice bad" role="alert">{{ loadError }}</p>

    <div class="grid">
      <div class="stat s4">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">description</span>報告</span
        >
        <span class="stat-value">{{ recent.length }}<small>份</small></span>
      </div>
      <div class="stat s4" :class="{ hot: crashes > 0 }">
        <span class="stat-label"><span class="chip mi" aria-hidden="true">error</span>當機</span>
        <span class="stat-value">{{ crashes }}<small>次</small></span>
      </div>
      <div class="stat s4">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">hourglass_top</span>卡頓</span
        >
        <span class="stat-value">{{ hangs }}<small>次</small></span>
      </div>
    </div>

    <div class="grid">
      <section class="panel s6">
        <div class="panel-head"><h2>各版本的當機</h2></div>
        <BarRank :items="byVersion" unit="次" />
      </section>
      <section class="panel s6">
        <div class="panel-head"><h2>各型號的當機</h2></div>
        <BarRank :items="byModel" unit="次" />
      </section>
    </div>

    <section class="card block" aria-labelledby="diag-recent">
      <h2 id="diag-recent">最近的報告</h2>
      <table class="wide-table always">
        <thead>
          <tr>
            <th>時間</th>
            <th>種類</th>
            <th>版本</th>
            <th>系統</th>
            <th>型號</th>
            <th>當機</th>
            <th>卡頓</th>
            <th><span class="visually-hidden">下載</span></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in recent" :key="r.id">
            <td>{{ time(r.created_at) }}</td>
            <td>{{ r.kind === 'diagnostic' ? '診斷' : '效能' }}</td>
            <td>{{ r.app_version }}</td>
            <td>{{ r.os_version }}</td>
            <td>{{ r.device_model }}</td>
            <td :class="{ bad: r.crashes > 0 }">{{ r.crashes }}</td>
            <td>{{ r.hangs }}</td>
            <td>
              <a :href="diagnosticRawUrl(r.id)" download>下載 {{ size(r.size) }}</a>
            </td>
          </tr>
          <tr v-if="loaded && recent.length === 0">
            <td colspan="8" class="muted">還沒有報告</td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
</template>

<style scoped>
.hot {
  --tone: #ed5a5a;
}
.grid > .panel {
  margin: 0;
}
.wide-table {
  overflow-x: auto;
}
</style>
