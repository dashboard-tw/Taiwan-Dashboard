<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import SiteFooter from './components/layout/SiteFooter.vue'
import SiteHeader from './components/layout/SiteHeader.vue'
import AlertMarquee from './components/layout/AlertMarquee.vue'
import RefreshClock from './components/layout/RefreshClock.vue'
import ModeFab from './components/layout/ModeFab.vue'
import { useViewMode } from './composables/useViewMode'
import { restartCountdown } from './composables/useRefreshClock'
import { refreshMs } from './lib/topics'
import SiteSidebar from './components/layout/SiteSidebar.vue'
import ComponentInfoDialog from './components/dialogs/ComponentInfoDialog.vue'
import DownloadDialog from './components/dialogs/DownloadDialog.vue'
import EmbedDialog from './components/dialogs/EmbedDialog.vue'
import IntroDialog from './components/dialogs/IntroDialog.vue'
import LoginDialog from './components/dialogs/LoginDialog.vue'
import AskDialog from './components/dialogs/AskDialog.vue'
import { useDialogs } from './stores/dialog'
import { useMediaQuery } from './composables/useMediaQuery'
import { prefetchDashboards } from './api/client'

const route = useRoute()
const { onDashboard } = useViewMode()
const bare = computed(() => route.meta.bare === true)
const standalone = computed(() => route.meta.standalone === true)

const narrow = useMediaQuery('(max-width: 62.4375em)')
const COLLAPSED_KEY = 'dashboardtw:sidebar-collapsed'
const collapsed = ref(readCollapsed())
const drawerOpen = ref(false)

function readCollapsed(): boolean {
  try {
    return localStorage.getItem(COLLAPSED_KEY) === '1'
  } catch {
    return false
  }
}

function toggleCollapsed() {
  collapsed.value = !collapsed.value
  try {
    localStorage.setItem(COLLAPSED_KEY, collapsed.value ? '1' : '0')
  } catch {}
}

const dialogs = useDialogs()

onMounted(() => {
  const path = window.location.pathname
  if (bare.value || path.startsWith('/admin') || path.startsWith('/oauth/')) return
  dialogs.showIntroOnce()
})

onMounted(() => {
  if (bare.value) return
  const idle = window.requestIdleCallback ?? ((cb: () => void) => setTimeout(cb, 1500))
  idle(() => void prefetchDashboards())
})

watch(
  () => route.fullPath,
  () => (drawerOpen.value = false),
)

watch(
  () => route.path,
  () => restartCountdown(refreshMs(route.params.topic as string | undefined)),
  { immediate: true },
)
</script>

<template>
  <LoginDialog v-if="!route.path.startsWith('/embed/')" />
  <IntroDialog v-if="!bare" />
  <AskDialog />
  <RouterView v-if="bare" />
  <template v-else>
    <a class="skip" href="#main">跳到主要內容</a>
    <RouterLink class="skip" to="/sitemap">網站導覽</RouterLink>
    <SiteHeader
      :sidebar-open="drawerOpen && narrow"
      :no-sidebar="standalone"
      @toggle-sidebar="drawerOpen = !drawerOpen"
    />
    <AlertMarquee />
    <div class="shell" :class="{ standalone, wide: route.meta.admin === true }">
      <SiteSidebar
        v-if="!standalone"
        :collapsed="collapsed && !narrow"
        :open="drawerOpen && narrow"
        @toggle-collapsed="toggleCollapsed"
        @close="drawerOpen = false"
      />
      <div class="content">
        <main id="main" tabindex="-1" :class="{ 'has-fab': onDashboard }">
          <RouterView />
        </main>
        <SiteFooter v-if="!route.path.endsWith('/map') && !route.meta.docs" />
      </div>
    </div>
    <RefreshClock :raised="route.path.endsWith('/map')" />
    <ModeFab />
    <ComponentInfoDialog />
    <DownloadDialog />
    <EmbedDialog />
  </template>
</template>

<style scoped>
.shell {
  display: flex;
  align-items: stretch;
}
.content {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  min-height: calc(100vh - var(--header-h));
}
.content > main {
  flex: 1 0 auto;
}
@media (max-width: 44.9375em) {
  .content > main.has-fab {
    padding-bottom: 4rem;
  }
}
</style>
