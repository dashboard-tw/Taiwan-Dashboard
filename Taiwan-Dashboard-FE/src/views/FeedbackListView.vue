<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  FEEDBACK_KINDS,
  getFeedback,
  getMyVotes,
  setVote,
  statusLabel,
  type FeedbackItem,
  type FeedbackKind,
} from '../api/feedback'
import { usePageTitle } from '../composables/usePageTitle'
import { useAuth } from '../stores/auth'

const props = defineProps<{ kind: FeedbackKind }>()
const route = useRoute()
const router = useRouter()
const auth = useAuth()

const current = computed(() => FEEDBACK_KINDS.find((k) => k.value === props.kind)!)
usePageTitle(() => `意見交流・${current.value.label}`)

const q = computed(() => String(route.query.q ?? '').slice(0, 40))
const page = computed(() => Math.max(1, Number(route.query.page) || 1))
const search = ref(q.value)

const items = ref<FeedbackItem[] | null>(null)
const counts = ref<Record<FeedbackKind, number>>({ want: 0, issue: 0 })
const pages = ref(1)
const error = ref('')
const voted = ref(new Set<number>())
const busy = ref(0)

async function load() {
  error.value = ''
  items.value = null
  try {
    const r = await getFeedback(props.kind, q.value, page.value)
    items.value = r.items
    counts.value = r.counts
    pages.value = Math.max(1, Math.ceil(r.total / r.perPage))
  } catch {
    error.value = '載入失敗，請稍後再試。'
  }
}
watch([() => props.kind, q, page], load, { immediate: true })
watch(q, (v) => (search.value = v))

watch(
  () => auth.me,
  async (me) => {
    voted.value = new Set()
    if (!me) return
    try {
      voted.value = new Set(await getMyVotes())
    } catch {
      voted.value = new Set()
    }
  },
  { immediate: true },
)

function submitSearch() {
  const v = search.value.trim()
  router.push({ query: v ? { q: v } : {} })
}

function pageLink(n: number) {
  return { query: { ...route.query, page: n > 1 ? String(n) : undefined } }
}

async function toggle(f: FeedbackItem) {
  if (busy.value) return
  busy.value = f.id
  const on = !voted.value.has(f.id)
  try {
    f.votes = await setVote(f.id, on)
    const next = new Set(voted.value)
    if (on) next.add(f.id)
    else next.delete(f.id)
    voted.value = next
  } catch {
    error.value = '操作失敗，請稍後再試。'
  } finally {
    busy.value = 0
  }
}

const loginLink = computed(() => `/login?redirect=${encodeURIComponent(route.fullPath)}`)
const date = (s: string) => new Date(s).toLocaleDateString('zh-TW')
</script>

<template>
  <div class="page">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">forum</span>意見交流</h1>
      <div class="tools">
        <RouterLink :to="`/feedback/new?kind=${kind}`" class="btn-highlight">
          <span class="mi" aria-hidden="true">add</span>提出意見
        </RouterLink>
      </div>
    </div>
    <p class="intro">
      想要本站加入的資料，或發現圖表的數字有問題，都可以在這裡提出。所有意見和回覆都會公開。
    </p>

    <div class="bar">
      <nav class="tabs" aria-label="意見類型">
        <RouterLink
          v-for="k in FEEDBACK_KINDS"
          :key="k.value"
          :to="`/feedback/${k.value}`"
          :aria-current="k.value === kind ? 'page' : undefined"
          :class="{ on: k.value === kind }"
          >{{ k.label }}<span class="count">{{ counts[k.value] }}</span></RouterLink
        >
      </nav>
      <form class="search" role="search" @submit.prevent="submitSearch">
        <label for="feedback-q" class="visually-hidden">搜尋意見</label>
        <input
          id="feedback-q"
          v-model="search"
          class="input"
          type="search"
          maxlength="40"
          placeholder="搜尋標題或說明"
        />
        <button type="submit" class="btn-plain">搜尋</button>
      </form>
    </div>

    <p v-if="error" class="warn" role="alert">{{ error }}</p>

    <ul v-if="!items && !error" class="list" aria-hidden="true">
      <li v-for="i in 5" :key="i" class="row"><span class="skeleton line"></span></li>
    </ul>
    <p v-else-if="items && !items.length" class="card empty">
      {{ q ? '找不到符合的意見' : '目前還沒有意見' }}
    </p>
    <ul v-else-if="items" class="list">
      <li v-for="f in items" :key="f.id" class="row">
        <span class="no">#{{ f.id }}</span>
        <div class="main">
          <RouterLink :to="`/feedback/${f.id}`" class="title">{{ f.title }}</RouterLink>
          <span class="meta">
            <template v-if="f.component_name">{{ f.component_name }}・</template
            >{{ f.author ?? '匿名' }}・{{ date(f.created_at) }}
          </span>
          <span v-if="f.forwarded_to.length" class="meta">
            轉交：{{ f.forwarded_to.join('、') }}
          </span>
        </div>
        <span class="status" :class="f.status">{{ statusLabel(f.status, f.kind) }}</span>
        <button
          v-if="auth.me"
          type="button"
          class="vote"
          :aria-pressed="voted.has(f.id) ? 'true' : 'false'"
          :aria-label="`我也要，目前 ${f.votes} 人`"
          :disabled="busy === f.id"
          @click="toggle(f)"
        >
          <span class="mi" aria-hidden="true">thumb_up</span>{{ f.votes }}
        </button>
        <RouterLink
          v-else-if="auth.loaded"
          :to="loginLink"
          class="vote"
          :aria-label="`登入後按我也要，目前 ${f.votes} 人`"
        >
          <span class="mi" aria-hidden="true">thumb_up</span>{{ f.votes }}
        </RouterLink>
        <span v-else class="vote" aria-hidden="true"></span>
      </li>
    </ul>

    <nav v-if="pages > 1" class="pager" aria-label="分頁">
      <RouterLink v-if="page > 1" :to="pageLink(page - 1)" class="btn-plain">上一頁</RouterLink>
      <span>第 {{ page }} 頁，共 {{ pages }} 頁</span>
      <RouterLink v-if="page < pages" :to="pageLink(page + 1)" class="btn-plain">下一頁</RouterLink>
    </nav>
  </div>
