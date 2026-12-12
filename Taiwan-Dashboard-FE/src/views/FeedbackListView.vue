<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'
import {
  FEEDBACK_KINDS,
  getFeedback,
  statusLabel,
  type FeedbackItem,
  type FeedbackKind,
  type FeedbackSort,
  type FeedbackStatus,
} from '../api/feedback'
import { usePageTitle } from '../composables/usePageTitle'

const props = defineProps<{ kind: FeedbackKind }>()
const route = useRoute()
const router = useRouter()

const current = computed(() => FEEDBACK_KINDS.find((k) => k.value === props.kind)!)
usePageTitle(() => `意見交流・${current.value.label}`)

const STATUSES: FeedbackStatus[] = ['open', 'forwarded', 'replied', 'done', 'declined']
const SORTS: FeedbackSort[] = [
  'id_desc',
  'id_asc',
  'votes_desc',
  'votes_asc',
  'views_desc',
  'views_asc',
]

const str = (v: unknown) => (typeof v === 'string' ? v : '')
const q = computed(() => str(route.query.q).slice(0, 40))
const status = computed(() => {
  const v = str(route.query.status) as FeedbackStatus
  return STATUSES.includes(v) ? v : ''
})
const agency = computed(() => str(route.query.agency).slice(0, 40))
const sort = computed(() => {
  const v = str(route.query.sort) as FeedbackSort
  return SORTS.includes(v) ? v : 'id_desc'
})
const page = computed(() => Math.max(1, Number(route.query.page) || 1))

const search = ref(q.value)
watch(q, (v) => (search.value = v))

const items = ref<FeedbackItem[]>([])
const loaded = ref(false)
const counts = ref<Record<FeedbackKind, number>>({ want: 0, issue: 0 })
const agencies = ref<string[]>([])
const total = ref(0)
const pages = ref(1)
const error = ref('')

async function load() {
  try {
    const r = await getFeedback({
      kind: props.kind,
      q: q.value,
      status: status.value,
      agency: agency.value,
      sort: sort.value,
      page: page.value,
    })
    items.value = r.items
    counts.value = r.counts
    agencies.value = r.agencies
    total.value = r.total
    pages.value = Math.max(1, Math.ceil(r.total / r.perPage))
    error.value = ''
    loaded.value = true
  } catch {
    error.value = '載入失敗，請稍後再試。'
  }
}
watch([() => props.kind, q, status, agency, sort, page], load, { immediate: true })

function go(change: LocationQueryRaw) {
  const next: LocationQueryRaw = {
    q: q.value || undefined,
    status: status.value || undefined,
    agency: agency.value || undefined,
    sort: sort.value === 'id_desc' ? undefined : sort.value,
    ...change,
  }
  if (!('page' in change)) next.page = undefined
  router.push({ query: next })
}

function submitSearch() {
  go({ q: search.value.trim() || undefined })
}

function reset() {
  search.value = ''
  router.push({ query: {} })
}

function pick(key: 'status' | 'agency', e: Event) {
  go({ [key]: (e.target as HTMLSelectElement).value || undefined })
}

function sortBy(key: 'id' | 'votes' | 'views') {
  const next = sort.value === `${key}_desc` ? `${key}_asc` : `${key}_desc`
  go({ sort: next === 'id_desc' ? undefined : next })
}

function ariaSort(key: 'id' | 'votes' | 'views') {
  if (sort.value === `${key}_desc`) return 'descending'
  if (sort.value === `${key}_asc`) return 'ascending'
  return 'none'
}

const voteLabel = computed(() => (props.kind === 'want' ? '我也要' : '我也遇到'))
const votesHeading = computed(() => (props.kind === 'want' ? '也想要' : '也遇到'))

const sortLabels = computed<Record<FeedbackSort, string>>(() => ({
  id_desc: '最新',
  id_asc: '最舊',
  votes_desc: `最多人${votesHeading.value}`,
  votes_asc: `最少人${votesHeading.value}`,
  views_desc: '瀏覽最多',
  views_asc: '瀏覽最少',
}))

