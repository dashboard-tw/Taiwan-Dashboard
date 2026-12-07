<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { siteStats } from '../../lib/presence'
import { formatNumber } from '../../lib/format'

const { t } = useI18n()
const badge = '/badges/accessibility-aa.png'
const agplBadge = '/badges/agplv3.png'
</script>

<template>
  <footer class="site-footer">
    <p>{{ t('site.unofficialNotice') }}</p>
    <nav aria-label="頁尾">
      <RouterLink to="/sitemap">網站導覽</RouterLink>
      <RouterLink to="/about">{{ t('nav.about') }}</RouterLink>
      <RouterLink to="/about#sources">{{ t('footer.sources') }}</RouterLink>
      <RouterLink to="/developers">{{ t('footer.apiDocs') }}</RouterLink>
      <RouterLink to="/showcase/app">{{ t('footer.apps') }}</RouterLink>
      <RouterLink to="/feedback/want">意見交流</RouterLink>
      <a href="https://transparency.dashboard.tw">透明度報告</a>
      <RouterLink to="/privacy">{{ t('footer.privacy') }}</RouterLink>
      <RouterLink to="/terms">{{ t('footer.terms') }}</RouterLink>
      <a href="https://www.youtube.com/watch?v=RBH7fTgMCIU" rel="noopener">介紹影片</a>
      <a href="https://github.com/dashboard-tw" rel="noopener">GitHub</a>
      <a href="https://discord.gg/gU5gndueZH" rel="noopener">Discord</a>
      <a href="https://line.dashboard.tw/">LINE 官方帳號</a>
    </nav>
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
      瀏覽人次：{{ formatNumber(siteStats.visits, 0) }}｜目前在線：{{
        formatNumber(siteStats.online, 0)
      }}
    </p>
  </footer>
</template>

<style scoped>
.site-footer {
  margin-top: 2rem;
  padding: 1.5rem 1rem 2rem;
  border-top: 1px solid var(--border);
  font-size: 0.85rem;
  color: var(--text-muted);
  text-align: center;
}
p {
  margin: 0 0 0.6rem;
}
.badge {
  margin: 0.8rem 0 0;
}
.badge {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.5rem;
}
.badge img {
  display: inline-block;
  vertical-align: middle;
}
.stats {
  margin: 0.8rem 0 0;
  font-variant-numeric: tabular-nums;
}
nav {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.4rem 1.2rem;
}
a {
  color: var(--text-secondary);
}
</style>
