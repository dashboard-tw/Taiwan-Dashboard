<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { pageTyphoon } from '../lib/pageContext'
import { useRouter } from 'vue-router'
import type { ComponentInfo, DataMeta } from '../api/types'
import { useComponentData } from '../composables/useComponentData'
import { useRenderTurn } from '../composables/useRenderTurn'
import { formatFreq, formatObserved, formatPeriod } from '../lib/format'
import { useCatalog } from '../stores/catalog'
import { useDialogs } from '../stores/dialog'
import { chartKind } from '../lib/chartKind'
import { freshness } from '../lib/freshness'
import ChartView from './charts/ChartView.vue'
import ChartSkeleton from './skeleton/ChartSkeleton.vue'
import TagTooltip from './TagTooltip.vue'
import { ANALYSIS_PAIRS, findIndicator } from '../lib/analysisIndicators'

const props = withDefaults(
  defineProps<{
    component: ComponentInfo
    county?: string | null
    mode?: 'default' | 'large' | 'embed' | 'map'
  }>(),
  { county: null, mode: 'default' },
)

const emit = defineEmits<{ selectCounty: [code: string] }>()

const catalog = useCatalog()
const dialogs = useDialogs()
const router = useRouter()

const effectiveCounty = computed(() =>
  props.county && props.component.scopes.includes('county') ? props.county : null,
)
const query = computed(() => ({
  ...(effectiveCounty.value ? { county: effectiveCounty.value } : {}),
  ...(pageTyphoon.value ? { typhoon: pageTyphoon.value } : {}),
}))
// 卡片快捲到畫面附近才抓資料；縣市總覽有一百多張卡片，一次全抓會撞到每個 IP 的請求上限
const root = ref<HTMLElement | null>(null)
const near = ref(typeof IntersectionObserver === 'undefined')
let observer: IntersectionObserver | null = null
onMounted(() => {
  if (near.value || !root.value) return
  observer = new IntersectionObserver(
    (entries) => {
      if (entries.some((e) => e.isIntersecting)) {
        near.value = true
        observer?.disconnect()
      }
    },
    { rootMargin: '600px 0px' },
  )
  observer.observe(root.value)
})
onBeforeUnmount(() => observer?.disconnect())
const { result } = useComponentData(() => props.component.slug, 'data', query, near)
const mapFirst = computed(
  () => props.component.chart_types[0] === 'CountyMapChart' && !effectiveCounty.value,
)
const PENDING_META = { data_shape: 'by_county' } as DataMeta
const turn = useRenderTurn(() => (!!result.value || mapFirst.value) && catalog.counties.length > 0)

const CHART_LABELS: Record<string, string> = {
  CountyMapChart: '縣市地圖',
  BarChart: '橫向長條圖',
  ColumnChart: '直條圖',
  DonutChart: '圓餅圖',
  TreemapChart: '矩形樹狀圖',
  GaugeChart: '環形量表',
  HeatmapChart: '熱度矩陣',
  CalendarChart: '日曆熱圖',
  WaterTankChart: '水位桶',
  ChangeChart: '增減長條圖',
  WaffleChart: '百格圖',
  RankChangeChart: '名次變化圖',
  IconPercentChart: '人形比例圖',
  BarPercentChart: '百分比橫條圖',
  ColumnLineChart: '長條折線圖',
  RadarChart: '雷達圖',
  NegativeColumnChart: '正負直條圖',
  BarChartWithGoal: '平均線長條圖',
  PolarAreaChart: '極座標圖',
  IndicatorChart: '指標圖',
  QuartileChart: '四分位圖',
  BubbleChart: '泡泡圖',
  SunburstChart: '旭日圖',
  SankeyChart: '桑基圖',
  SmallMultiplesChart: '縣市小圖格',
  ThresholdChart: '門檻量條',
  NumberChart: '數字',
  ListChart: '清單',
  CandidateChart: '候選人',
  LiveBoardChart: '開票看板',
  SatelliteCountChart: '衛星數量',
  SatelliteSkyChart: '衛星位置圖',
  SatellitePassChart: '衛星經過時間',
  TimelineSeparateChart: '折線圖',
  TimelineStackedChart: '堆疊面積圖',
  ImageChart: '影像',
}

