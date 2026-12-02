<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getDashboard, getDashboards, peek, peekDashboard } from '../api/client'
import type { ComponentInfo, Dashboard, DashboardSummary } from '../api/types'
import ComponentCard from '../components/ComponentCard.vue'
import CardSkeleton from '../components/skeleton/CardSkeleton.vue'
import { UNKNOWN_SLOTS } from '../lib/layoutHints'
import { layout, useGridColumns } from '../lib/gridLayout'
import CountySelect from '../components/CountySelect.vue'
import CountyHighlights from '../components/CountyHighlights.vue'
import { usePageTitle } from '../composables/usePageTitle'
import { useCatalog } from '../stores/catalog'

const props = defineProps<{ code: string }>()
const router = useRouter()
const route = useRoute()
const catalog = useCatalog()
void catalog.load()

const name = computed(() => catalog.countyName(props.code))
const unknown = computed(() => catalog.counties.length > 0 && !name.value)
usePageTitle(computed(() => (name.value ? `${name.value}總覽` : '')))

const NOT_TOPICS = ['home', 'typhoon', 'typhoon-event', 'mapdata', 'changes']
function merge(boards: Dashboard[]): ComponentInfo[] {
  const seen = new Set<string>()
  return boards.flatMap((b) => b.components).filter((c) => !seen.has(c.slug) && !!seen.add(c.slug))
}
function cachedBoards(): Dashboard[] {
  const list = peek<DashboardSummary[]>('/dashboards') ?? []
  return list
    .filter((d) => !NOT_TOPICS.includes(d.slug))
    .map((d) => peekDashboard(d.slug))
    .filter((d): d is Dashboard => !!d)
}

const boards = ref<Dashboard[]>(cachedBoards())
const components = ref<ComponentInfo[]>(merge(boards.value))
const error = ref(false)
onMounted(async () => {
  try {
    const list = (await getDashboards()).filter((d) => !NOT_TOPICS.includes(d.slug))
    boards.value = await Promise.all(list.map((d) => getDashboard(d.slug)))
    components.value = merge(boards.value)
  } catch {
    if (!components.value.length) error.value = true
  }
})
function local(c: ComponentInfo) {
  return c.scopes.includes('county') || c.chart_types.includes('CountyMapChart')
}
const sections = computed(() => {
  const seen = new Set<string>()
  const out: { slug: string; name: string; items: ComponentInfo[] }[] = []
  for (const b of boards.value) {
    const items = b.components.filter((c) => local(c) && !seen.has(c.slug) && !!seen.add(c.slug))
    if (items.length) out.push({ slug: b.slug, name: b.name, items })
  }
  return out
})
const nationalOnly = computed(() => components.value.filter((c) => !local(c)))
const tabs = computed(() => [
  ...sections.value.map((s) => ({ slug: s.slug, name: s.name, count: s.items.length })),
  ...(nationalOnly.value.length
    ? [{ slug: 'national', name: '只有全國資料', count: nationalOnly.value.length }]
    : []),
])
const active = ref(typeof route.query.topic === 'string' ? route.query.topic : '')
const current = computed(() =>
  tabs.value.some((t) => t.slug === active.value) ? active.value : (tabs.value[0]?.slug ?? ''),
)
const shown = computed(() =>
  current.value === 'national'
    ? { slug: 'national', name: '只有全國資料的圖表', items: nationalOnly.value }
    : sections.value.find((s) => s.slug === current.value),
)
const gridCols = useGridColumns()
const placed = computed(() =>
  layout(
    shown.value ? shown.value.items : [],
    gridCols.value,
    (c) => c.size === 'wide',
    (c) => c.chart_types[0] === 'CountyMapChart',
  ),
)
const shownItems = computed(() => placed.value.order)
const spanOf = computed(() => placed.value.span)
const gridStyle = computed(() =>
  placed.value.cols < gridCols.value
    ? { gridTemplateColumns: `repeat(${placed.value.cols}, minmax(0, 1fr))` }
    : undefined,
)
function spanStyle(c: ComponentInfo) {
  const n = spanOf.value.get(c)
  return n && n > 1 ? { gridColumn: `span ${n}` } : undefined
}
const tabBar = ref<HTMLElement | null>(null)
function pick(slug: string) {
  active.value = slug
  void router.replace({ query: { ...route.query, topic: slug } })
  void nextTick(() => {
    const el = tabBar.value
    if (el && el.getBoundingClientRect().top < 0) el.scrollIntoView({ block: 'start' })
  })
}
function centerTab() {
  const bar = tabBar.value
  const btn = bar?.querySelector<HTMLElement>('button.on')
  if (bar && btn) bar.scrollLeft = btn.offsetLeft - bar.clientWidth / 2 + btn.clientWidth / 2
}
watch([current, () => tabs.value.length], () => requestAnimationFrame(centerTab), {
  flush: 'post',
  immediate: true,
})
watch(
  () => route.query.topic,
  (t) => {
    if (typeof t === 'string') active.value = t
  },
)

