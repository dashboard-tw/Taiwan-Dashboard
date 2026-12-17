<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const nav = ref<HTMLElement | null>(null)

function showCurrent() {
  const el = nav.value
  const on = el?.querySelector<HTMLElement>('a.on')
  if (!el || !on || el.scrollWidth <= el.clientWidth) return
  el.scrollLeft = on.offsetLeft - 16
}
onMounted(showCurrent)
watch(
  () => route.path,
  () => nextTick(showCurrent),
)

const groups = [
  {
    title: '認識本站',
    items: [
      { to: '/about', label: '首頁' },
      { to: '/about/site', label: '關於本站' },
      { to: '/about/archive', label: '歷史紀錄' },
      { to: '/about/sources', label: '資料來源與授權' },
      { to: '/about/contact', label: '聯絡我們' },
      { to: '/about/partners', label: '合作夥伴' },
      { to: '/brand', label: '品牌' },
    ],
  },
  {
    title: '規範',
    items: [
      { to: '/privacy', label: '隱私權政策' },
      { to: '/terms', label: '使用條款' },
      { to: '/partners/badge', label: '合作夥伴徽章' },
    ],
  },
  {
    title: '導覽',
    items: [{ to: '/sitemap', label: '網站導覽' }],
  },
]
</script>

<template>
  <div class="doc-layout">
    <nav ref="nav" class="doc-nav" aria-label="關於本站目錄">
      <div v-for="g in groups" :key="g.title" class="doc-group">
        <p class="doc-group-title">{{ g.title }}</p>
        <ul>
          <li v-for="it in g.items" :key="it.to">
            <RouterLink :to="it.to" active-class="" exact-active-class="on">{{
              it.label
            }}</RouterLink>
          </li>
        </ul>
      </div>
    </nav>
    <div class="doc-main">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.doc-layout {
  display: grid;
  grid-template-columns: 14rem minmax(0, 1fr);
  gap: 3rem;
  padding: 2.5rem 0 4rem;
}
.doc-nav {
  position: sticky;
  top: calc(var(--header-h) + 1.5rem);
  align-self: start;
}
.doc-group + .doc-group {
  margin-top: 1.5rem;
}
.doc-group-title {
  margin: 0 0 0.4rem;
  padding: 0 0.75rem;
  color: var(--text-muted);
  font-size: 0.8rem;
  font-weight: 600;
  letter-spacing: 0.06em;
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
.doc-nav a {
  display: block;
  padding: 0.4rem 0.75rem;
  border-radius: 6px;
  color: var(--text-secondary);
  font-size: 0.95rem;
  text-decoration: none;
}
.doc-nav a:hover {
  background: var(--surface-muted);
  color: var(--text-primary);
}
.doc-nav a.on {
  background: color-mix(in srgb, var(--accent) 12%, transparent);
  color: var(--text-primary);
  font-weight: 600;
}
.doc-main :deep(.page-title) {
  min-height: 0;
  margin: 0 0 1.5rem;
  padding: 0 0 1rem;
  font-size: 1.9rem;
  font-weight: 600;
}
.doc-main :deep(.page-title .mi) {
  display: none;
}
@media (max-width: 62em) {
  .doc-layout {
    grid-template-columns: minmax(0, 1fr);
    gap: 1.5rem;
    padding-top: 1.25rem;
  }
  .doc-nav {
    position: relative;
    top: 0;
    display: flex;
    gap: 1rem;
    overflow-x: auto;
    padding-bottom: 0.75rem;
    border-bottom: 1px solid var(--border);
  }
  .doc-group + .doc-group {
    margin-top: 0;
  }
  .doc-group-title {
    display: none;
  }
  .doc-nav ul {
    display: flex;
    gap: 0.25rem;
  }
  .doc-nav a {
    white-space: nowrap;
  }
}
</style>