function pickSort(e: Event) {
  const v = (e.target as HTMLSelectElement).value
  go({ sort: v === 'id_desc' ? undefined : v })
}

const filtersOpen = ref(false)
const activeFilters = computed(
  () => [status.value, agency.value, sort.value !== 'id_desc'].filter(Boolean).length,
)

const pageList = computed(() => {
  const start = Math.max(1, Math.min(page.value - 2, pages.value - 4))
  return Array.from({ length: Math.min(5, pages.value) }, (_, i) => start + i)
})

function pageLink(n: number) {
  return { query: { ...route.query, page: n > 1 ? String(n) : undefined } }
}

const jump = ref('')
watch(page, (p) => (jump.value = String(p)), { immediate: true })

function jumpTo() {
  const n = Math.min(pages.value, Math.max(1, Math.trunc(Number(jump.value)) || 1))
  jump.value = String(n)
  router.push(pageLink(n))
}

const date = (s: string) =>
  new Date(s).toLocaleDateString('sv-SE', { year: 'numeric', month: '2-digit', day: '2-digit' })
</script>

<template>
  <div class="page board">
    <div class="page-title">
      <h1>意見交流</h1>
      <div class="tools">
        <RouterLink :to="`/feedback/new?kind=${kind}`" class="btn-highlight new">
          <span class="mi" aria-hidden="true">add</span>提出意見
        </RouterLink>
      </div>
    </div>
    <div class="intro">
      <p class="lead">想要新的資料，或發現圖表的數字有問題，都可以在這裡告訴我們。</p>
      <p>按「提出意見」就能新增一則。你也可以看看別人提出的意見，按{{ voteLabel }}表示支持。</p>
      <h2 class="notes-title">注意事項</h2>
      <ul class="notes">
        <li>提出意見要先登入。每人每天最多 3 則。</li>
        <li>可以選擇匿名，其他人就看不到你的名字。</li>
        <li>內容不能有 Email 或電話號碼。</li>
        <li>所有意見和回覆都會公開。我們回覆後會通知你。</li>
        <li>本站不是政府機關。需要機關處理的意見，我們會轉交給相關機關。</li>
      </ul>
    </div>
    <hr />

    <nav class="tabs" aria-label="意見類型">
      <RouterLink
        v-for="k in FEEDBACK_KINDS"
        :key="k.value"
        :to="`/feedback/${k.value}`"
        :aria-current="k.value === kind ? 'page' : undefined"
        :class="{ on: k.value === kind }"
        >{{ k.label }}（{{ counts[k.value] }}）</RouterLink
      >
    </nav>

    <form class="filters" role="search" @submit.prevent="submitSearch">
      <div class="search">
        <label for="fb-q" class="visually-hidden">關鍵字</label>
        <input id="fb-q" v-model="search" type="search" maxlength="40" placeholder="請輸入關鍵字" />
        <button type="submit" aria-label="搜尋">
          <span class="mi" aria-hidden="true">search</span>
        </button>
      </div>
      <button
        type="button"
        class="toggle"
        :aria-expanded="filtersOpen"
        aria-controls="fb-more"
        @click="filtersOpen = !filtersOpen"
      >
        <span class="mi" aria-hidden="true">tune</span>篩選<template v-if="activeFilters"
          >（{{ activeFilters }}）</template
        >
      </button>
      <div id="fb-more" class="more" :class="{ open: filtersOpen }">
        <label class="sel">
          <span>狀態</span>
          <select :value="status" @change="pick('status', $event)">
            <option value="">全部</option>
            <option v-for="s in STATUSES" :key="s" :value="s">{{ statusLabel(s, kind) }}</option>
          </select>
        </label>
        <label class="sel">
          <span>轉交機關</span>
          <select :value="agency" @change="pick('agency', $event)">
            <option value="">全部</option>
            <option v-for="a in agencies" :key="a" :value="a">{{ a }}</option>
          </select>
        </label>
        <label class="sel sort-sel">
          <span>排序</span>
          <select :value="sort" @change="pickSort">
            <option v-for="(label, key) in sortLabels" :key="key" :value="key">{{ label }}</option>
          </select>
        </label>
        <button type="button" class="btn-solid" @click="reset">重設</button>
      </div>
    </form>

    <p v-if="error" class="warn" role="alert">{{ error }}</p>
    <p v-else-if="!items.length" class="cards empty">{{ loaded ? '暫無資料' : '' }}</p>
    <ul v-else class="cards" :aria-label="`${current.label}列表`">
      <li v-for="f in items" :key="f.id">
        <RouterLink :to="`/feedback/${f.id}`" class="card-title">{{ f.title }}</RouterLink>
        <p class="card-meta">
          #{{ f.id }}・{{ f.author ?? '匿名' }}・{{ date(f.created_at)
          }}<template v-if="f.forwarded_to.length">・轉交{{ f.forwarded_to.join('、') }}</template>
        </p>
        <p class="card-foot">
          <span class="chip" :class="{ on: f.status !== 'open' }">{{
            statusLabel(f.status, f.kind)
          }}</span>
          <span>{{ f.votes }} 人{{ votesHeading }}</span>
        </p>
      </li>
    </ul>
    <table v-if="!error" class="list">
      <caption class="visually-hidden">
        {{
          current.label
        }}列表
      </caption>
      <colgroup>
        <col class="c-id" />
        <col />
        <col class="c-votes" />
        <col class="c-views" />
        <col class="c-author" />
        <col class="c-date" />
        <col class="c-agency" />
        <col class="c-status" />
      </colgroup>
      <thead>
        <tr>
          <th scope="col" :aria-sort="ariaSort('id')">
            <button type="button" class="sort" @click="sortBy('id')">
              編號<span class="caret" :class="ariaSort('id')" aria-hidden="true"></span>
            </button>
          </th>
          <th scope="col">標題</th>
          <th scope="col" :aria-sort="ariaSort('votes')">
            <button type="button" class="sort" @click="sortBy('votes')">
              {{ votesHeading
              }}<span class="caret" :class="ariaSort('votes')" aria-hidden="true"></span>
            </button>
          </th>
          <th scope="col" :aria-sort="ariaSort('views')">
            <button type="button" class="sort" @click="sortBy('views')">
              瀏覽次數<span class="caret" :class="ariaSort('views')" aria-hidden="true"></span>
            </button>
          </th>
          <th scope="col">提出者</th>
          <th scope="col">提出日期</th>
          <th scope="col">轉交機關</th>
          <th scope="col">處理狀態</th>
        </tr>
      </thead>
      <tbody v-if="!items.length">
        <tr>
          <td colspan="8" class="empty">{{ loaded ? '暫無資料' : '' }}</td>
        </tr>
      </tbody>
      <tbody v-else>
        <tr v-for="f in items" :key="f.id">
          <td data-label="編號">{{ f.id }}</td>
          <td data-label="標題" class="title-cell">
            <RouterLink :to="`/feedback/${f.id}`">{{ f.title }}</RouterLink>
          </td>
          <td :data-label="votesHeading">{{ f.votes }}</td>
          <td data-label="瀏覽次數">{{ f.views }}</td>
          <td data-label="提出者">{{ f.author ?? '匿名' }}</td>
          <td data-label="提出日期">{{ date(f.created_at) }}</td>
          <td data-label="轉交機關">{{ f.forwarded_to.join('、') }}</td>
          <td data-label="處理狀態">{{ statusLabel(f.status, f.kind) }}</td>
        </tr>
      </tbody>
    </table>

    <nav v-if="total" class="pager" aria-label="分頁">
      <span>共 {{ total }} 項</span>
      <RouterLink v-if="page > 1" :to="pageLink(page - 1)" class="arrow" aria-label="上一頁">
        <span class="mi" aria-hidden="true">chevron_left</span>
      </RouterLink>
      <RouterLink
        v-for="n in pageList"
        :key="n"
        :to="pageLink(n)"
        class="num"
        :class="{ on: n === page }"
        :aria-current="n === page ? 'page' : undefined"
        >{{ n }}</RouterLink
      >
      <RouterLink v-if="page < pages" :to="pageLink(page + 1)" class="arrow" aria-label="下一頁">
        <span class="mi" aria-hidden="true">chevron_right</span>
      </RouterLink>
      <form v-if="pages > 1" class="jump" @submit.prevent="jumpTo">
        <label for="fb-page">前往</label>
        <input id="fb-page" v-model="jump" inputmode="numeric" maxlength="6" />
        <span>頁</span>
      </form>
    </nav>
  </div>