const chartTypes = computed(() => {
  const shape = result.value?.meta.data_shape
  const types = props.component.chart_types.filter(
    (t) => t !== 'CountyMapChart' || shape === 'by_county' || (!shape && mapFirst.value),
  )
  return types.length ? types : ['BarChart']
})
const chartType = ref('')
const picked = ref(false)
watch(
  chartTypes,
  (types) => {
    if (!picked.value || !types.includes(chartType.value)) chartType.value = types[0]!
  },
  { immediate: true },
)
function pick(t: string) {
  chartType.value = t
  picked.value = true
}

const sources = computed(() => result.value?.meta.sources ?? props.component.sources ?? [])
const freqSeconds = computed(() => {
  const s = sources.value.map((x) => x.update_freq_seconds).filter((x) => x > 0)
  return s.length ? Math.min(...s) : undefined
})
const LIVE_SLUGS = new Set(['satellite-overhead', 'satellite-sky', 'satellite-iss'])
const freq = computed(() =>
  LIVE_SLUGS.has(props.component.slug)
    ? '即時計算'
    : freqSeconds.value
      ? formatFreq(freqSeconds.value)
      : sources.value.length
        ? formatFreq(0)
        : '',
)
const agencies = computed(() => [...new Set(sources.value.map((s) => s.agency))].join('、'))
const fresh = computed(() => freshness(sources.value))
const paused = computed(() => fresh.value.level === 'paused')
const processing = computed(() => fresh.value.level === 'processing')
const delayed = computed(
  () =>
    !paused.value &&
    !processing.value &&
    (!!result.value?.meta.stale || fresh.value.level === 'late'),
)
const pausedTitle = computed(
  () =>
    `${fresh.value.agencies.join('、') || '資料來源'}暫停更新，` +
    `目前顯示 ${formatObserved(fresh.value.lastIngestedAt)} 的資料`,
)
const scopeLabel = computed(() =>
  effectiveCounty.value ? catalog.countyName(effectiveCounty.value) : '全國',
)

const analysisHref = computed(() => {
  const slug = props.component.slug
  if (props.mode !== 'default' || !findIndicator(slug)) return null
  const pair = ANALYSIS_PAIRS.find((p) => p.x === slug || p.y === slug)
  const q = effectiveCounty.value ? `?highlight=${effectiveCounty.value}` : ''
  if (pair) return `/analysis/${pair.x}/${pair.y}${q}`
  return `/analysis/${slug}/${slug === 'income-by-county' ? 'housing-price-by-county' : 'income-by-county'}${q}`
})

const detailHref = computed(
  () =>
    router.resolve({
      name: 'component',
      params: { slug: props.component.slug },
      query: effectiveCounty.value ? { county: effectiveCounty.value } : {},
    }).href,
)

const hasFilter = computed(
  () => !!props.component.chart_map_link && !!props.component.has_map_layers,
)
const tagCount = computed(
  () =>
    Number(hasFilter.value) +
    Number(!!props.component.has_map_layers) +
    Number(!!props.component.has_history),
)
const hasAnyTag = computed(
  () => hasFilter.value || !!props.component.has_map_layers || props.component.has_history,
)
const tip = ref<{ x: number; y: number } | null>(null)
function showTip(e: MouseEvent) {
  if (hasAnyTag.value) tip.value = { x: e.clientX, y: e.clientY }
}
function showTipAt(e: FocusEvent) {
  const r = (e.target as HTMLElement).getBoundingClientRect()
  tip.value = { x: r.left + 40, y: r.top + 4 }
}

function openInfo() {
  dialogs.openInfo(props.component, effectiveCounty.value)
}
</script>

