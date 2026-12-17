<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { getDevices, type Device } from '../../api/me'
import { usePageTitle } from '../../composables/usePageTitle'
import { usePreferences } from '../../stores/preferences'
import BrandIcon from '../../components/BrandIcon.vue'
import PreferencesPanel from './PreferencesPanel.vue'
import './me.css'

usePageTitle('App 設定')
const prefs = usePreferences()
const devices = ref<Device[] | null>(null)
const apps = computed(() =>
  (devices.value ?? []).filter(
    (d) => d.user_agent === 'iPhone App' || d.user_agent === 'Android App',
  ),
)
onMounted(async () => {
  await prefs.load(true)
  if (!prefs.appLinked) return
  try {
    devices.value = await getDevices()
  } catch {
    devices.value = []
  }
})
const fmt = new Intl.DateTimeFormat('zh-TW', {
  timeZone: 'Asia/Taipei',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
})
function when(iso: string | null) {
  return iso ? fmt.format(new Date(iso)) : '—'
}
</script>

<template>
  <div class="page me">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">smartphone</span>App 設定</h1>
    </div>

    <div v-if="!prefs.loaded" class="panel welcome" aria-busy="true" />

    <section v-else-if="!prefs.appLinked" class="panel welcome">
      <span class="mi big" aria-hidden="true">install_mobile</span>
      <div class="body">
        <h2>歡迎使用臺灣儀表板 App</h2>
        <p>在手機上看天氣、空氣品質和水情，也可以收到所在縣市的通知。</p>
        <p class="muted">在 App 裡用這個帳號登入後，這裡就會出現 App 的設定。</p>
        <div class="stores">
          <a v-if="prefs.stores.appStore" class="store" :href="prefs.stores.appStore">
            <BrandIcon name="apple" />App Store 下載
          </a>
          <span v-else class="store off"><BrandIcon name="apple" />App Store 即將推出</span>
          <a v-if="prefs.stores.playStore" class="store" :href="prefs.stores.playStore">
            <BrandIcon name="googleplay" />Google Play 下載
          </a>
          <span v-else class="store off"><BrandIcon name="googleplay" />Google Play 即將推出</span>
        </div>
      </div>
    </section>

    <div v-else class="split">
      <PreferencesPanel />
      <section class="panel">
        <div class="panel-head">
          <h2>登入的 App</h2>
          <div class="actions">
            <RouterLink to="/me/devices" class="btn">管理登入裝置</RouterLink>
          </div>
        </div>
        <p v-if="devices && !apps.length" class="muted">目前沒有登入中的 App。</p>
        <ul v-else class="apps">
          <li v-for="d in apps" :key="d.id">
            <span class="mi" aria-hidden="true">smartphone</span>
            <span class="name">{{ d.user_agent }}</span>
            <span class="muted small">最後使用 {{ when(d.last_seen_at ?? d.created_at) }}</span>
          </li>
        </ul>
      </section>
    </div>
  </div>
</template>

<style scoped>
.apps {
  margin: 0;
  padding: 0;
  list-style: none;
}
.apps li {
  display: grid;
  grid-template-columns: auto 1fr;
  column-gap: 0.75rem;
  padding: 0.75rem 0;
  border-top: 1px solid var(--border);
}
.apps li:first-child {
  border-top: 0;
}
.apps .mi {
  grid-row: span 2;
  align-self: center;
  font-size: 1.75rem;
  color: var(--accent);
}
.apps .name {
  font-weight: 500;
}
.welcome {
  display: flex;
  align-items: flex-start;
  gap: 1.5rem;
  min-height: 14rem;
  padding: 2rem;
}
.welcome .big {
  flex: none;
  font-size: 4rem;
  color: var(--accent);
}
.welcome h2 {
  margin: 0 0 0.75rem;
  font-size: 1.25rem;
}
.welcome p {
  max-width: 40em;
  margin: 0 0 0.5rem;
}
.stores {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  margin-top: 1.25rem;
}
.store {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.6rem 1.1rem;
  border-radius: 8px;
  background: var(--text);
  color: var(--bg);
  font-weight: 500;
  text-decoration: none;
}
.store.off {
  background: transparent;
  border: 1px solid var(--border);
  color: var(--text-muted);
}
@media (max-width: 40em) {
  .welcome {
    flex-direction: column;
    padding: 1.25rem;
  }
}
</style>
