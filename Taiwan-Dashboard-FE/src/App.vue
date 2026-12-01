<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import SiteFooter from './components/layout/SiteFooter.vue'
import SiteHeader from './components/layout/SiteHeader.vue'
import AlertMarquee from './components/layout/AlertMarquee.vue'
import RefreshClock from './components/layout/RefreshClock.vue'
import { restartCountdown } from './composables/useRefreshClock'
import { refreshMs } from './lib/topics'
import SiteSidebar from './components/layout/SiteSidebar.vue'
import ComponentInfoDialog from './components/dialogs/ComponentInfoDialog.vue'
import DownloadDialog from './components/dialogs/DownloadDialog.vue'
import EmbedDialog from './components/dialogs/EmbedDialog.vue'
import IntroDialog from './components/dialogs/IntroDialog.vue'
import LoginDialog from './components/dialogs/LoginDialog.vue'
import { useDialogs } from './stores/dialog'
import { useMediaQuery } from './composables/useMediaQuery'
import { prefetchDashboards } from './api/client'

const route = useRoute()
const bare = computed(() => route.meta.bare === true)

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
const searchRouter = useRouter()
function searchShortcut(e: KeyboardEvent) {
  if (e.key !== '/' || e.ctrlKey || e.metaKey || e.altKey) return
  const t = e.target as HTMLElement | null
  if (t && (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName))) return
  e.preventDefault()
  void searchRouter.push({ path: '/components', query: { focus: '1' } })
}
onMounted(() => window.addEventListener('keydown', searchShortcut))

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
  <RouterView v-if="bare" />
  <template v-else>
    <a class="skip" href="#main">跳到主要內容</a>
    <RouterLink class="skip" to="/sitemap">網站導覽</RouterLink>
    <SiteHeader :sidebar-open="drawerOpen && narrow" @toggle-sidebar="drawerOpen = !drawerOpen" />
    <AlertMarquee />
    <div class="shell">
      <SiteSidebar
        :collapsed="collapsed && !narrow"
        :open="drawerOpen && narrow"
        @toggle-collapsed="toggleCollapsed"
        @close="drawerOpen = false"
      />
      <div class="content">
        <main id="main" tabindex="-1">
          <RouterView />
        </main>
        <SiteFooter v-if="!route.path.endsWith('/map')" />
      </div>
    </div>
    <RefreshClock :raised="route.path.endsWith('/map')" />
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
  flex: 1;
  min-width: 0;
}
</style>
