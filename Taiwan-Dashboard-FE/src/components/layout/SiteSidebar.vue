<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { DASHBOARD_ICONS, TOPIC_GROUPS, TOPICS } from '../../lib/topics'
import { useCatalog } from '../../stores/catalog'
import { useTyphoonAlert } from '../../composables/useTyphoonAlert'
import { useElectionAlert } from '../../composables/useElectionAlert'
import { useDisasterAlert } from '../../composables/useDisasterAlert'

const props = defineProps<{ collapsed: boolean; open: boolean }>()

const TOOLS = [
  {
    to: '/places',
    name: 'places',
    icon: 'explore',
    label: '生活地圖',
    hint: '公廁、超商、咖啡廳、公園、AED 等地點',
  },
  {
    to: '/nearby',
    name: 'nearby',
    icon: 'near_me',
    label: '我家附近',
    hint: '查你家附近的天氣、空品、停水停電與避難處所',
  },
  {
    to: '/compare',
    name: 'compare',
    icon: 'compare_arrows',
    label: '縣市比較',
    hint: '兩個縣市逐項比較',
  },
  {
    to: '/analysis',
    name: 'analysis',
    icon: 'scatter_plot',
    label: '交叉分析',
    hint: '看兩個指標之間有沒有關聯',
  },
  {
    to: '/changes',
    name: 'changes',
    icon: 'trending_up',
    label: '明顯變化',
    hint: '最近變多或變少的項目',
  },
] as const
const emit = defineEmits<{ toggleCollapsed: []; close: [] }>()

const aside = ref<HTMLElement | null>(null)
watch(
  () => props.open,
  async (open) => {
    await nextTick()
    if (open) {
      aside.value?.querySelector<HTMLElement>('a[href]')?.focus()
    } else if (aside.value?.contains(document.activeElement)) {
      document.querySelector<HTMLElement>('.menu-toggle')?.focus()
    }
  },
)
// 抽屜開著時，在頁面任何地方按 Esc 都能關閉
function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.open) {
    e.stopPropagation()
    emit('close')
  }
}
watch(
  () => props.open,
  (open) => {
    if (open) document.addEventListener('keydown', onKey)
    else document.removeEventListener('keydown', onKey)
  },
)
onBeforeUnmount(() => document.removeEventListener('keydown', onKey))

// 鍵盤焦點離開抽屜（漢堡鈕除外）就關閉，避免選單蓋住下方內容
function onFocusOut(e: FocusEvent) {
  if (!props.open) return
  const next = e.relatedTarget as Node | null
  if (!next || aside.value?.contains(next)) return
  if ((next as HTMLElement).closest?.('.menu-toggle')) return
  emit('close')
}

const { t } = useI18n()
const route = useRoute()
const catalog = useCatalog()
void catalog.load()
const typhoon = useTyphoonAlert()
const election = useElectionAlert()
const disaster = useDisasterAlert()

const groups = TOPIC_GROUPS.map((g) => ({
  ...g,
  topics: TOPICS.filter((tp) => tp.group === g.id && !tp.redirect),
}))

function topicActive(slug: string) {
  return route.params.topic === slug
}
function toolActive(tl: (typeof TOOLS)[number]) {
  return tl.name === 'changes' ? topicActive('changes') : route.name === tl.name
}
const toolsOpen = ref(TOOLS.some(toolActive))
watch(
  () => route.fullPath,
  () => {
    if (TOOLS.some(toolActive)) toolsOpen.value = true
  },
)
</script>

