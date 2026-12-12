<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { siteStats } from '../../lib/presence'
import { formatNumber } from '../../lib/format'
import { TOPIC_GROUPS, TOPICS } from '../../lib/topics'
import BrandMark from './BrandMark.vue'
import { feedbackOpen } from '../../lib/features'

const { t } = useI18n()
const badge = '/badges/accessibility-aa.png'
const agplBadge = '/badges/agplv3.png'
const open = ref(false)

interface Item {
  label: string
  to?: string
  href?: string
}

const topics: Item[] = TOPIC_GROUPS.flatMap((g) => {
  const first = TOPICS.find((tp) => tp.group === g.id && !tp.redirect)
  return first ? [{ label: g.label, to: `/${first.slug}` }] : []
})

const groups: { label: string; items: Item[] }[] = [
  { label: '主題', items: topics },
  {
    label: '工具',
    items: [
      { label: '首頁總覽', to: '/' },
      { label: '地圖模式', to: '/weather/map' },
      { label: '我家附近', to: '/nearby' },
      { label: '縣市比較', to: '/compare' },
      { label: '交叉分析', to: '/analysis' },
      { label: '歷次颱風', to: '/typhoons' },
    ],
  },
  {
    label: '資料與開發',
    items: [
      { label: '開放資料 API', to: '/developers' },
      { label: '官方套件', to: '/developers/sdk' },
      { label: '應用活化', to: '/showcase/app' },
      ...(feedbackOpen ? [{ label: '意見交流', to: '/feedback/want' }] : []),
      { label: 'GitHub', href: 'https://github.com/dashboard-tw' },
    ],
  },
  {
    label: '本站',
    items: [
      { label: '關於', to: '/about' },
      { label: '資料來源與授權', to: '/about/sources' },
      { label: '合作夥伴', to: '/about/partners' },
      { label: '透明度報告', href: 'https://transparency.dashboard.tw' },
      { label: '網站導覽', to: '/sitemap' },
    ],
  },
  {
    label: '社群',
    items: [
      { label: 'Discord', href: 'https://discord.gg/gU5gndueZH' },
      { label: 'LINE 官方帳號', href: 'https://line.dashboard.tw/' },
      { label: '介紹影片', href: 'https://www.youtube.com/watch?v=RBH7fTgMCIU' },
    ],
  },
]
</script>

<template>
  <footer class="site-footer">
    <div class="toggle-row">
      <button
        type="button"
        class="toggle"
        :aria-expanded="open"
        aria-controls="footer-sitemap"
        @click="open = !open"
      >
        <span class="mi" aria-hidden="true">account_tree</span>
        {{ open ? '收合網站導覽' : '展開網站導覽' }}
        <span class="mi" aria-hidden="true">expand_more</span>
      </button>
    </div>
    <div class="sitemap-wrap" :class="{ open }">
      <nav id="footer-sitemap" aria-label="頁尾網站導覽" class="sitemap" :inert="!open">
        <div class="sitemap-grid">
          <div v-for="(g, i) in groups" :key="g.label" class="grp">
            <p :id="`ft-g${i}`" class="group">{{ g.label }}</p>
            <ul :aria-labelledby="`ft-g${i}`">
              <li v-for="it in g.items" :key="it.label">
                <RouterLink v-if="it.to" :to="it.to">{{ it.label }}</RouterLink>
                <a v-else :href="it.href" rel="noopener">{{ it.label }}</a>
              </li>
            </ul>
          </div>
        </div>
      </nav>
    </div>
    <div class="info">
      <div class="col">
        <p class="name"><BrandMark class="logo" />{{ t('site.title') }}</p>
        <p class="notice">{{ t('site.unofficialNotice') }}</p>
      </div>
      <div class="col">
        <ul class="legal">
          <li>
            <RouterLink to="/privacy">{{ t('footer.privacy') }}</RouterLink>
          </li>
          <li>
            <RouterLink to="/terms">{{ t('footer.terms') }}</RouterLink>
          </li>
          <li><RouterLink to="/sitemap">網站導覽</RouterLink></li>
        </ul>
      </div>
      <div class="col">
        <p class="badge">
          <a
            href="https://accessibility.moda.gov.tw/Applications/Detail?category=20261122185312"
            title="無障礙網站"
            rel="noopener"
          >
            <img :src="badge" width="88" height="31" alt="通過AA無障礙網頁檢測" />
          </a>
          <a
            href="https://github.com/dashboard-tw/Taiwan-Dashboard"
            title="原始碼以 AGPLv3 授權公開"
            rel="noopener"
          >
            <img :src="agplBadge" width="88" height="31" alt="以 AGPLv3 授權的自由軟體" />
          </a>
        </p>
        <p v-if="siteStats" class="stats">
          <span>瀏覽人次 {{ formatNumber(siteStats.visits, 0) }}</span
          >｜<span>目前在線 {{ formatNumber(siteStats.online, 0) }}</span>
        </p>
      </div>
    </div>
  </footer>
