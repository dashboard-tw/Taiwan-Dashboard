<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { RouterLink, useRoute } from 'vue-router'
import ErrorScreen from '../components/ErrorScreen.vue'
import { usePageTitle } from '../composables/usePageTitle'

const { t } = useI18n()
usePageTitle(t('notFound.title'))
const route = useRoute()
</script>

<template>
  <ErrorScreen
    :title="t('notFound.title')"
    subtitle="網址可能打錯，或頁面已經移除"
    icon="missing"
    why="為什麼會看到這個頁面？"
    what="我可以怎麼做？"
  >
    <template #why>
      <p>這個網址沒有對應的頁面。可能是網址打錯，或是舊的頁面已經移除。</p>
      <p class="path">
        <code>{{ route.path.slice(0, 200) }}</code>
      </p>
    </template>
    <template #what>
      <p>檢查網址有沒有打錯，或從首頁和網站導覽找你要的資料。</p>
      <div class="actions">
        <RouterLink to="/" class="btn primary">{{ t('notFound.back') }}</RouterLink>
        <RouterLink to="/sitemap" class="btn">網站導覽</RouterLink>
      </div>
    </template>
  </ErrorScreen>
</template>
