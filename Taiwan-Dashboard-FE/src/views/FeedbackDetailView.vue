<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import type { AdminFeedback } from '../api/admin'
import { ApiError } from '../api/client'
import {
  getFeedback,
  getFeedbackDetail,
  recordFeedbackView,
  getMyVotes,
  kindLabel,
  setVote,
  statusLabel,
  type FeedbackDetail,
  type FeedbackItem,
} from '../api/feedback'
import { usePageTitle } from '../composables/usePageTitle'
import BrandMark from '../components/layout/BrandMark.vue'
import { useAuth } from '../stores/auth'

const props = defineProps<{ id: string }>()
const route = useRoute()
const auth = useAuth()

const ReplyBox = defineAsyncComponent(() => import('../components/feedback/FeedbackReplyBox.vue'))
const ReplyTools = defineAsyncComponent(
  () => import('../components/feedback/FeedbackReplyTools.vue'),
)
const Manage = defineAsyncComponent(() => import('../components/feedback/FeedbackManage.vue'))

const item = ref<FeedbackDetail | AdminFeedback | null>(null)
const voteLabel = computed(() => (item.value?.kind === 'issue' ? '我也遇到' : '我也要'))
const managing = ref(false)
const error = ref('')
const voted = ref(false)
const busy = ref(false)
const voteError = ref('')
usePageTitle(() => item.value?.title ?? '意見交流')

async function adminDetail(id: number): Promise<AdminFeedback | null> {
  try {
    const { getAdminFeedbackDetail } = await import('../api/admin')
    return await getAdminFeedbackDetail(id)
  } catch (e) {
    if (e instanceof ApiError && (e.status === 401 || e.status === 403)) return null
    throw e
  }
}

function countView(id: number) {
  const key = `dashboardtw:feedback-viewed:${id}`
  try {
    if (sessionStorage.getItem(key)) return
    sessionStorage.setItem(key, '1')
  } catch {
    return
  }
  recordFeedbackView(id).catch(() => {})
}

let seq = 0
async function refresh() {
  const n = ++seq
  const id = Number(props.id)
  try {
    const admin = auth.isAdmin ? await adminDetail(id) : null
    const data = admin ?? (await getFeedbackDetail(id))
    if (n !== seq) return
    item.value = data
    managing.value = !!admin
    error.value = ''
  } catch (e) {
    if (n !== seq) return
    error.value = e instanceof ApiError && e.status === 404 ? 'missing' : 'failed'
  }
}

watch(
  () => props.id,
  () => {
    item.value = null
    managing.value = false
    error.value = ''
    refresh()
    countView(Number(props.id))
  },
  { immediate: true },
)
watch(
  () => auth.isAdmin,
  (v) => {
    if (v || managing.value) refresh()
  },
)

const others = ref<FeedbackItem[]>([])
watch(
  () => (item.value ? `${item.value.kind}:${item.value.id}` : ''),
  async (key) => {
    others.value = []
    const f = item.value
    if (!key || !f) return
    try {
      const r = await getFeedback({
        kind: f.kind,
        q: '',
        status: '',
        agency: '',
        sort: 'votes_desc',
        page: 1,
      })
      if (item.value?.id !== f.id) return
      others.value = r.items.filter((o) => o.id !== f.id).slice(0, 5)
    } catch {
      others.value = []
    }
  },
)

const adminItem = computed(() => (managing.value ? (item.value as AdminFeedback) : null))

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
  voteError.value = ''
  try {
    item.value.votes = await setVote(item.value.id, !voted.value)
    voted.value = !voted.value
  } catch {
    voteError.value = '沒有按成功，請再試一次。'
  } finally {
    busy.value = false
  }
}

