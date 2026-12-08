<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useDialogs } from '../../stores/dialog'
import BrandIcon from '../BrandIcon.vue'
import { feedbackOpen } from '../../lib/features'

const { t } = useI18n()
const route = useRoute()
const dialogs = useDialogs()
const open = ref(false)
const root = ref<HTMLElement | null>(null)
const button = ref<HTMLButtonElement | null>(null)

const items = [
  { to: '/about', label: '關於本站' },
  { to: '/about/sources', label: t('footer.sources') },
  { to: '/developers', label: t('footer.apiDocs'), narrow: true },
  ...(feedbackOpen ? [{ to: '/feedback/want', label: '意見交流', narrow: true }] : []),
  { to: '/sitemap', label: '網站導覽' },
]

function close(focus = false) {
  if (!open.value) return
  open.value = false
  if (focus) button.value?.focus()
}
function showIntro() {
  close()
  dialogs.intro = true
}
function onDocClick(e: MouseEvent) {
  if (root.value && !root.value.contains(e.target as Node)) close()
}
function onFocusOut(e: FocusEvent) {
  const next = e.relatedTarget as Node | null
  if (next && root.value && !root.value.contains(next)) close()
}
watch(
  () => route.fullPath,
  () => close(),
)
onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))
</script>

<template>
  <div ref="root" class="about" @keydown.esc="close(true)" @focusout="onFocusOut">
    <button
      ref="button"
      type="button"
      class="toggle"
      :aria-label="t('nav.about')"
      :title="t('nav.about')"
      aria-controls="about-menu"
      :aria-expanded="open ? 'true' : 'false'"
      @click="open = !open"
    >
      <span class="mi" aria-hidden="true">info</span>
    </button>
    <ul v-if="open" id="about-menu" class="menu">
      <li v-for="it in items" :key="it.to" :class="{ narrow: it.narrow }">
        <RouterLink :to="it.to">{{ it.label }}</RouterLink>
      </li>
      <li>
        <button type="button" @click="showIntro">使用說明</button>
      </li>
      <li class="sep" role="separator"></li>
      <li>
        <a class="ext" href="https://line.dashboard.tw/"><BrandIcon name="line" />LINE 官方帳號</a>
      </li>
      <li>
        <a class="ext" href="https://discord.gg/gU5gndueZH" rel="noopener"
          ><BrandIcon name="discord" />Discord</a
        >
      </li>
    </ul>
  </div>
</template>

<style scoped>
@media (min-width: 75em) {
  .narrow {
    display: none;
  }
}
.about {
  position: relative;
  flex-shrink: 0;
}
.toggle {
  display: grid;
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
.toggle:hover,
.toggle[aria-expanded='true'] {
  background: rgb(255 255 255 / 10%);
}
.menu {
  position: absolute;
  right: 0;
  top: calc(100% + 6px);
  z-index: 60;
  min-width: 11rem;
  margin: 0;
  padding: 0.35rem;
  list-style: none;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
  box-shadow: 0 6px 24px rgb(0 0 0 / 35%);
}
.menu a,
.menu button {
  display: block;
  width: 100%;
  border: 0;
  background: transparent;
  font-family: inherit;
  text-align: left;
  cursor: pointer;
  padding: 0.55rem 0.75rem;
  border-radius: 6px;
  color: var(--text-primary);
  font-size: 1rem;
  text-decoration: none;
  white-space: nowrap;
}
.menu a:hover,
.menu button:hover {
  background: var(--surface-muted);
}
.menu .ext {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}
.sep {
  margin: 0.3rem 0.4rem;
  border-top: 1px solid var(--border);
}
@media (max-width: 44.9375em) {
  .menu {
    position: fixed;
    top: calc(var(--header-base-h) + 6px);
    right: 0.5rem;
  }
}
</style>