</template>

<style scoped>
.intro {
  max-width: 40em;
  margin: 0 0 var(--font-m);
  color: var(--text-secondary);
  line-height: 1.7;
}
.bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: var(--font-m);
}
.tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
.tabs a {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px;
  border: 1px solid var(--border);
  border-radius: 999px;
  color: var(--text-primary);
  text-decoration: none;
}
.tabs a:hover {
  border-color: var(--accent);
}
.tabs a.on {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}
.count {
  min-width: 1.25rem;
  padding: 0 6px;
  border-radius: 999px;
  background: var(--surface-muted);
  font-size: var(--font-s);
  text-align: center;
}
.search {
  display: flex;
  gap: 0.4rem;
}
.input {
  width: 14em;
  max-width: 100%;
  padding: 5px 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
}
.btn-plain {
  display: inline-flex;
  align-items: center;
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  text-decoration: none;
  cursor: pointer;
}
.btn-plain:hover {
  background: var(--surface-muted);
}
.list {
  margin: 0;
  padding: 0;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  list-style: none;
}
.row {
  display: grid;
  grid-template-columns: 3.5em minmax(0, 1fr) auto 4em;
  align-items: center;
  gap: 0.75rem;
  min-height: 3.5rem;
  padding: 0.6rem var(--font-m);
}
.row + .row {
  border-top: 1px solid var(--border);
}
.no,
.meta {
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.title {
  color: var(--text-primary);
  overflow-wrap: anywhere;
  text-decoration: none;
}
.title:hover {
  color: var(--accent);
  text-decoration: underline;
}
.status {
  padding: 2px 8px;
  border-radius: var(--radius);
  background: var(--surface-muted);
  font-size: var(--font-s);
  white-space: nowrap;
}
.status.done {
  background: var(--accent-soft);
  color: var(--accent);
}
.status.declined {
  color: var(--text-secondary);
}
.vote {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
  padding: 2px 6px;
  border: 0;
  border-radius: var(--radius);
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  text-decoration: none;
  cursor: pointer;
}
.vote:hover {
  background: var(--surface-muted);
}
.vote[aria-pressed='true'] {
  color: var(--accent);
}
.vote .mi {
  font-size: 1.1rem;
}
.line {
  display: block;
  width: 100%;
  height: 1rem;
}
.empty {
  padding: 2rem var(--font-m);
  color: var(--text-secondary);
  text-align: center;
}
.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.75rem;
  margin-top: var(--font-m);
  font-size: var(--font-s);
}
@media (max-width: 40em) {
  .row {
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 0.25rem 0.75rem;
  }
  .no {
    display: none;
  }
  .status {
    grid-column: 1;
    justify-self: start;
  }
  .vote {
    grid-row: 1 / span 2;
    grid-column: 2;
  }
  .search,
  .input {
    width: 100%;
  }
}
</style>
