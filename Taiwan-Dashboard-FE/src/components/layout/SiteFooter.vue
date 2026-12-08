<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { siteStats } from '../../lib/presence'
import { formatNumber } from '../../lib/format'
import BrandMark from './BrandMark.vue'
import { feedbackOpen } from '../../lib/features'

const { t } = useI18n()
const badge = '/badges/accessibility-aa.png'
const agplBadge = '/badges/agplv3.png'
</script>

<template>
  <footer class="site-footer">
    <div class="main">
      <div class="brand">
        <p class="name"><BrandMark class="logo" />{{ t('site.title') }}</p>
        <p class="notice">{{ t('site.unofficialNotice') }}</p>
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
      </div>
      <nav aria-label="頁尾" class="groups">
        <div>
          <p id="ft-site" class="group">本站</p>
          <ul aria-labelledby="ft-site">
            <li>
              <RouterLink to="/about">{{ t('nav.about') }}</RouterLink>
            </li>
            <li>
              <RouterLink to="/about/sources">{{ t('footer.sources') }}</RouterLink>
            </li>
            <li><a href="https://transparency.dashboard.tw">透明度報告</a></li>
            <li><RouterLink to="/sitemap">網站導覽</RouterLink></li>
          </ul>
        </div>
        <div>
          <p id="ft-dev" class="group">資料與開發</p>
          <ul aria-labelledby="ft-dev">
            <li>
              <RouterLink to="/developers">{{ t('footer.apiDocs') }}</RouterLink>
            </li>
            <li>
              <RouterLink to="/showcase/app">{{ t('footer.apps') }}</RouterLink>
            </li>
            <li v-if="feedbackOpen"><RouterLink to="/feedback/want">意見交流</RouterLink></li>
            <li><a href="https://github.com/dashboard-tw" rel="noopener">GitHub</a></li>
          </ul>
        </div>
        <div>
          <p id="ft-community" class="group">社群</p>
          <ul aria-labelledby="ft-community">
            <li><a href="https://discord.gg/gU5gndueZH" rel="noopener">Discord</a></li>
            <li><a href="https://line.dashboard.tw/">LINE 官方帳號</a></li>
            <li>
              <a href="https://www.youtube.com/watch?v=RBH7fTgMCIU" rel="noopener">介紹影片</a>
            </li>
          </ul>
        </div>
      </nav>
    </div>
    <div class="bottom">
      <p class="legal">
        <RouterLink to="/privacy">{{ t('footer.privacy') }}</RouterLink>
        <RouterLink to="/terms">{{ t('footer.terms') }}</RouterLink>
      </p>
      <p v-if="siteStats" class="stats">
        瀏覽人次 {{ formatNumber(siteStats.visits, 0) }}｜目前在線
        {{ formatNumber(siteStats.online, 0) }}
      </p>
    </div>
  </footer>
</template>

<style scoped>
.site-footer {
  margin-top: 2.5rem;
  padding: 2.5rem 2rem 3.75rem;
  border-top: 1px solid var(--border);
  background: var(--surface);
  font-size: 0.9rem;
  color: var(--text-muted);
}
p {
  margin: 0;
}
.main {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) minmax(0, 3fr);
  gap: 2rem 3rem;
}
.name {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  color: var(--text-primary);
  font-size: 1.15rem;
  font-weight: 600;
}
.logo {
  width: 1.9rem;
  height: 1.9rem;
}
.notice {
  max-width: 24em;
  margin-top: 0.75rem;
  line-height: 1.7;
}
.badge {
  display: flex;
  gap: 0.5rem;
  margin-top: 1rem;
}
.badge img {
  display: block;
}
.groups {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1.5rem 2rem;
}
.group {
  margin-bottom: 0.8rem;
  color: var(--text-primary);
  font-weight: 600;
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
li + li {
  margin-top: 0.55rem;
}
a {
  color: var(--text-secondary);
  text-decoration: none;
}
a:hover {
  color: var(--accent);
  text-decoration: underline;
}
.bottom {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 0.5rem 1.5rem;
  margin-top: 2rem;
  padding-top: 1.1rem;
  border-top: 1px solid var(--border);
  font-size: 0.85rem;
}
.legal {
  display: flex;
  gap: 1.25rem;
}
.legal a {
  text-decoration: underline;
}
.stats {
  font-variant-numeric: tabular-nums;
}
@media (max-width: 62em) {
  .main {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 30em) {
  .site-footer {
    padding: 2rem 1.25rem 3.75rem;
  }
  .groups {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
