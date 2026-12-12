<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { showCopy } from '../../lib/ask'
import { computed, ref, watch } from 'vue'
import { API_BASE, dataPath, getComponent } from '../../api/client'
import type { ComponentInfo } from '../../api/types'
import { useComponentData } from '../../composables/useComponentData'
import { formatObserved } from '../../lib/format'
import { useCatalog } from '../../stores/catalog'
import { useDialogs } from '../../stores/dialog'
import ComponentCard from '../ComponentCard.vue'
import ChartView from '../charts/ChartView.vue'
import ChartSkeleton from '../skeleton/ChartSkeleton.vue'

const props = defineProps<{ component: ComponentInfo; county: string | null }>()

const dialogs = useDialogs()
const catalog = useCatalog()

const full = ref<ComponentInfo | null>(null)
watch(
  () => props.component.slug,
  async (slug) => {
    full.value = null
    try {
      const c = await getComponent(slug)
      if (props.component.slug === slug) full.value = c
    } catch {}
  },
  { immediate: true },
)
const component = computed<ComponentInfo>(() => ({ ...props.component, ...(full.value ?? {}) }))
const DAY = 86_400_000
const ranges = computed(() => {
  const freqs = (component.value?.sources ?? []).map((s) => s.update_freq_seconds)
  const fast = freqs.length === 0 || Math.min(...freqs) <= 3600
  return fast
    ? [
        { label: '一天前', days: 1 },
        { label: '一週前', days: 7 },
        { label: '一個月前', days: 30 },
      ]
    : [
        { label: '一季前', days: 91 },
        { label: '半年前', days: 182 },
        { label: '一年前', days: 365 },
      ]
})
const rangeIndex = ref(0)
watch(
  () => props.component.slug,
  () => (rangeIndex.value = 0),
)

const span = computed(() => {
  const days = ranges.value[rangeIndex.value]?.days ?? 1
  const to = new Date()
  to.setSeconds(0, 0) // whole minutes, matching the API's cache key
  return { from: new Date(to.getTime() - days * DAY).toISOString(), to: to.toISOString() }
})
const historyQuery = computed(() => ({
  ...(props.county ? { county: props.county } : {}),
  ...span.value,
}))
const history = useComponentData(
  () => component.value.slug,
  'history',
  historyQuery,
  () => component.value.has_history,
)
const historyCsv = computed(
  () => `${API_BASE}${dataPath(component.value.slug, 'history', historyQuery.value, 'csv')}`,
)
// 用按鈕觸發下載，避免檢測工具把 CSV 網址當成網頁
function downloadHistory() {
  const a = document.createElement('a')
  a.href = historyCsv.value
  a.download = ''
  a.click()
}
const historyEmpty = computed(() => {
  const d = history.result.value?.data as { data: unknown[] }[] | undefined
  return !d || d.every((s) => s.data.length === 0)
})

const cited = ref(false)
async function cite() {
  const c = component.value
  const agencies = [...new Set((c.sources ?? []).map((x) => x.agency))].join('、')
  const qs = props.county ? `?county=${props.county}` : ''
  const text = `資料來源：${agencies}，經臺灣儀表板整理。${c.name}，${location.origin}/components/${c.slug}${qs}`
  try {
    await navigator.clipboard.writeText(text)
    cited.value = true
    setTimeout(() => (cited.value = false), 2000)
  } catch {
    void showCopy(text, '請複製以下文字')
  }
}

function hostname(link: string): string {
  try {
    return new URL(link).hostname
  } catch {
    return link
  }
}
</script>