const byline = computed(() => {
  const f = item.value
  if (!f) return ''
  return [f.author ?? '匿名', f.identity, f.industry, date(f.created_at)]
    .filter(Boolean)
    .join(' · ')
})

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
    <nav class="crumbs" aria-label="位置">
      <RouterLink to="/feedback/want">意見交流</RouterLink>
      <template v-if="item">
        <span class="mi" aria-hidden="true">chevron_right</span>
        <RouterLink :to="`/feedback/${item.kind}`">{{ kindLabel(item.kind) }}</RouterLink>
        <span class="mi" aria-hidden="true">chevron_right</span>
        <span>#{{ item.id }}</span>
      </template>
    </nav>

    <template v-if="error">
      <div class="page-title">
        <h1>{{ error === 'missing' ? '找不到這則意見' : '載入失敗' }}</h1>
      </div>
      <p class="card box" role="alert">
        {{ error === 'missing' ? '這則意見不存在或已隱藏。' : '請稍後再試。' }}
      </p>
    </template>

    <template v-else-if="item">
      <div class="page-title">
        <h1>{{ item.title }}</h1>
      </div>
      <p v-if="adminItem?.hidden_at" class="warn">這則意見已隱藏，只有管理員看得到。</p>

      <div class="layout">
        <div class="card main">
          <p class="by">{{ byline }}</p>
          <dl class="facts">
            <template v-if="item.dataset_name">
              <dt>建議資料集名稱</dt>
              <dd>{{ item.dataset_name }}</dd>
            </template>
            <template v-if="item.data_fields">
              <dt>建議開放的欄位</dt>
              <dd class="pre">{{ item.data_fields }}</dd>
            </template>
            <dt>{{ item.kind === 'want' ? '建議原因' : '說明' }}</dt>
            <dd class="pre">{{ item.body }}</dd>
          </dl>

          <section class="log" aria-labelledby="fb-log">
            <h2 id="fb-log">處理紀錄</h2>
            <ul>
              <li>{{ time(item.created_at) }} 提出意見</li>
              <li v-if="item.forwarded_to.length && item.forwarded_at">
                {{ time(item.forwarded_at) }} 已轉交給{{ item.forwarded_to.join('、') }}
              </li>
            </ul>
            <ol v-if="item.replies.length" class="replies">
              <li
                v-for="(r, i) in item.replies"
                :key="r.id"
                class="reply"
                :class="{ off: r.hidden }"
              >
                <span class="avatar" aria-hidden="true"><BrandMark class="mark" /></span>
                <div>
                  <p class="who">
                    <span
                      >{{ r.signature }} · {{ time(r.created_at)
                      }}<template v-if="r.edited_at"> · 已編輯</template
                      ><template v-if="r.hidden"> · 已隱藏</template></span
                    >
                    <span class="floor">{{ i + 1 }} 樓</span>
                  </p>
                  <p class="pre">{{ r.body }}</p>
                  <ReplyTools
                    v-if="adminItem"
                    :id="item.id"
                    :reply="r"
                    :floor="i + 1"
                    @changed="refresh"
                  />
                </div>
              </li>
            </ol>
            <ReplyBox v-if="adminItem" :id="item.id" @changed="refresh" />
          </section>
        </div>

        <div class="side-col">
          <aside class="card side" aria-label="意見資訊">
            <p class="count">
              <span class="n">{{ item.votes }}</span>
              {{ item.kind === 'want' ? '人也想要' : '人也遇到' }}
            </p>
            <button
              v-if="auth.me"
              type="button"
              class="vote"
              :aria-pressed="voted ? 'true' : 'false'"
              :disabled="busy"
              @click="toggle"
            >
              <span class="mi" aria-hidden="true">thumb_up</span>{{ voteLabel }}
            </button>
            <RouterLink v-else-if="auth.loaded" :to="loginLink" class="vote">
              <span class="mi" aria-hidden="true">login</span>登入後按{{ voteLabel }}
            </RouterLink>
            <p class="vote-error" role="alert">{{ voteError }}</p>
            <dl class="meta">
              <dt>狀態</dt>
              <dd>
                <span class="status" :class="item.status">{{
                  statusLabel(item.status, item.kind)
                }}</span>
              </dd>
              <template v-if="item.forwarded_to.length">
                <dt>轉交機關</dt>
                <dd>{{ item.forwarded_to.join('、') }}</dd>
              </template>
              <template v-if="item.suggested_agency">
                <dt>建議轉交機關</dt>
                <dd>{{ item.suggested_agency }}</dd>
              </template>
              <template v-if="item.component">
                <dt>相關圖表</dt>
                <dd>
                  <RouterLink :to="`/components/${item.component}`">{{
                    item.component_name || item.component
                  }}</RouterLink>
                </dd>
              </template>
            </dl>
            <Manage v-if="adminItem" :item="adminItem" @changed="refresh" />
          </aside>
          <section v-if="others.length" class="card others" aria-labelledby="fb-others">
            <h2 id="fb-others">其他意見</h2>
            <ul>
              <li v-for="o in others" :key="o.id">
                <RouterLink :to="`/feedback/${o.id}`">{{ o.title }}</RouterLink>
                <span
                  >{{ o.votes }} {{ o.kind === 'want' ? '人也想要' : '人也遇到' }}・{{
                    statusLabel(o.status, o.kind)
                  }}</span
                >
              </li>
            </ul>
            <RouterLink :to="`/feedback/${item.kind}`" class="all">看全部意見</RouterLink>
          </section>
        </div>
      </div>
    </template>

    <template v-else>
      <div class="page-title">
        <h1>意見交流</h1>
      </div>
      <div class="card box" aria-hidden="true">
        <span class="skeleton line"></span>
        <span class="skeleton line short"></span>
      </div>
    </template>
  </div>
</template>