</template>

<style scoped>
.site-footer {
  margin-top: 2.5rem;
  padding: 0 2rem 3rem;
  border-top: 1px solid var(--header-border);
  background: var(--header-bg);
  color: #b4b8be;
  font-size: 0.9rem;
}
p {
  margin: 0;
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
a {
  color: #e4e6e9;
  text-decoration: none;
}
a:hover {
  color: #ffffff;
  text-decoration: underline;
}
.toggle-row {
  display: flex;
  justify-content: center;
  border-bottom: 1px solid var(--header-border);
}
.toggle {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  margin: 0.5rem 0;
  padding: 0.4rem 0.9rem;
  border: 0;
  border-radius: var(--radius);
  background: transparent;
  color: #e4e6e9;
  font: inherit;
  cursor: pointer;
}
.toggle:hover {
  background: rgb(255 255 255 / 10%);
}
.toggle .mi {
  font-size: 1.2rem;
}
.sitemap-wrap {
  display: grid;
  grid-template-rows: 0fr;
  transition:
    grid-template-rows 0.3s ease,
    visibility 0s linear 0.3s;
  visibility: hidden;
}
.sitemap-wrap.open {
  grid-template-rows: 1fr;
  transition:
    grid-template-rows 0.3s ease,
    visibility 0s;
  visibility: visible;
}
.sitemap {
  min-height: 0;
  overflow: hidden;
}
.sitemap-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 1.5rem 2rem;
  padding: 1.75rem 0;
  border-bottom: 1px solid var(--header-border);
  opacity: 0;
  transform: translateY(-0.5rem);
  transition:
    opacity 0.25s ease,
    transform 0.3s ease;
}
.open .sitemap-grid {
  opacity: 1;
  transform: none;
}
.toggle .mi:last-child {
  transition: transform 0.3s ease;
}
.toggle[aria-expanded='true'] .mi:last-child {
  transform: rotate(180deg);
}
@media (prefers-reduced-motion: reduce) {
  .sitemap-wrap,
  .sitemap-wrap.open,
  .sitemap-grid,
  .toggle .mi:last-child {
    transition: none;
  }
}
.group {
  margin-bottom: 0.6rem;
  color: #ffffff;
  font-weight: 600;
}
.sitemap li + li {
  margin-top: 0.4rem;
}
.info {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  max-width: 64rem;
  margin: 0 auto;
  padding-top: 1.25rem;
}
.col {
  padding: 0 1.25rem;
}
.col + .col {
  border-left: 1px solid var(--header-border);
}
.name {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: #ffffff;
  font-size: 1.05rem;
  font-weight: 600;
}
.logo {
  width: 1.6rem;
  height: 1.6rem;
}
.notice {
  max-width: 30em;
  margin-top: 0.6rem;
  line-height: 1.7;
}
.stats {
  margin-top: 0.75rem;
  font-variant-numeric: tabular-nums;
}
.stats span {
  white-space: nowrap;
}
.legal li + li {
  margin-top: 0.5rem;
}
.badge {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
.badge img {
  display: block;
}
@media (max-width: 47.4375em) {
  .site-footer {
    padding: 0 1.25rem 3.75rem;
  }
  .info {
    grid-template-columns: minmax(0, 1fr);
    gap: 1.25rem;
  }
  .sitemap-grid {
    grid-template-columns: minmax(0, 1fr);
    gap: 0;
    padding: 0.5rem 0;
  }
  .grp {
    display: grid;
    grid-template-columns: 5.5em minmax(0, 1fr);
    gap: 0 0.75rem;
    padding: 0.75rem 0;
  }
  .grp + .grp {
    border-top: 1px solid var(--header-border);
  }
  .grp .group {
    margin: 0;
    line-height: 1.8;
  }
  .grp ul {
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem 1rem;
  }
  .sitemap li + li {
    margin-top: 0;
  }
  .grp a {
    display: inline-block;
    line-height: 1.8;
  }
  .col {
    padding: 0;
  }
  .col + .col {
    padding-top: 1.25rem;
    border-top: 1px solid var(--header-border);
    border-left: 0;
  }
  .legal {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 0 1.5rem;
  }
  .legal li + li {
    margin-top: 0;
  }
  .legal a {
    display: inline-block;
    line-height: 1.8;
  }
  .col:last-child {
    text-align: center;
  }
  .col:last-child .badge {
    justify-content: center;
  }
}
</style>