<template>
  <article
    ref="root"
    :class="['component-card', `mode-${mode}`, { tall: chartType === 'LiveBoardChart' }]"
  >
    <header class="head">
      <h2>
        <span class="name">{{ component.name }}</span>
        <span v-if="freq" class="tag">{{ freq }}</span>
      </h2>
      <p class="sub">
        {{ agencies || '—' }} | {{ formatPeriod(result?.meta.observed_at, freqSeconds) }}
        <span v-if="delayed" class="mi delay" title="資料可能延遲" aria-label="資料延遲"
          >warning</span
        >
      </p>
      <div class="city-tags">
        <span class="tag city" :class="{ county: !!effectiveCounty }">{{ scopeLabel }}</span>
      </div>
    </header>

    <p v-if="processing" class="paused quiet" role="status">
      <span class="mi" aria-hidden="true">sync</span>
      <span>資料更新中</span>
      <span v-if="fresh.lastIngestedAt" class="paused-since"
        >目前顯示 {{ formatObserved(fresh.lastIngestedAt) }} 的資料</span
      >
    </p>
    <p v-else-if="paused" class="paused" role="status" :title="pausedTitle">
      <span class="mi" aria-hidden="true">pause_circle</span>
      <span class="paused-text">資料來源暫停更新</span>
      <span v-if="fresh.lastIngestedAt" class="paused-since"
        >最後取得 {{ formatObserved(fresh.lastIngestedAt) }}</span
      >
    </p>

    <div v-if="chartTypes.length > 1" class="control" role="group" aria-label="圖表類型">
      <button
        v-for="t in chartTypes"
        :key="t"
        type="button"
        :class="{ active: t === chartType }"
        :aria-pressed="t === chartType"
        @click="pick(t)"
      >
        {{ CHART_LABELS[t] ?? t }}
      </button>
    </div>

    <div class="chart">
      <ChartView
        v-if="turn && (result || mapFirst)"
        :type="result ? chartType : 'CountyMapChart'"
        :data="result?.data ?? []"
        :meta="result?.meta ?? PENDING_META"
        :pending="!result"
        :paused="paused"
        :component="component"
        :counties="catalog.counties"
        :selected-county="county"
        height="100%"
        @select-county="emit('selectCounty', $event)"
      />
      <ChartSkeleton
        v-else
        :kind="chartKind(component.chart_types[0])"
        role="status"
        aria-label="載入中"
      />
    </div>

    <footer v-if="mode !== 'large'" class="foot">
      <div
        v-if="mode !== 'map'"
        :class="['tags', `tags-${tagCount}`]"
        role="group"
        :tabindex="hasAnyTag ? 0 : undefined"
        aria-label="組件資訊與功能"
        @mouseenter="showTip"
        @mousemove="showTip"
        @mouseleave="tip = null"
        @focus="showTipAt"
        @blur="tip = null"
      >
        <span v-if="hasFilter" class="tag hide-mobile"
          ><span class="mi" aria-hidden="true">tune</span
          ><span class="tag-text">篩選地圖</span></span
        >
        <span v-if="component.has_map_layers" class="tag hide-mobile"
          ><span class="mi" aria-hidden="true">map</span
          ><span class="tag-text">空間資料</span></span
        >
        <span v-if="component.has_history" class="tag"
          ><span class="mi" aria-hidden="true">insights</span
          ><span class="tag-text">歷史資料</span></span
        >
      </div>
      <span v-else></span>
      <TagTooltip
        v-if="tip"
        :x="tip.x"
        :y="tip.y"
        :has-filter="hasFilter"
        :has-map-layer="!!component.has_map_layers"
        :has-history="component.has_history"
      />
      <RouterLink
        v-if="analysisHref"
        class="info analysis"
        :to="analysisHref"
        :aria-label="`交叉分析：${component.name}`"
        >交叉分析<span class="mi" aria-hidden="true">scatter_plot</span></RouterLink
      >
      <a v-if="mode === 'embed'" class="info" :href="detailHref" target="_blank" rel="noopener"
        >dashboard.tw<span class="mi" aria-hidden="true">arrow_circle_right</span></a
      >
      <button
        v-else
        type="button"
        class="info"
        :aria-label="`組件資訊：${component.name}`"
        @click="openInfo"
      >
        組件資訊<span class="mi" aria-hidden="true">arrow_circle_right</span>
      </button>
    </footer>
  </article>
</template>

