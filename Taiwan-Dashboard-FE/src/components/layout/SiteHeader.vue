<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { useViewMode } from '../../composables/useViewMode'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useAuth } from '../../stores/auth'
import { useDialogs } from '../../stores/dialog'
import AboutMenu from './AboutMenu.vue'
import BrandMark from './BrandMark.vue'
import DisplaySettings from './DisplaySettings.vue'
import { feedbackOpen } from '../../lib/features'

defineProps<{ sidebarOpen?: boolean; noSidebar?: boolean }>()
defineEmits<{ toggleSidebar: [] }>()

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuth()
const dialogs = useDialogs()
void auth.load()

const menuOpen = ref(false)
const menuEl = ref<HTMLElement | null>(null)
function closeMenu(e: MouseEvent) {
  if (menuEl.value && !menuEl.value.contains(e.target as Node)) menuOpen.value = false
}
onMounted(() => document.addEventListener('click', closeMenu))
onBeforeUnmount(() => document.removeEventListener('click', closeMenu))
async function logout() {
  menuOpen.value = false
  await auth.logout()
  if (route.meta.admin || route.meta.auth) void router.push('/')
}

const { isMap, onDashboard, overviewTo, mapTo } = useViewMode()
const section = computed(() =>
  route.path.startsWith('/developers')
    ? 'developers'
    : route.path.startsWith('/feedback')
      ? 'feedback'
      : null,
)
const initial = computed(() => Array.from(auth.me?.display_name.trim() || '?')[0])
const avatarFailed = ref(false)
const avatarSrc = computed(() => (auth.me ? `/api/v1/me/avatar?u=${auth.me.id}` : ''))
watch(avatarSrc, () => (avatarFailed.value = false))
</script>

<template>
  <header class="site-header">
    <button
      v-if="!noSidebar"
      type="button"
      class="icon-btn menu-toggle"
      :aria-label="t('nav.menu')"
      :aria-expanded="sidebarOpen ? 'true' : 'false'"
      aria-controls="site-sidebar"
      @click="$emit('toggleSidebar')"
    >
      <span class="mi" aria-hidden="true">menu</span>
    </button>

    <RouterLink to="/" class="brand">
      <BrandMark class="logo" />
      <span class="names">
        <span class="name-zh">{{ t('site.title') }}</span>
        <span class="name-en">{{ t('site.nameEn') }}</span>
      </span>
    </RouterLink>

    <nav class="tabs" aria-label="顯示模式">
      <RouterLink :to="overviewTo" :aria-current="onDashboard && !isMap ? 'page' : undefined">{{
        t('header.overview')
      }}</RouterLink>
      <RouterLink :to="mapTo" :aria-current="onDashboard && isMap ? 'page' : undefined">{{
        t('header.mapMode')
      }}</RouterLink>
    </nav>

    <div class="tools">
      <RouterLink
        to="/developers"
        class="text-link"
        :class="{ on: section === 'developers' }"
        :aria-current="section === 'developers' ? 'page' : undefined"
        :title="t('header.api')"
        ><span class="mi" aria-hidden="true">code</span
        ><span class="label">{{ t('header.api') }}</span></RouterLink
      >
      <RouterLink
        v-if="feedbackOpen"
        to="/feedback/want"
        class="text-link"
        :class="{ on: section === 'feedback' }"
        :aria-current="section === 'feedback' ? 'page' : undefined"
        :title="t('header.feedback')"
        ><span class="mi" aria-hidden="true">forum</span
        ><span class="label">{{ t('header.feedback') }}</span></RouterLink
      >
      <DisplaySettings />
      <AboutMenu />
      <div v-if="auth.me" ref="menuEl" class="user" @keydown.esc="menuOpen = false">
        <button
          type="button"
          class="user-btn"
          :title="auth.me.display_name"
          :aria-expanded="menuOpen"
          @click="menuOpen = !menuOpen"
        >
          <img
            v-if="!avatarFailed"
            class="user-img"
            :src="avatarSrc"
            alt=""
            @error="avatarFailed = true"
          /><span v-else class="mi" aria-hidden="true">account_circle</span
          ><span class="user-name">{{ auth.me.display_name }}</span>
        </button>
        <div v-if="menuOpen" class="user-menu">
          <div class="um-head">
            <img v-if="!avatarFailed" class="um-avatar" :src="avatarSrc" alt="" />
            <span v-else class="um-avatar" aria-hidden="true">{{ initial }}</span>
            <span class="um-who">
              <strong>{{ auth.me.display_name }}</strong>
              <small>{{ auth.isAdmin ? '管理員' : '一般會員' }}</small>
            </span>
          </div>
          <ul>
            <li>
              <RouterLink to="/me" @click="menuOpen = false">
                <span class="mi" aria-hidden="true">space_dashboard</span>個人總覽
              </RouterLink>
            </li>
            <li>
              <RouterLink to="/me/api/keys" @click="menuOpen = false">
                <span class="mi" aria-hidden="true">key</span>API 憑證
              </RouterLink>
            </li>
            <li>
              <RouterLink to="/me/showcase" @click="menuOpen = false">
                <span class="mi" aria-hidden="true">apps</span>我的應用
              </RouterLink>
            </li>
            <li>
              <RouterLink to="/me/partner" @click="menuOpen = false">
                <span class="mi" aria-hidden="true">handshake</span>合作夥伴專區
              </RouterLink>
            </li>
          </ul>
          <ul>
            <li>
              <RouterLink to="/me/settings" @click="menuOpen = false">
                <span class="mi" aria-hidden="true">manage_accounts</span>帳號設定
              </RouterLink>
            </li>
            <li v-if="auth.isAdmin">
              <RouterLink to="/admin" @click="menuOpen = false">
                <span class="mi" aria-hidden="true">admin_panel_settings</span>後台
              </RouterLink>
            </li>
          </ul>
          <ul>
            <li>
              <button type="button" class="um-out" @click="logout">
                <span class="mi" aria-hidden="true">logout</span>登出
              </button>
            </li>
          </ul>
        </div>
      </div>
      <button
        v-else-if="auth.loaded"
        type="button"
        class="login-link"
        aria-haspopup="dialog"
        @click="dialogs.openLogin(route.fullPath)"
      >
        登入
      </button>
    </div>
  </header>