<style scoped>
.detail {
  max-width: 58em;
  margin-inline: auto;
}
.crumbs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  margin: 0 0 0.75rem;
  color: var(--text-muted);
  font-size: 0.875rem;
}
.crumbs a {
  padding: 2px 0;
  color: var(--text-secondary);
}
.crumbs a:hover {
  color: var(--accent);
}
.crumbs .mi {
  font-size: 1rem;
}
h1 {
  overflow-wrap: anywhere;
}
.box {
  margin-top: 1.25rem;
  padding: 1.5rem;
}
.layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 16em;
  align-items: start;
  gap: var(--font-m);
  margin-top: 1.25rem;
}
.main {
  padding: 1.5rem;
}
.side-col {
  display: grid;
  gap: var(--font-m);
}
.side {
  padding: 1.25rem;
}
.others {
  padding: 1.25rem;
}
.others h2 {
  margin: 0 0 0.75rem;
  font-size: 1rem;
  font-weight: 700;
}
.others ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
.others li {
  display: grid;
  gap: 0.2rem;
  padding: 0.6rem 0;
  border-top: 1px solid var(--border);
}
.others li a {
  color: var(--accent);
  line-height: 1.5;
  text-decoration: none;
  overflow-wrap: anywhere;
}
.others li a:hover {
  text-decoration: underline;
}
.others li span {
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.others .all {
  display: inline-block;
  margin-top: 0.5rem;
  color: var(--accent);
  font-size: 0.875rem;
}
.by {
  margin: 0 0 1.25rem;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.facts {
  max-width: 40em;
  margin: 0;
}
.facts dt {
  margin: 0 0 0.3rem;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.facts dd {
  margin: 0 0 1.25rem;
  line-height: 1.8;
  overflow-wrap: anywhere;
}
.facts dd:last-child {
  margin-bottom: 0;
}
.pre {
  white-space: pre-line;
  overflow-wrap: anywhere;
}
.log {
  max-width: 40em;
  margin-top: 1.75rem;
  padding-top: 1.25rem;
  border-top: 1px solid var(--border);
}
.log h2 {
  margin: 0 0 0.6rem;
  font-size: var(--font-m);
}
.log ul {
  margin: 0;
  padding: 0;
  color: var(--text-secondary);
  font-size: 0.875rem;
  line-height: 1.9;
  list-style: none;
}
.replies {
  margin: 1rem 0 0;
  padding: 0;
  list-style: none;
}
.reply + .reply {
  margin-top: 0.75rem;
}
.reply.off {
  border-style: dashed;
  background: transparent;
}
.reply {
  display: grid;
  grid-template-columns: 2.5rem minmax(0, 1fr);
  gap: 0.85rem;
  padding: 1rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.avatar {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 2.5rem;
  height: 2.5rem;
  border: 1px solid var(--border);
  border-radius: 50%;
  background: var(--surface);
}
.mark {
  width: 1.6rem;
  height: 1.6rem;
  color: var(--text-primary);
}
.reply .who {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 0 0.75rem;
  margin: 0 0 0.3rem;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.reply .pre {
  margin: 0;
  line-height: 1.8;
}
.count {
  margin: 0 0 0.6rem;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.count .n {
  margin-right: 2px;
  color: var(--text-primary);
  font-size: 1.75rem;
  font-weight: 600;
  line-height: 1;
}
.vote {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  width: 100%;
  padding: 0.55rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: transparent;
  color: var(--text-primary);
  font: inherit;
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
  font-size: 1.1rem;
}
.vote-error {
  margin: 0.4rem 0 0;
  color: var(--danger-text);
  font-size: 0.875rem;
}
.vote-error:empty {
  margin: 0;
}
.meta {
  margin: 1.25rem 0 0;
  padding-top: 1rem;
  border-top: 1px solid var(--border);
}
.meta dt {
  margin: 0 0 0.25rem;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.meta dd {
  margin: 0 0 1rem;
  overflow-wrap: anywhere;
}
.meta dd:last-child {
  margin-bottom: 0;
}
.meta a {
  color: var(--accent);
}
.status {
  padding: 2px 10px;
  border-radius: 999px;
  background: var(--surface-muted);
  font-size: 0.875rem;
}
.status.forwarded,
.status.replied,
.status.done {
  background: var(--accent-soft);
  color: var(--accent);
}
.status.declined {
  color: var(--text-secondary);
}
.line {
  display: block;
  height: 1rem;
  margin-bottom: 0.5rem;
}
.line.short {
  width: 60%;
}
@media (max-width: 48em) {
  .layout {
    grid-template-columns: minmax(0, 1fr);
  }
  .side-col {
    display: contents;
  }
  .side {
    order: -1;
  }
  .others {
    order: 1;
  }
  .main,
  .box {
    padding: 1rem;
  }
}
</style>