<style scoped>
.component-card {
  position: relative;
  display: flex;
  flex-direction: column;
  min-width: 0;
  height: 20.625rem;
  padding: var(--font-m);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
}
@media (min-width: 65.625em) {
  .component-card {
    height: 23.125rem;
  }
}
.mode-default {
  content-visibility: auto;
  contain-intrinsic-size: auto 20.625rem;
}
@media (min-width: 118.75em) {
  .component-card {
    height: 25rem;
  }
}
/* 開票看板內容多，橫跨整列，卡片跟著內容長高 */
.component-card.tall {
  grid-column: 1 / -1;
  height: auto;
  content-visibility: visible;
}
.mode-large {
  height: 100%;
  min-height: 21.875rem;
  padding: 0;
  background: transparent;
}
.mode-map {
  height: 18.75rem;
  padding: 0;
  background: transparent;
}
.mode-map h2 {
  display: none;
}
.mode-embed {
  height: 100vh;
  border-radius: 0;
}

h2 {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  font-size: var(--font-m);
  font-weight: 700;
  line-height: 1.4;
}
.name {
  min-width: 0;
}
.sub {
  display: flex;
  align-items: center;
  color: var(--text-muted);
  font-size: var(--font-s);
  font-weight: 400;
}
.delay {
  margin-left: 4px;
  color: var(--danger-text);
  font-size: 1rem;
}
.paused {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
  padding: 4px 8px;
  border-radius: var(--radius);
  background: var(--warning-bg);
  color: var(--warning-text);
  font-size: var(--font-s);
  line-height: 1.4;
}
.paused.quiet {
  background: var(--surface-muted);
  color: var(--text-muted);
  font-size: var(--font-s);
}
.paused .mi {
  font-size: 1rem;
}
.paused-text {
  font-weight: 700;
}
.paused-since {
  margin-left: auto;
  white-space: nowrap;
}
.tag {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
  height: 1.5rem;
  padding: 0 4px;
  border: 1px solid var(--text-muted);
  border-radius: var(--radius);
  color: var(--text-muted);
  font-size: var(--font-s);
  font-weight: 400;
  white-space: nowrap;
}
.tags .tag {
  padding: 0 2px;
  border-color: transparent;
}
h2 .tag {
  height: 1rem;
  margin-top: 4px;
  padding: 0 2px;
}
.city-tags {
  display: flex;
  margin-top: 2px;
}
.tag.city {
  height: 1rem;
  padding: 0 2px;
  border-color: #5a9cf8;
  background: var(--tag-national, #1411ac);
  color: #ffffff;
}
/* 選了縣市時用綠色，跟全國的藍色分開 */
.tag.city.county {
  border-color: #4cc38a;
  background: var(--tag-county, #095f44);
}

.control {
  display: flex;
  justify-content: center;
  gap: 4px;
  padding: 8px 0;
}
.control button {
  padding: 2px 4px;
  border: 0;
  border-radius: var(--radius);
  background: var(--button-muted);
  color: var(--text-secondary);
  font-size: var(--font-s);
  cursor: pointer;
  transition: color 0.2s;
}
.control button:hover {
  color: var(--text-primary);
}
.control button.active {
  background: var(--text-secondary);
  color: var(--surface);
}

.chart {
  position: relative;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.foot {
  container: foot / inline-size;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 4px;
  height: 1.625rem;
  margin-top: 4px;
}
@container foot (max-width: 28rem) {
  .tags-3 .tag {
    padding: 0 2px;
  }
  .tags-3 .tag-text {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
}
@container foot (max-width: 15.5rem) {
  .tag-text {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
}
.tags {
  display: flex;
  gap: 4px;
}
@media (max-width: 47.4375em) {
  .hide-mobile {
    display: none;
  }
}
.tags .mi {
  font-size: 1rem;
}
.info {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  white-space: nowrap;
  gap: 4px;
  border: 0;
  background: transparent;
  padding: 0;
  color: var(--accent);
  font-size: var(--font-ms);
  text-decoration: none;
  cursor: pointer;
  transition: opacity 0.2s;
}
.info:hover {
  opacity: 0.8;
}
.info.analysis {
  margin-left: auto;
  margin-right: 0.75rem;
  color: var(--text-secondary);
}
@container foot (max-width: 22rem) {
  .info.analysis {
    display: none;
  }
}
</style>
