<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { usePageTitle } from '../composables/usePageTitle'
import { setTestAlerts } from '../composables/useDisasterAlert'
import { setTestTyphoon } from '../composables/useTyphoonAlert'

// 警報測試頁：按鈕只改這個分頁的跑馬燈、側邊欄與聲音，不會影響其他人，重新整理就恢復
usePageTitle('警報測試')

onMounted(() => {
  const m = document.createElement('meta')
  m.name = 'robots'
  m.content = 'noindex, nofollow'
  document.head.appendChild(m)
})

const now = () =>
  new Date().toLocaleTimeString('zh-TW', {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  })
const md = () => {
  const d = new Date()
  return `${d.getMonth() + 1}/${d.getDate()} ${now().slice(0, 5)}`
}

const cases: { id: string; label: string; alerts: () => string[]; typhoon?: () => string[] }[] = [
  {
    id: 'quake',
    label: '強震警報',
    alerts: () => [`強震警報｜${md()} 花蓮縣近海 規模 6.5 最大震度 5強（測試 ${now()}）`],
  },
  {
    id: 'tsunami',
    label: '海嘯警報',
    alerts: () => [`海嘯警報｜${md()} 臺灣東部海域 規模 7.2（測試 ${now()}）`],
  },
  {
    id: 'rain',
    label: '大豪雨特報',
    alerts: () => [`大豪雨特報｜基隆、臺北、新北（測試 ${now()}）`],
  },
  { id: 'cold', label: '紅色燈號特報', alerts: () => [`低溫特報｜低溫紅色燈號（測試 ${now()}）`] },
  {
    id: 'typhoon',
    label: '颱風警報',
    alerts: () => [],
    typhoon: () => [`測試颱風：海上陸上颱風警報（測試 ${now()}）`],
  },
  {
    id: 'many',
    label: '多則同時',
    alerts: () => [
      `強震警報｜${md()} 花蓮縣近海 規模 6.5 最大震度 5強（測試 ${now()}）`,
      `海嘯警報｜${md()} 臺灣東部海域 規模 7.2（測試 ${now()}）`,
      `大豪雨特報｜宜蘭、花蓮（測試 ${now()}）`,
    ],
    typhoon: () => [`測試颱風：海上陸上颱風警報（測試 ${now()}）`],
  },
]

const current = ref('')

function run(c: (typeof cases)[number]) {
  current.value = c.label
  setTestAlerts(c.alerts())
  setTestTyphoon(c.typhoon ? c.typhoon() : [])
}

function clear() {
  current.value = ''
  setTestAlerts(null)
  setTestTyphoon(null)
}
</script>

<template>
  <div class="page">
    <h1 class="page-title"><span class="mi" aria-hidden="true">science</span>警報測試</h1>
    <div class="doc">
      <p>
        按下按鈕會在這個分頁模擬一則重大警報：頂端跑馬燈、側邊欄的警報專區、音效與語音朗讀。只有你看得到，重新整理就恢復正常。
      </p>
      <p>瀏覽器要先在頁面上點過一下才能出聲，按按鈕本身就算一次。</p>
      <div class="buttons">
        <button v-for="c in cases" :key="c.id" type="button" class="btn" @click="run(c)">
          {{ c.label }}
        </button>
        <button type="button" class="btn ghost" @click="clear">清除測試</button>
      </div>
      <p class="status" aria-live="polite">
        {{ current ? `目前模擬：${current}` : '目前沒有模擬警報' }}
      </p>
    </div>
  </div>
</template>

<style scoped>
.buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin: 1rem 0;
}
.btn {
  min-height: 44px;
  padding: 0 1rem;
  border: 0;
  border-radius: var(--radius);
  background: var(--accent);
  color: var(--accent-text);
  font: inherit;
  font-weight: 700;
  cursor: pointer;
}
.btn.ghost {
  border: 1px solid var(--border-strong);
  background: transparent;
  color: var(--text-primary);
}
.btn:focus-visible {
  outline: 2px solid var(--focus);
  outline-offset: 2px;
}
.status {
  color: var(--text-secondary);
}
</style>