<template>
  <div v-if="open" class="scrim" @click="$emit('close')"></div>
  <aside
    id="site-sidebar"
    ref="aside"
    :class="['sidebar', { collapsed, open }]"
    :aria-label="t('sidebar.label')"
    @focusout="onFocusOut"
  >
    <div class="head">
      <h2 v-if="!collapsed">{{ t('sidebar.public') }}</h2>
      <button
        type="button"
        class="collapse"
        :aria-label="collapsed ? t('sidebar.expand') : t('sidebar.collapse')"
        :title="collapsed ? t('sidebar.expand') : t('sidebar.collapse')"
        @click="$emit('toggleCollapsed')"
      >
        <span class="mi" aria-hidden="true">{{
          collapsed ? 'keyboard_double_arrow_right' : 'keyboard_double_arrow_left'
        }}</span>
      </button>
    </div>

    <nav v-if="typhoon.active.value" class="alert" aria-label="颱風專區">
      <RouterLink
        to="/typhoon"
        :aria-current="topicActive('typhoon') ? 'page' : undefined"
        :title="`${typhoon.title.value}（${typhoon.detail.value}）`"
      >
        <span class="mi" aria-hidden="true">{{ DASHBOARD_ICONS.typhoon }}</span
        ><span class="alert-label"
          >{{ typhoon.title.value }}<small>{{ typhoon.detail.value }}</small></span
        >
      </RouterLink>
    </nav>
    <nav v-if="disaster.active.value" class="alert" aria-label="警報專區">
      <RouterLink
        to="/alert"
        :aria-current="topicActive('alert') ? 'page' : undefined"
        :title="`警報專區（${disaster.detail.value}）`"
      >
        <span class="mi" aria-hidden="true">{{ DASHBOARD_ICONS.alert }}</span
        ><span class="alert-label"
          >警報專區<small>{{ disaster.detail.value }}</small></span
        >
      </RouterLink>
    </nav>
    <nav v-if="election.active.value" class="alert vote" aria-label="選舉專區">
      <RouterLink
        to="/vote"
        :aria-current="topicActive('vote') ? 'page' : undefined"
        :title="`選舉專區（${election.name.value}）`"
      >
        <span class="mi" aria-hidden="true">{{ DASHBOARD_ICONS.vote }}</span
        ><span class="alert-label"
          >選舉專區<small>{{ election.name.value }}</small></span
        >
      </RouterLink>
    </nav>
    <nav>
      <RouterLink
        to="/"
        :aria-current="route.path === '/' ? 'page' : undefined"
        :title="t('sidebar.home')"
      >
        <span class="mi" aria-hidden="true">{{ DASHBOARD_ICONS.home }}</span
        ><span>{{ t('sidebar.home') }}</span>
      </RouterLink>
    </nav>
    <div class="tools">
      <button
        type="button"
        class="tools-toggle"
        aria-controls="sidebar-tools"
        :aria-expanded="toolsOpen ? 'true' : 'false'"
        title="工具"
        @click="toolsOpen = !toolsOpen"
      >
        <span class="mi" aria-hidden="true">handyman</span><span class="tools-label">工具</span
        ><span class="mi chevron" aria-hidden="true">expand_more</span>
      </button>
      <nav v-show="toolsOpen" id="sidebar-tools" aria-label="工具">
        <RouterLink
          v-for="tl in TOOLS"
          :key="tl.to"
          :to="tl.to"
          :aria-current="toolActive(tl) ? 'page' : undefined"
          :title="tl.hint"
        >
          <span class="mi" aria-hidden="true">{{ tl.icon }}</span
          ><span>{{ tl.label }}</span>
        </RouterLink>
      </nav>
    </div>

    <template v-for="g in groups" :key="g.id">
      <p v-if="!collapsed" class="group">{{ g.label }}</p>
      <hr v-else class="divider" />
      <nav :aria-label="g.label">
        <RouterLink
          v-for="tp in g.topics"
          :key="tp.slug"
          :to="`/${tp.slug}`"
          :aria-current="topicActive(tp.slug) ? 'page' : undefined"
          :title="tp.title"
        >
          <span class="mi" aria-hidden="true">{{ DASHBOARD_ICONS[tp.slug] }}</span
          ><span>{{ tp.label }}</span>
        </RouterLink>
      </nav>
    </template>

    <hr v-if="collapsed" class="divider" />
    <nav>
      <RouterLink
        to="/mapdata/map"
        :aria-current="topicActive('mapdata') ? 'page' : undefined"
        :title="t('sidebar.mapdata')"
      >
        <span class="mi" aria-hidden="true">{{ DASHBOARD_ICONS.mapdata }}</span
        ><span>{{ t('sidebar.mapdata') }}</span>
      </RouterLink>
      <RouterLink
        to="/typhoons"
        :aria-current="
          route.path === '/typhoons' || route.name === 'typhoon-event' ? 'page' : undefined
        "
        :title="t('sidebar.typhoons')"
      >
        <span class="mi" aria-hidden="true">{{ DASHBOARD_ICONS.typhoons }}</span
        ><span>{{ t('sidebar.typhoons') }}</span>
      </RouterLink>
      <RouterLink
        to="/components"
        :aria-current="route.path === '/components' ? 'page' : undefined"
        :title="t('sidebar.library')"
      >
        <span class="mi" aria-hidden="true">apps</span><span>{{ t('sidebar.library') }}</span>
      </RouterLink>
    </nav>

    <template v-if="!collapsed">
      <p class="group">{{ t('sidebar.counties') }}</p>
      <nav class="counties">
        <span v-for="i in catalog.counties.length ? 0 : 10" :key="`s${i}`" class="county-skeleton">
          <span class="skeleton"></span>
        </span>
        <RouterLink
          v-for="c in catalog.counties"
          :key="c.code"
          :to="`/county/${c.code}`"
          :aria-current="route.params.code === c.code ? 'page' : undefined"
        >
          <span class="mi" aria-hidden="true">{{ DASHBOARD_ICONS.county }}</span
          ><span>{{ c.name }}</span>
        </RouterLink>
      </nav>
    </template>
  </aside>
