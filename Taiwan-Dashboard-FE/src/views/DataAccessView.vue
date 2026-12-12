<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { getCatalog } from '../api/catalog'
import { getComponent } from '../api/client'
import ErrorScreen from '../components/ErrorScreen.vue'
import { usePageTitle } from '../composables/usePageTitle'
import { useAuth } from '../stores/auth'

usePageTitle('這個網址不開放直接使用')

const route = useRoute()
const auth = useAuth()

const from = computed(() => {
  const v = String(route.query.from ?? '')
  return v.startsWith('/api/v1/') && v.length <= 200 ? v : ''
})
const slug = computed(
  () => from.value.match(/^\/api\/v1\/components\/([a-z0-9-]+)(\/|$)/)?.[1] ?? '',
)

const component = ref<{ slug: string; name: string } | null>(null)
const datasets = ref<{ id: string; name: string }[]>([])

watch(
  slug,
  async (s) => {
    component.value = null
    datasets.value = []
    if (!s) return
    try {
      const [c, cat] = await Promise.all([getComponent(s), getCatalog()])
      component.value = { slug: c.slug, name: c.name }
      const names = new Map(cat.datasets.map((d) => [d.id, d.name]))
      datasets.value = c.dataset_ids
        .filter((id) => names.has(id))
        .map((id) => ({ id, name: names.get(id) ?? id }))
    } catch {
      component.value = null
    }
  },
  { immediate: true },
)

const keyLink = computed(() => (auth.me ? '/me/api/keys' : '/login?redirect=/me/api/keys'))
</script>

<template>
  <ErrorScreen
    title="這個網址不開放直接使用"
    subtitle="這是臺灣儀表板網頁專用的資料網址"
    icon="lock"
    why="為什麼會看到這個頁面？"
    what="我可以怎麼做？"
    :ray="String(route.query.ray ?? '')"
  >
    <template #why>
      <p>這個網址只給臺灣儀表板的網頁讀取。直接開啟或從其他程式讀取都會被擋下。</p>
      <p v-if="from" class="path">
        <code>{{ from }}</code>
      </p>
      <p v-if="component">
        這筆資料屬於「<RouterLink :to="`/components/${component.slug}`">{{
          component.name
        }}</RouterLink
        >」圖表。
      </p>
    </template>
    <template #what>
      <p>改用開放資料 API。憑證免費申請，申請後就能讀取。</p>
      <ul v-if="datasets.length">
        <li v-for="d in datasets" :key="d.id">
          <RouterLink :to="`/developers/datasets/${d.id}`">{{ d.name }}</RouterLink>
        </li>
      </ul>
      <div class="actions">
        <RouterLink
          :to="keyLink"
          class="btn primary"
          :style="auth.loaded ? undefined : { visibility: 'hidden' }"
        >
          {{ auth.me ? '我的 API 憑證' : '申請 API 憑證' }}
        </RouterLink>
        <RouterLink to="/developers" class="btn">API 文件</RouterLink>
      </div>
    </template>
  </ErrorScreen>
</template>