const skeleton = computed(() => (components.value.length ? [] : UNKNOWN_SLOTS))

function changeCounty(c: string | null) {
  void router.push(c ? `/county/${c}` : '/')
}
</script>

<template>
  <div class="page">
    <div class="page-title">
      <h1>
        <span class="mi" aria-hidden="true">location_on</span>
        {{ name ? `${name}總覽` : '' }}
      </h1>
      <span class="tools">
        <CountySelect
          :model-value="code"
          national-label="首頁總覽"
          @update:model-value="changeCounty"
        />
        <RouterLink
          class="compare-link"
          :to="`/compare/${code}/${code === '63000' ? '64000' : '63000'}`"
        >
          <span class="mi" aria-hidden="true">compare_arrows</span>和其他縣市比較
        </RouterLink>
      </span>
    </div>
    <CountyHighlights v-if="name && !unknown" :key="code" :code="code" :name="name" />
    <p v-if="unknown" class="notice">查無此縣市：{{ code }}</p>
    <p v-else-if="error" class="notice">縣市總覽載入失敗</p>
    <div v-else-if="!components.length" class="component-grid">
      <CardSkeleton
        v-for="(s, i) in skeleton"
        :key="i"
        :class="{ wide: s.wide }"
        :kind="s.kind"
        :pills="s.pills"
      />
    </div>
    <template v-else>
      <nav ref="tabBar" class="topic-tabs" aria-label="主題">
        <button
          v-for="t in tabs"
          :key="t.slug"
          type="button"
          :aria-pressed="current === t.slug"
          :class="{ on: current === t.slug }"
          @click="pick(t.slug)"
        >
          {{ t.name }}<span class="count">{{ t.count }}</span>
        </button>
      </nav>
      <section v-if="shown" :key="shown.slug" class="sec" aria-labelledby="sec-title">
        <h2 id="sec-title" class="sec-title">{{ shown.name }}</h2>
        <div class="component-grid" :style="gridStyle">
          <ComponentCard
            v-for="c in shownItems"
            :key="c.slug"
            :class="{ wide: c.size === 'wide' }"
            :style="spanStyle(c)"
            :component="c"
            :county="code"
            @select-county="changeCounty"
          />
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.topic-tabs {
  position: sticky;
  top: var(--header-h);
  z-index: 5;
  display: flex;
  gap: 0.4rem;
  margin: 0 calc(-1 * var(--font-m)) 0;
  padding: 0.5rem var(--font-m);
  overflow-x: auto;
  background: var(--bg);
  scrollbar-width: none;
}
.topic-tabs::-webkit-scrollbar {
  display: none;
}
@media (min-width: 45em) {
  .topic-tabs {
    position: static;
    flex-wrap: wrap;
    overflow: visible;
  }
}
.topic-tabs button {
  flex: none;
  padding: 0.25rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
  font-size: var(--font-s);
  white-space: nowrap;
  cursor: pointer;
}
.topic-tabs button:hover {
  border-color: var(--accent);
}
.topic-tabs button.on {
  border-color: var(--accent-strong);
  background: var(--accent-strong);
  color: #ffffff;
}
.count {
  margin-left: 0.35rem;
  opacity: 0.7;
  font-size: 0.85em;
}
.sec {
  scroll-margin-top: calc(var(--header-h) + 0.5rem);
}
.sec-title {
  margin: 1.5rem 0 0.75rem;
  font-size: var(--font-l);
  font-weight: 700;
  scroll-margin-top: calc(var(--header-h) + 0.5rem);
}
.sec-title a {
  color: var(--text-primary);
  text-decoration: none;
}
.sec-title a:hover {
  text-decoration: underline;
}
.page-title {
  flex-wrap: wrap;
}
.page-title > h1 {
  white-space: nowrap;
}
.compare-link {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  height: 2.25rem;
  padding: 0 0.75rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  text-decoration: none;
  white-space: nowrap;
}
.compare-link .mi {
  font-size: 1.1rem;
}
.notice {
  color: var(--text-muted);
}
</style>