</template>

<style scoped>
.sidebar {
  position: sticky;
  top: var(--header-h);
  align-self: start;
  width: 12.25rem;
  height: calc(100vh - var(--header-h));
  overflow-y: auto;
  margin: var(--font-m) 0;
  padding: 0 var(--font-ms) 0 var(--font-m);
  border-right: 1px solid var(--border);
  background: var(--bg);
  flex-shrink: 0;
  scrollbar-width: none;
}
.sidebar.collapsed {
  width: 4rem;
  padding-right: 8px;
}
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 4px;
}
.collapsed .head {
  justify-content: center;
}
h2 {
  font-size: var(--font-l);
  font-weight: 700;
}
.collapse {
  display: grid;
  place-items: center;
  border: 0;
  background: transparent;
  color: var(--text-primary);
  cursor: pointer;
  transition: color 0.2s;
}
.collapse .mi {
  font-size: var(--font-l);
}
.collapse:hover {
  color: var(--accent);
}
.group {
  margin: 0.4rem 0 0.2rem;
  padding-left: var(--font-ms);
  font-size: var(--font-l);
  color: var(--text-muted);
}
.alert {
  margin-bottom: 4px;
}
.alert a,
.alert a:hover,
.alert a[aria-current='page'] {
  color: var(--danger-text);
}
.alert a {
  min-height: 44px;
}
/* 選舉不是警報，用一般文字色，不用紅色 */
.alert.vote a,
.alert.vote a:hover,
.alert.vote a[aria-current='page'] {
  color: var(--text-primary);
}
.alert-label {
  display: flex;
  flex-direction: column;
  line-height: 1.25;
  font-weight: 700;
}
.alert-label small {
  font-size: var(--font-s);
  font-weight: 400;
}
.divider {
  margin: 6px 8px;
  border: 0;
  border-top: 1px solid var(--border);
}
nav {
  display: flex;
  flex-direction: column;
}
nav a {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  min-height: 36px;
  padding-left: var(--font-ms);
  border-left: 4px solid transparent;
  border-radius: var(--radius);
  color: var(--text-primary);
  text-decoration: none;
  font-size: var(--font-m);
  transition: color 0.2s;
}
nav a .mi {
  font-size: 1.25rem;
}
.counties a {
  min-height: 32px;
  font-size: var(--font-ms);
}
nav a:hover {
  color: var(--accent);
}
nav a[aria-current='page'] {
  border-left-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}
.collapsed nav a {
  justify-content: center;
  padding-left: 0;
}
.collapsed nav a span:not(.mi) {
  display: none;
}
.county-skeleton {
  display: flex;
  align-items: center;
  min-height: 32px;
  padding-left: calc(var(--font-ms) + 4px);
}
.county-skeleton .skeleton {
  width: 5rem;
  height: 0.8rem;
}
.scrim {
  display: none;
}

@media (max-width: 62.4375em) {
  .sidebar,
  .sidebar.collapsed {
    position: fixed;
    z-index: 60;
    left: 0;
    width: min(15rem, 85vw);
    margin: 0;
    padding-top: var(--font-m);
    transform: translateX(-100%);
    visibility: hidden;
    transition:
      transform 0.2s,
      visibility 0s linear 0.2s;
  }
  .sidebar.open {
    transform: none;
    visibility: visible;
    transition: transform 0.2s;
  }
  .collapse {
    display: none;
  }
  .scrim {
    display: block;
    position: fixed;
    inset: var(--header-h) 0 0 0;
    z-index: 55;
    background: var(--overlay);
  }
}
.tools {
  margin: 2px 0;
}
.tools-toggle {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  width: 100%;
  min-height: 36px;
  padding: 0 0 0 calc(var(--font-ms) + 4px);
  border: 0;
  border-radius: var(--radius);
  background: transparent;
  color: var(--text-primary);
  font-family: inherit;
  font-size: var(--font-m);
  text-align: left;
  cursor: pointer;
  transition: color 0.2s;
}
.tools-toggle .mi {
  font-size: 1.25rem;
}
.tools-toggle:hover {
  color: var(--accent);
}
.tools-toggle .chevron {
  margin-left: auto;
  transition: transform 0.2s;
}
.tools-toggle[aria-expanded='true'] .chevron {
  transform: rotate(180deg);
}
.tools nav a {
  padding-left: calc(var(--font-ms) + 1.2rem);
}
.collapsed .tools-toggle {
  justify-content: center;
  padding-left: 0;
}
.collapsed .tools-label,
.collapsed .tools-toggle .chevron {
  display: none;
}
.collapsed .tools nav a {
  padding-left: 0;
}
</style>