</template>

<style scoped>
.board {
  padding-top: 1.5rem;
  container: feedback-list / inline-size;
}
.page-title {
  margin-bottom: 1rem;
  border-bottom: 0;
}
.page-title h1 {
  font-size: 1.75rem;
  font-weight: 700;
}
.new {
  padding: 0.65rem 1.2rem;
  font-weight: 500;
}
.intro {
  max-width: 40em;
  color: var(--text-primary);
  line-height: 1.8;
}
.intro p {
  margin: 0 0 0.75rem;
}
.intro .lead {
  font-size: 1.125rem;
  font-weight: 500;
}
.notes-title {
  margin: 1rem 0 0.25rem;
  font-size: 1rem;
  font-weight: 700;
}
.notes {
  margin: 0;
  padding-left: 1.25em;
  color: var(--text-secondary);
}
hr {
  margin: 1.25rem 0;
  border: 0;
  border-top: 1px solid var(--border);
}
.tabs {
  display: flex;
  gap: 1.5rem;
  margin-bottom: 1rem;
}
.tabs a {
  color: var(--text-secondary);
  text-decoration: none;
}
.tabs a:hover {
  color: var(--accent);
}
.tabs a.on {
  color: var(--accent);
  font-weight: 700;
}
.filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
  margin-bottom: 1.5rem;
}
.search {
  display: flex;
  height: 2.5rem;
}
.search input {
  width: 15em;
  padding: 0 0.75rem;
  border: 1px solid var(--border-strong);
  border-right: 0;
  border-radius: 4px 0 0 4px;
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
}
.search button {
  display: grid;
  place-items: center;
  width: 2.75rem;
  border: 0;
  border-radius: 0 4px 4px 0;
  background: var(--accent);
  color: var(--accent-text);
  cursor: pointer;
}
.search input:focus,
.sel select:focus {
  border-color: var(--accent);
  outline: 2px solid var(--accent-soft);
}
.sel {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: var(--text-secondary);
}
.sel select {
  height: 2.5rem;
  max-width: 14em;
  padding: 0 0.5rem;
  border: 1px solid var(--border-strong);
  border-radius: 4px;
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
}
.btn-solid {
  height: 2.5rem;
  padding: 0 1.25rem;
  border: 0;
  border-radius: 4px;
  background: var(--accent);
  color: var(--accent-text);
  font: inherit;
  font-weight: 500;
  cursor: pointer;
}
.toggle,
.sort-sel,
.cards {
  display: none;
}
.more {
  display: contents;
}
.list {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  font-size: 0.875rem;
}
.c-id {
  width: 6em;
}
.c-votes {
  width: 6em;
}
.c-views {
  width: 7em;
}
.c-author {
  width: 8em;
}
.c-date {
  width: 8em;
}
.c-agency {
  width: 12em;
}
.c-status {
  width: 8em;
}
th {
  padding: 0.5rem 0.75rem;
  border-bottom: 1px solid var(--border);
  color: var(--text-primary);
  font-weight: 700;
  text-align: left;
  white-space: nowrap;
}
td {
  padding: 0.75rem;
  border-bottom: 1px solid var(--border);
  color: var(--text-secondary);
  line-height: 1.6;
  vertical-align: middle;
  overflow-wrap: anywhere;
}
tbody tr:hover td {
  background: var(--surface-muted);
}
.title-cell a {
  color: var(--accent);
  text-decoration: none;
}
.title-cell a:hover {
  text-decoration: underline;
}
.sort {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  padding: 0;
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  cursor: pointer;
}
.sort:hover {
  color: var(--accent);
}
.caret {
  width: 0;
  height: 0;
  border-right: 0.3em solid transparent;
  border-bottom: 0.4em solid var(--text-muted);
  border-left: 0.3em solid transparent;
}
.caret.descending {
  border-top: 0.4em solid var(--accent);
  border-bottom: 0;
}
.caret.ascending {
  border-bottom-color: var(--accent);
}
.empty {
  padding: 2.5rem 1rem;
  text-align: center;
}
.pager {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.35rem;
  margin-top: 0.75rem;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.pager > span:first-child {
  margin-right: 0.75rem;
}
.num,
.arrow {
  display: grid;
  place-items: center;
  min-width: 1.75rem;
  height: 1.75rem;
  border-radius: 2px;
  color: var(--text-primary);
  text-decoration: none;
}
.num:hover,
.arrow:hover {
  color: var(--accent);
}
.num.on {
  color: var(--accent);
  font-weight: 700;
}
.arrow .mi {
  font-size: 1.1rem;
}
.jump {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  margin-left: 0.75rem;
}
.jump input {
  width: 3.5em;
  height: 1.75rem;
  border: 1px solid var(--border-strong);
  border-radius: 4px;
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
  text-align: center;
}
@container feedback-list (max-width: 45em) {
  .filters {
    flex-wrap: nowrap;
  }
  .filters:has(.more.open) {
    flex-wrap: wrap;
  }
  .search {
    flex: 1 1 0;
    gap: 0.5rem;
    min-width: 0;
  }
  .search input {
    flex: 1;
    width: auto;
    min-width: 0;
    border-right: 1px solid var(--border-strong);
    border-radius: 6px;
  }
  .search button,
  .toggle,
  .sel select,
  .btn-solid {
    border-radius: 6px;
  }
  .toggle {
    display: inline-flex;
    flex: none;
    white-space: nowrap;
    align-items: center;
    gap: 0.3rem;
    height: 2.5rem;
    padding: 0 0.75rem;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    background: var(--surface);
    color: var(--text-primary);
    font: inherit;
    cursor: pointer;
  }
  .toggle[aria-expanded='true'] {
    border-color: var(--accent);
    color: var(--accent);
  }
  .toggle .mi {
    font-size: 1.15rem;
  }
  .more {
    display: none;
  }
  .more.open {
    display: grid;
    flex-basis: 100%;
    gap: 0.75rem;
  }
  .sort-sel {
    display: flex;
  }
  .sel span {
    flex: 0 0 4em;
  }
  .sel select {
    flex: 1;
    max-width: none;
  }
  .list {
    display: none;
  }
  .cards {
    display: block;
    margin: 0;
    padding: 0;
    list-style: none;
    border-top: 1px solid var(--border);
  }
  .cards li {
    padding: 0.9rem 0;
    border-bottom: 1px solid var(--border);
  }
  .cards.empty {
    padding: 2.5rem 1rem;
    color: var(--text-secondary);
    text-align: center;
  }
  .card-title {
    color: var(--accent);
    font-weight: 500;
    line-height: 1.5;
    text-decoration: none;
    overflow-wrap: anywhere;
  }
  .card-title:hover {
    text-decoration: underline;
  }
  .card-meta {
    margin: 0.25rem 0 0.5rem;
    color: var(--text-secondary);
    font-size: 0.8125rem;
    overflow-wrap: anywhere;
  }
  .card-foot {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 0.75rem;
    margin: 0;
    color: var(--text-secondary);
    font-size: 0.8125rem;
  }
  .chip {
    padding: 0.1rem 0.6rem;
    border-radius: 1em;
    background: var(--surface-muted);
    color: var(--text-primary);
  }
  .chip.on {
    background: var(--accent-soft);
  }
}
</style>
