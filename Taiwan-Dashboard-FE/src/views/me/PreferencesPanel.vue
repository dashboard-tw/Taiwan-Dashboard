<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiError, getDashboard } from '../../api/client'
import type { ComponentInfo } from '../../api/types'
import { useCatalog } from '../../stores/catalog'
import { usePreferences } from '../../stores/preferences'

const catalog = useCatalog()
const prefs = usePreferences()
const cards = ref<ComponentInfo[]>([])
const county = ref('')
const shown = ref<string[]>([])
const busy = ref(false)
const notice = ref<{ ok: boolean; text: string } | null>(null)

function reset() {
  county.value = prefs.county ?? ''
  shown.value = cards.value.map((c) => c.slug).filter((s) => !prefs.hidden.has(s))
}

onMounted(async () => {
  await Promise.all([catalog.load(), prefs.load()])
  try {
    cards.value = (await getDashboard('home')).components
  } catch {
    cards.value = []
  }
  reset()
})

async function save() {
  busy.value = true
  notice.value = null
  const hidden = [
    ...[...prefs.hidden].filter((s) => !cards.value.some((c) => c.slug === s)),
    ...cards.value.map((c) => c.slug).filter((s) => !shown.value.includes(s)),
  ]
  try {
    await prefs.save({ county_code: county.value || null, hidden_topics: hidden })
    notice.value = { ok: true, text: '已儲存' }
  } catch (e) {
    if (e instanceof ApiError && e.code === 'conflict') {
      await prefs.load(true)
      reset()
      notice.value = { ok: false, text: '設定已經在其他裝置改過。已載入最新的設定，請再改一次。' }
    } else {
      notice.value = { ok: false, text: e instanceof ApiError ? e.message : '儲存失敗，請再試一次' }
    }
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="panel">
    <div class="panel-head"><h2>App 首頁設定</h2></div>
    <p class="muted small">這些設定只用在 App。</p>
    <form class="prefs" @submit.prevent="save">
      <label class="field">
        <span>我的縣市</span>
        <select v-model="county" class="input">
          <option value="">不指定</option>
          <option v-for="c in catalog.counties" :key="c.code" :value="c.code">{{ c.name }}</option>
        </select>
      </label>
      <fieldset v-if="cards.length" class="topics">
        <legend>首頁主題</legend>
        <label v-for="c in cards" :key="c.slug" class="check">
          <input v-model="shown" type="checkbox" :value="c.slug" />{{ c.name }}
        </label>
      </fieldset>
      <div class="actions">
        <button type="submit" class="btn-highlight" :disabled="busy">儲存</button>
        <span v-if="notice" :class="notice.ok ? 'ok small' : 'warn small'" role="status">{{
          notice.text
        }}</span>
      </div>
    </form>
  </section>
</template>

<style scoped>
.prefs {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-width: 20em;
  font-size: 0.875rem;
}
.topics {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(12em, 1fr));
  gap: 0.375rem 1rem;
  margin: 0;
  padding: 0.5rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  font-size: 0.875rem;
}
.topics legend {
  padding: 0 4px;
  color: var(--text-muted);
}
.check {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
}
.actions {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}
</style>