</template>

<style scoped>
.site-header {
  position: sticky;
  top: 0;
  z-index: 50;
  display: flex;
  align-items: center;
  gap: 0.6rem;
  height: var(--header-base-h);
  padding: 0 min(1rem, 16px);
  background: var(--header-bg);
  color: #ffffff;
  border-bottom: 1px solid var(--header-border);
}
.brand {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.6rem;
  color: inherit;
  text-decoration: none;
}
.logo {
  width: min(2.125rem, 36px);
  height: min(2.125rem, 36px);
}
.names {
  display: flex;
  flex-direction: column;
  line-height: 1.15;
}
.name-zh {
  font-size: 1.2rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  white-space: nowrap;
}
.name-en {
  font-size: 0.75rem;
  color: #c3c3c3;
}
.tabs {
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  gap: 1.25rem;
  height: 100%;
}
.tabs a {
  display: flex;
  align-items: center;
  padding: 0 0.25rem;
  color: #ffffff;
  text-decoration: none;
  border-bottom: 2px solid transparent;
}
.tabs a[aria-current='page'] {
  color: var(--header-accent);
  border-bottom-color: var(--header-accent);
}
.tabs a:hover {
  color: var(--header-accent);
}
.tools {
  display: flex;
  min-width: 0;
  gap: 0.25rem;
  margin-left: auto;
}
.text-link {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 4px;
  height: 2.4rem;
  padding: 0 0.6rem;
  border-radius: 8px;
  color: #ffffff;
  font-size: var(--font-ms);
  text-decoration: none;
  white-space: nowrap;
}
.text-link .mi {
  font-size: 1.15rem;
}
.text-link:hover {
  background: rgb(255 255 255 / 10%);
}
.text-link.on {
  color: var(--header-accent);
}
@media (max-width: 74.9375em) {
  .text-link {
    display: none;
  }
}
:root[data-font] .text-link .label {
  display: none;
}
:root[data-font] .text-link {
  justify-content: center;
  width: min(2.4rem, 44px);
  height: min(2.4rem, 44px);
  padding: 0;
}
:root[data-font] .text-link .mi {
  font-size: min(1.15rem, 22px);
}
.icon-btn {
  display: grid;
  flex-shrink: 0;
  place-items: center;
  width: min(2.4rem, 44px);
  height: min(2.4rem, 44px);
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: #ffffff;
  font-size: min(1.15rem, 22px);
  cursor: pointer;
}
.icon-btn:hover {
  background: rgb(255 255 255 / 10%);
}
.user {
  position: relative;
  min-width: 0;
}
.user-btn {
  max-width: min(14rem, 100%);
  min-width: 0;
}
.user-btn .mi {
  flex-shrink: 0;
}
.user-img {
  flex-shrink: 0;
  width: 1.5rem;
  height: 1.5rem;
  border-radius: 50%;
  object-fit: cover;
}
.user-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.user-btn,
.login-link {
  display: flex;
  align-items: center;
  gap: 4px;
  height: 2.4rem;
  padding: 0 0.6rem;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: #ffffff;
  font-size: var(--font-ms);
  text-decoration: none;
  cursor: pointer;
}
.login-link {
  flex-shrink: 0;
  font-size: var(--font-m);
  white-space: nowrap;
}
.user-btn:hover,
.login-link:hover {
  background: rgb(255 255 255 / 10%);
}
.user-menu {
  position: absolute;
  right: 0;
  top: calc(100% + 6px);
  z-index: 20;
  width: 15rem;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
  box-shadow: 0 18px 40px -16px rgb(0 0 0 / 60%);
}
.um-head {
  display: flex;
  gap: 0.7rem;
  align-items: center;
  padding: 0.9rem 1rem;
}
.um-avatar {
  object-fit: cover;
  display: grid;
  flex: none;
  place-items: center;
  width: 2.4rem;
  height: 2.4rem;
  border-radius: 50%;
  background: linear-gradient(135deg, #2fafdf, #4bbda6);
  color: #ffffff;
  font-weight: 700;
}
.um-who {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.um-who strong {
  overflow: hidden;
  color: var(--text-primary);
  text-overflow: ellipsis;
  white-space: nowrap;
}
.um-who small {
  color: var(--text-muted);
  font-size: 0.78rem;
}
.user-menu ul {
  margin: 0;
  padding: 0.35rem;
  list-style: none;
  border-top: 1px solid var(--border);
}
.user-menu a,
.user-menu button {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  width: 100%;
  padding: 0.5rem 0.65rem;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--text-primary);
  font-size: 0.925rem;
  text-decoration: none;
  cursor: pointer;
}
.user-menu .mi {
  color: var(--text-muted);
  font-size: 1.15rem;
}
.user-menu a:hover,
.user-menu button:hover {
  background: var(--surface-muted);
}
.user-menu a[aria-current='page'] {
  background: var(--accent-soft);
  color: var(--accent);
}
.user-menu a[aria-current='page'] .mi {
  color: var(--accent);
}
.user-menu .um-out,
.user-menu .um-out .mi {
  color: var(--danger-text);
}
.menu-toggle {
  display: none;
  margin-left: -0.5rem;
}
:root[data-font] .tabs {
  position: static;
  transform: none;
  margin-left: auto;
  white-space: nowrap;
}
@media (max-width: 74.9375em) {
  :root[data-font] .names {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
}
@media (max-width: 62.4375em) {
  .menu-toggle {
    display: grid;
  }
  .tabs {
    position: static;
    transform: none;
    margin-left: auto;
    white-space: nowrap;
  }
}
@media (max-width: 44.9375em) {
  .tabs,
  .name-en {
    display: none;
  }
  .name-zh {
    font-size: 1.05rem;
  }
  .tools {
    gap: 0;
  }
  .login-link {
    padding: 0 0.4rem;
    font-size: var(--font-ms);
  }
}
</style>
