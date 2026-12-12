<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { listComponents, type ComponentSummary } from '../../api/admin'
import BarRank from '../../components/dash/BarRank.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { rememberCount, rememberedCount } from '../../lib/rememberCount'
import { TOPIC_LABELS } from '../../lib/topics'

usePageTitle('元件')
const router = useRouter()

const TOPICS = TOPIC_LABELS
const COLUMNS = ['元件', '主題', '狀態', '所在儀表板', '版本', '最後修改', '']
const skeletonRows = rememberedCount('admin-components', 8)

const list = ref<ComponentSummary[] | null>(null)
const error = ref('')
const q = ref('')

onMounted(async () => {
  try {
    list.value = await listComponents()
    rememberCount('admin-components', list.value.length)
  } catch {
    error.value = '元件清單暫時無法取得'
  }
})

const shown = computed(() => {
  const s = q.value.trim()
  return (list.value ?? []).filter((c) => !s || c.name.includes(s) || c.slug.includes(s))
})

const all = computed(() => list.value ?? [])
const published = computed(() => all.value.filter((c) => c.status === 'published').length)
const orphan = computed(
  () => all.value.filter((c) => c.status === 'published' && !c.dashboards.length).length,
)
const pubPct = computed(() =>
  all.value.length ? Math.round((published.value / all.value.length) * 100) : 0,
)
const byTopic = computed(() => {
  const m = new Map<string, number>()
  for (const c of all.value) m.set(c.topic, (m.get(c.topic) ?? 0) + 1)
  return [...m]
    .map(([t, value]) => ({ label: TOPICS[t as keyof typeof TOPICS] ?? t, value }))
    .sort((a, b) => b.value - a.value)
    .slice(0, 8)
})
const recent = computed(() =>
  [...all.value].sort((a, b) => b.updated_at.localeCompare(a.updated_at)).slice(0, 6),
)

function open(c: ComponentSummary) {
  void router.push({ name: 'admin-component', params: { slug: c.slug } })
}

function time(iso: string) {
  return new Date(iso).toLocaleString('zh-TW', {
    timeZone: 'Asia/Taipei',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}
</script>

<template>
  <div>
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">widgets</span>元件</h1>
      <span class="tools">
        <input
          v-model="q"
          class="input search"
          type="search"
          placeholder="搜尋名稱或代碼"
          aria-label="搜尋元件"
        />
        <RouterLink class="btn-highlight" :to="{ name: 'admin-component-new' }">
          <span class="mi" aria-hidden="true">add</span>新增元件
        </RouterLink>
      </span>
    </div>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>

    <div class="grid">
      <div class="stat s3">
        <span class="stat-label"><span class="chip mi" aria-hidden="true">widgets</span>元件</span>
        <span class="stat-value">{{ list ? all.length : '—' }}<small>個</small></span>
      </div>
      <div class="stat s3">
        <span class="stat-label"><span class="chip mi" aria-hidden="true">public</span>已發布</span>
        <span class="stat-value"
          >{{ published }}<small>個，{{ pubPct }}%</small></span
        >
        <span class="meter"><span :style="{ width: `${pubPct}%` }"></span></span>
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">edit_note</span>草稿</span
        >
        <span class="stat-value">{{ all.length - published }}<small>個</small></span>
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">link_off</span>沒放進儀表板</span
        >
        <span class="stat-value">{{ orphan }}<small>個</small></span>
        <span class="stat-note">已發布但沒有儀表板使用</span>
      </div>

      <section class="card block s8">
        <table>
          <thead>
            <tr>
              <th v-for="c in COLUMNS" :key="c">{{ c }}</th>
            </tr>
          </thead>
          <tbody v-if="list">
            <tr
              v-for="c in shown"
              :key="c.slug"
              class="clickable"
              tabindex="0"
              @click="open(c)"
              @keydown.enter="open(c)"
            >
              <td>
                <strong>{{ c.name }}</strong
                ><span class="sub">{{ c.slug }}</span>
              </td>
              <td>{{ TOPICS[c.topic] ?? c.topic }}</td>
              <td>
                <span :class="['badge', c.status === 'published' ? 'ok' : 'muted']">{{
                  c.status === 'published' ? '已發布' : '草稿'
                }}</span>
              </td>
              <td :class="{ muted: !c.dashboards.length }">
                {{ c.dashboards.length ? c.dashboards.join('、') : '沒有' }}
              </td>
              <td>{{ c.versions }}</td>
              <td>{{ time(c.updated_at) }}</td>
              <td>
                <RouterLink
                  class="btn"
                  :to="{ name: 'admin-component-new', query: { from: c.slug } }"
                  @click.stop
                >
                  <span class="mi" aria-hidden="true">content_copy</span>複製
                </RouterLink>
              </td>
            </tr>
            <tr v-if="shown.length === 0">
              <td :colspan="COLUMNS.length" class="muted">沒有符合的元件</td>
            </tr>
          </tbody>
          <tbody v-else>
            <tr v-for="i in skeletonRows" :key="i">
              <td v-for="c in COLUMNS" :key="c"><span class="skeleton cell"></span></td>
            </tr>
          </tbody>
        </table>
      </section>
      <div class="side s4">
        <section class="panel">
          <div class="panel-head"><h2>主題</h2></div>
          <BarRank :items="byTopic" unit="個" />
        </section>
        <section class="panel">
          <div class="panel-head"><h2>最近修改</h2></div>
          <ul class="recent">
            <li v-for="c in recent" :key="c.slug">
              <RouterLink :to="{ name: 'admin-component', params: { slug: c.slug } }">{{
                c.name
              }}</RouterLink>
              <span class="muted small">{{ time(c.updated_at) }}</span>
            </li>
            <li v-if="!recent.length" class="muted">沒有資料</li>
          </ul>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.grid > .block {
  margin-bottom: 0;
}
.side {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
.side .panel {
  margin: 0;
}
.recent {
  margin: 0;
  padding: 0;
  list-style: none;
}
.recent li {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.45rem 0;
  border-bottom: 1px solid var(--border);
  font-size: 0.875rem;
}
.recent li:last-child {
  border-bottom: 0;
}
.recent a {
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.search {
  width: 12rem;
}
.btn {
  text-decoration: none;
}
</style>
