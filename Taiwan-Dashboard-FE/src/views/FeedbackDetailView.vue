<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ApiError } from '../api/client'
import {
  getFeedbackDetail,
  getMyVotes,
  kindLabel,
  setVote,
  statusLabel,
  type FeedbackDetail,
} from '../api/feedback'
import { usePageTitle } from '../composables/usePageTitle'
import { useAuth } from '../stores/auth'

const props = defineProps<{ id: string }>()
const route = useRoute()
const auth = useAuth()

const item = ref<FeedbackDetail | null>(null)
const error = ref('')
const voted = ref(false)
const busy = ref(false)
usePageTitle(() => item.value?.title ?? '意見交流')

watch(
  () => props.id,
  async (id) => {
    item.value = null
    error.value = ''
    try {
      item.value = await getFeedbackDetail(Number(id))
    } catch (e) {
      error.value =
        e instanceof ApiError && e.status === 404 ? '找不到這則意見。' : '載入失敗，請稍後再試。'
    }
  },
  { immediate: true },
)

watch(
  [() => auth.me, () => props.id],
  async ([me, id]) => {
    voted.value = false
    if (!me) return
    try {
      voted.value = (await getMyVotes()).includes(Number(id))
    } catch {
      voted.value = false
    }
  },
  { immediate: true },
)

async function toggle() {
  if (!item.value || busy.value) return
  busy.value = true
  try {
    item.value.votes = await setVote(item.value.id, !voted.value)
    voted.value = !voted.value
  } catch {
    error.value = '操作失敗，請稍後再試。'
  } finally {
    busy.value = false
  }
}

interface Entry {
  key: string
  when: string | null
  title: string
  text: string
}

const entries = computed<Entry[]>(() => {
  const f = item.value
  if (!f) return []
  const list: Entry[] = []
  if (f.forwarded_to.length) {
    list.push({
      key: 'forward',
      when: f.forwarded_at,
      title: '轉交機關',
      text: `已轉交給${f.forwarded_to.join('、')}。`,
    })
  }
  if (f.reply) {
    list.push({ key: 'reply', when: f.replied_at, title: '回覆', text: f.reply })
  }
  return list
})