<template>
  <div class="info-body">
    <ComponentCard :component="component" :county="county" mode="large" />

    <div class="info">
      <div class="info-data">
        <h2>組件說明（{{ component.slug }}｜{{ component.dataset_ids.join('、') }}）</h2>
        <p>{{ component.long_desc || component.short_desc }}</p>

        <template v-if="component.use_case">
          <h2>範例情境</h2>
          <p>{{ component.use_case }}</p>
        </template>

        <div v-if="component.has_history" class="history">
          <h2>歷史軸</h2>
          <div class="ranges" role="group" aria-label="歷史資料的時間範圍">
            <button
              v-for="(r, i) in ranges"
              :key="r.label"
              type="button"
              :class="{ active: i === rangeIndex }"
              :aria-pressed="i === rangeIndex"
              @click="rangeIndex = i"
            >
              {{ r.label }}
            </button>
          </div>
          <div class="history-chart">
            <ChartView
              v-if="history.result.value && !historyEmpty && catalog.counties.length"
              type="TimelineSeparateChart"
              :data="history.result.value.data"
              :meta="history.result.value.meta"
              :component="component"
              :counties="catalog.counties"
              height="100%"
            />
            <ChartSkeleton v-else-if="!history.result.value" kind="line" />
            <div v-else class="state">
              <p>這段期間沒有資料</p>
            </div>
          </div>
          <button
            v-if="history.result.value && !historyEmpty"
            type="button"
            class="history-csv"
            @click="downloadHistory"
          >
            下載這段期間的 CSV
          </button>
        </div>

        <h2>相關資料</h2>
        <div class="notice">
          政府資料多數不是即時公布，有些每月或每季才更新一次。本站會配合各機關的公布時間更新，與原始來源可能略有差異。
        </div>
        <ul class="links">
          <li v-for="s in component.sources" :key="s.dataset">
            <a :href="s.url" target="_blank" rel="noreferrer">{{ s.name }}（{{ s.agency }}）</a>
            <span>{{ s.license }}・資料時間 {{ formatObserved(s.last_observed_at) }}</span>
          </li>
          <li v-for="l in component.links" :key="l">
            <a :href="l" target="_blank" rel="noreferrer">{{ hostname(l) }}</a>
          </li>
        </ul>
      </div>

      <div class="info-control">
        <button
          v-if="!component.site_only"
          type="button"
          class="btn-highlight"
          @click="dialogs.openDownload(component, county)"
        >
          <span class="mi" aria-hidden="true">download</span>下載
        </button>
        <button type="button" class="btn-highlight" @click="dialogs.openEmbed(component, county)">
          <span class="mi" aria-hidden="true">code</span>內嵌
        </button>
        <button type="button" class="btn-highlight" @click="cite">
          <span class="mi" aria-hidden="true">{{ cited ? 'check' : 'content_copy' }}</span
          >{{ cited ? '已複製' : '複製出處' }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.info-body {
  display: grid;
  width: min(25rem, calc(100vw - 4rem));
}
@media (min-width: 51.25em) {
  .info-body {
    width: 45rem;
    height: 25.625rem;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
  }
}
@media (min-width: 75em) {
  .info-body {
    width: 51.25rem;
    height: 27.5rem;
  }
}
/* 媒體查詢的 em 不會跟著放大，大字級時照放大後的寬度切換版面 */
:root[data-font] .info-body {
  width: min(25rem, calc(100vw - 4rem));
  height: auto;
  grid-template-columns: none;
}
@media (min-width: 64em) {
  :root[data-font='large'] .info-body {
    width: 45rem;
    height: 25.625rem;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
  }
}
@media (min-width: 93.75em) {
  :root[data-font='large'] .info-body {
    width: 51.25rem;
    height: 27.5rem;
  }
}
@media (min-width: 77em) {
  :root[data-font='xlarge'] .info-body {
    width: 45rem;
    height: 25.625rem;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
  }
}
@media (min-width: 112.5em) {
  :root[data-font='xlarge'] .info-body {
    width: 51.25rem;
    height: 27.5rem;
  }
}
.info {
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: var(--font-ms);
  border-top: 1px solid var(--border);
}
@media (min-width: 51.25em) {
  .info {
    margin-left: var(--font-ms);
    border-top: 0;
    border-left: 1px solid var(--border);
  }
}
:root[data-font] .info {
  margin-left: 0;
  border-top: 1px solid var(--border);
  border-left: 0;
}
@media (min-width: 64em) {
  :root[data-font='large'] .info {
    margin-left: var(--font-ms);
    border-top: 0;
    border-left: 1px solid var(--border);
  }
}
@media (min-width: 77em) {
  :root[data-font='xlarge'] .info {
    margin-left: var(--font-ms);
    border-top: 0;
    border-left: 1px solid var(--border);
  }
}
.info-data {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding-right: 8px;
}
.info-data::-webkit-scrollbar {
  width: 4px;
}
.info-data::-webkit-scrollbar-thumb {
  border-radius: 4px;
  background: rgb(136 135 135 / 50%);
}
h2 {
  font-size: var(--font-ms);
  font-weight: 700;
}
.info-data p {
  margin-bottom: 0.75rem;
  color: var(--text-muted);
  text-align: justify;
  font-size: 0.9rem;
}
.ranges {
  display: flex;
  gap: 4px;
  margin: 4px 0;
}
.ranges button {
  padding: 2px 4px;
  border: 0;
  border-radius: var(--radius);
  background: var(--button-muted);
  opacity: 0.6;
  color: var(--text-muted);
  font-size: var(--font-s);
  cursor: pointer;
}
.ranges button.active {
  opacity: 1;
  background: var(--text-muted);
  color: #ffffff;
}
.history-csv {
  display: inline-block;
  margin-bottom: 0.5rem;
  padding: 0;
  border: 0;
  background: none;
  color: var(--accent);
  font: inherit;
  font-size: var(--font-s);
  text-decoration: underline;
  cursor: pointer;
}
.history-chart {
  position: relative;
  height: 10.625rem;
  margin-bottom: 0.5rem;
}
.state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.state .mi {
  font-size: 1.6rem;
  margin-bottom: 0.3rem;
}
.notice {
  margin: 4px 0 8px;
  padding: 8px 12px;
  border: 1px solid #878787;
  border-radius: 8px;
  color: var(--text-muted);
  font-size: var(--font-s);
  line-height: 1.5;
}
.links {
  margin: 0 0 var(--font-s);
  padding: 0;
  list-style: none;
  display: grid;
  gap: 4px;
}
.links li {
  display: flex;
  flex-direction: column;
  font-size: var(--font-s);
}
.links a {
  color: var(--text-muted);
  transition: color 0.2s;
}
.links a:hover {
  color: var(--accent);
}
.links span {
  color: var(--text-muted);
  opacity: 0.8;
}
.info-control {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding-top: 8px;
}
.info-control .mi {
  font-size: var(--font-m);
}
</style>