const back = computed(() => `/feedback/${item.value?.kind ?? 'want'}`)
const loginLink = computed(() => `/login?redirect=${encodeURIComponent(route.fullPath)}`)
const date = (s: string) => new Date(s).toLocaleDateString('zh-TW')
const time = (s: string) =>
  new Date(s).toLocaleString('zh-TW', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
</script>

<template>
  <div class="page detail">
    <p class="crumb">
      <RouterLink :to="back"
        ><span class="mi" aria-hidden="true">arrow_back</span>意見交流</RouterLink
      >
    </p>
    <p v-if="error" class="warn" role="alert">{{ error }}</p>
    <template v-else-if="item">
      <div class="page-title">
        <h1>{{ item.title }}</h1>
      </div>

      <table class="info">
        <tbody>
          <tr>
            <th scope="row">編號</th>
            <td>#{{ item.id }}</td>
          </tr>
          <tr>
            <th scope="row">類型</th>
            <td>{{ kindLabel(item.kind) }}</td>
          </tr>
          <tr v-if="item.component">
            <th scope="row">相關圖表</th>
            <td>
              <RouterLink :to="`/components/${item.component}`">{{
                item.component_name || item.component
              }}</RouterLink>
            </td>
          </tr>
          <tr>
            <th scope="row">說明</th>
            <td class="text">{{ item.body }}</td>
          </tr>
          <tr>
            <th scope="row">提出者</th>
            <td>{{ item.author ?? '匿名' }}</td>
          </tr>
          <tr>
            <th scope="row">提出日期</th>
            <td>{{ date(item.created_at) }}</td>
          </tr>
          <tr>
            <th scope="row">轉交機關</th>
            <td>{{ item.forwarded_to.length ? item.forwarded_to.join('、') : '無' }}</td>
          </tr>
          <tr>
            <th scope="row">處理狀態</th>
            <td>
              <span class="status" :class="item.status">{{
                statusLabel(item.status, item.kind)
              }}</span>
            </td>
          </tr>
          <tr>
            <th scope="row">我也要</th>
            <td class="vote-cell">
              <span>{{ item.votes }} 人</span>
              <button
                v-if="auth.me"
                type="button"
                class="vote"
                :aria-pressed="voted ? 'true' : 'false'"
                :disabled="busy"
                @click="toggle"
              >
                <span class="mi" aria-hidden="true">thumb_up</span>{{ voted ? '已按' : '我也要' }}
              </button>
              <RouterLink v-else-if="auth.loaded" :to="loginLink" class="vote">
                <span class="mi" aria-hidden="true">login</span>登入後按我也要
              </RouterLink>
            </td>
          </tr>
        </tbody>
      </table>

      <section class="replies" aria-labelledby="fb-replies">
        <h2 id="fb-replies">處理紀錄</h2>
        <p v-if="!entries.length" class="none">還沒有回覆。</p>
        <ol v-else>
          <li v-for="e in entries" :key="e.key" class="entry" :class="e.key">
            <span class="avatar" aria-hidden="true">
              <span class="mi">{{ e.key === 'forward' ? 'send' : 'chat' }}</span>
            </span>
            <div class="content">
              <p class="who">
                <span>臺灣儀表板</span>
                <span v-if="e.when" class="when">{{ time(e.when) }}</span>
              </p>
              <h3>{{ e.title }}</h3>
              <p class="text">{{ e.text }}</p>
            </div>
          </li>
        </ol>
      </section>
    </template>
    <div v-else class="info skeleton-box" aria-hidden="true">
      <span class="skeleton line"></span>
      <span class="skeleton line short"></span>
    </div>
  </div>
</template>

<style scoped>
.detail {
  max-width: 46em;
  margin-inline: auto;
}
.crumb {
  margin: 0 0 0.5rem;
  font-size: var(--font-s);
}
.crumb a {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--text-secondary);
  text-decoration: none;
}
.crumb a:hover {
  color: var(--accent);
}
.crumb .mi {
  font-size: 1rem;
}
h1 {
  overflow-wrap: anywhere;
}
.info {
  width: 100%;
  margin-bottom: 2rem;
  border: 1px solid var(--border);
  border-collapse: collapse;
  background: var(--surface);
}
.info th,
.info td {
  padding: 0.6rem 0.9rem;
  border-bottom: 1px solid var(--border);
  text-align: left;
  vertical-align: top;
}
.info th {
  width: 7em;
  background: var(--surface-muted);
  font-weight: 600;
  white-space: nowrap;
}
.info td a {
  color: var(--accent);
}
.text {
  line-height: 1.7;
  white-space: pre-line;
  overflow-wrap: anywhere;
}
.status {
  padding: 2px 8px;
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.status.done,
.status.replied {
  background: var(--accent-soft);
  color: var(--accent);
}
.vote-cell {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
}
.vote {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 12px;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  font-size: var(--font-s);
  text-decoration: none;
  cursor: pointer;
}
.vote:hover {
  border-color: var(--accent);
}
.vote[aria-pressed='true'] {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}
.vote .mi {
  font-size: 1rem;
}
.replies h2 {
  margin: 0 0 0.75rem;
}
.replies ol {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.none {
  margin: 0;
  padding: 1.25rem;
  border: 1px dashed var(--border);
  border-radius: var(--radius);
  color: var(--text-secondary);
}
.entry {
  display: flex;
  gap: 0.9rem;
  padding: 1rem 1.1rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.avatar {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 2.25rem;
  height: 2.25rem;
  border-radius: 50%;
  background: var(--accent);
  color: #fff;
}
.avatar .mi {
  font-size: 1.15rem;
}
.content {
  min-width: 0;
}
.who {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin: 0 0 0.25rem;
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.entry h3 {
  margin: 0 0 0.35rem;
  font-size: var(--font-ms);
}
.entry .text {
  margin: 0;
}
.skeleton-box {
  display: block;
  padding: 1rem;
}
.line {
  display: block;
  height: 1rem;
  margin-bottom: 0.5rem;
}
.line.short {
  width: 60%;
}
@media (max-width: 40em) {
  .info th,
  .info td {
    padding: 0.5rem 0.6rem;
  }
  .info th {
    width: 5em;
  }
  .entry {
    padding: 0.8rem;
  }
}
</style>
