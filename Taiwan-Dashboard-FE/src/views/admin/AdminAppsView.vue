<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ask } from '../../lib/ask'
import { computed, onMounted, ref, watch } from 'vue'
import { checkApp, getShowcaseApps, reviewApp, type AdminApp } from '../../api/admin'
import {
  APP_STATUS,
  appImageUrl,
  categoryLabel,
  type AppContent,
  type AppStatus,
} from '../../api/apps'
import { ApiError } from '../../api/client'
import BarRank from '../../components/dash/BarRank.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { useFieldErrors } from '../../composables/useFieldErrors'
import FieldError from '../../components/FieldError.vue'
import { topicNames } from '../../lib/apiSurvey'

usePageTitle('應用審核')

type Filter = '' | AppStatus | 'testing'
const filter = ref<Filter>('pending')
const apps = ref<AdminApp[] | null>(null)
const error = ref('')
const notes = ref<Record<number, string>>({})
const busy = ref<number | null>(null)

const all = ref<AdminApp[]>([])
async function load() {
  try {
    const [list, everything] = await Promise.all([
      getShowcaseApps(filter.value === 'testing' ? 'approved' : filter.value),
      getShowcaseApps(''),
    ])
    apps.value =
      filter.value === 'testing' ? list.filter((a) => a.check_status === 'testing') : list
    all.value = everything
    error.value = ''
  } catch {
    error.value = '無法載入申請'
  }
}
onMounted(load)
watch(filter, () => {
  apps.value = null
  load()
})

const fields = useFieldErrors()

async function act(a: AdminApp, action: 'approve' | 'reject' | 'remove') {
  const note = (notes.value[a.id] ?? '').trim()
  if (
    !fields.check([
      [
        `review-${a.id}`,
        action === 'approve' || !!note,
        action === 'remove' ? '請填寫下架的原因' : '請填寫不通過的原因',
      ],
    ])
  )
    return
  if (
    action === 'remove' &&
    !(await ask({
      title: `下架「${a.published?.name ?? a.name}」？`,
      confirm: '下架',
      danger: true,
    }))
  )
    return
  busy.value = a.id
  try {
    await reviewApp(a.id, action, note, a.updated_at)
    notes.value[a.id] = ''
    await load()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '操作失敗，請再試一次'
  } finally {
    busy.value = null
  }
}

const CHECK_TEXT: Record<string, string> = {
  testing: '開始抽測',
  ok: '抽測完成',
  issue: '抽測發現問題',
}
const checkNotes = ref<Record<number, string>>({})
async function check(a: AdminApp, result: 'testing' | 'ok' | 'issue') {
  const note = (checkNotes.value[a.id] ?? '').trim()
  if (!fields.check([[`check-${a.id}`, result !== 'issue' || !!note, '請填寫抽測發現的問題']]))
    return
  busy.value = a.id
  error.value = ''
  try {
    await checkApp(a.id, result, note)
    checkNotes.value[a.id] = ''
    await load()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '操作失敗，請再試一次'
  } finally {
    busy.value = null
  }
}

function links(c: AppContent) {
  return [
    { label: '網站', url: c.web_url },
    { label: 'App Store', url: c.ios_url },
    { label: 'Google Play', url: c.android_url },
  ].filter((l) => l.url)
}
function changes(a: AdminApp) {
  const p = a.published
  if (!p || a.status !== 'pending') return []
  const out: string[] = []
  if (p.category !== a.category) out.push('類別')
  if (p.name !== a.name) out.push('名稱')
  if (p.description !== a.description) out.push('介紹')
  if (p.web_url !== a.web_url || p.ios_url !== a.ios_url || p.android_url !== a.android_url)
    out.push('連結')
  if (p.image !== a.image) out.push('Logo')
  if ((p.screenshot ?? '') !== (a.screenshot ?? '')) out.push('截圖')
  if (p.topics.join() !== a.topics.join()) out.push('用到的資料')
  if (p.show_author !== a.show_author) out.push('是否顯示作者')
  return out
}
const empty = computed(() => apps.value?.length === 0)
const FILTER_TEXT: Record<Exclude<Filter, ''>, string> = { ...APP_STATUS, testing: '抽測中' }
const STATS: { value: Exclude<Filter, ''>; icon: string; tone: string }[] = [
  { value: 'pending', icon: 'pending_actions', tone: '#f0a43a' },
  { value: 'approved', icon: 'verified', tone: '#3fb27f' },
  { value: 'testing', icon: 'science', tone: '#5a9cf8' },
  { value: 'rejected', icon: 'undo', tone: '#9b7cf0' },
  { value: 'removed', icon: 'block', tone: '#ed5a5a' },
]
function count(st: Exclude<Filter, ''>) {
  if (st === 'testing')
    return all.value.filter((a) => a.status === 'approved' && a.check_status === 'testing').length
  return all.value.filter((a) => a.status === st).length
}
const categories = computed(() => {
  const m = new Map<string, number>()
  for (const a of all.value) m.set(a.category, (m.get(a.category) ?? 0) + 1)
  return [...m]
    .map(([c, value]) => ({ label: categoryLabel(c), value }))
    .sort((a, b) => b.value - a.value)
})
const topics = computed(() => {
  const m = new Map<string, number>()
  for (const a of all.value) for (const t of a.topics) m.set(t, (m.get(t) ?? 0) + 1)
  return [...m]
    .map(([t, value]) => ({ label: topicNames([t]), value }))
    .sort((a, b) => b.value - a.value)
    .slice(0, 6)
})
function time(iso: string) {
  return new Date(iso).toLocaleString('zh-TW', { timeZone: 'Asia/Taipei', hour12: false })
}
</script>

<template>
  <div>
    <h1 class="page-title">
      <span class="mi" aria-hidden="true">apps</span>應用審核
      <RouterLink to="/showcase/app" class="tools muted">查看應用活化</RouterLink>
    </h1>
    <div class="grid stats5">
      <button
        v-for="st in STATS"
        :key="st.value"
        type="button"
        class="stat pick"
        :class="{ on: filter === st.value }"
        :style="{ '--tone': st.tone }"
        :aria-pressed="filter === st.value"
        @click="filter = filter === st.value ? '' : st.value"
      >
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">{{ st.icon }}</span
          >{{ FILTER_TEXT[st.value] }}</span
        >
        <span class="stat-value">{{ count(st.value) }}<small>個</small></span>
      </button>
    </div>

    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
    <div class="grid">
      <div class="list-col s8">
        <p class="muted small">
          {{ filter ? FILTER_TEXT[filter] : '全部' }}，{{ apps?.length ?? 0 }} 個
        </p>
        <p v-if="!apps && !error" class="muted">載入中</p>
        <p v-if="empty" class="panel empty-note muted">沒有符合的申請</p>

        <section v-for="a in apps ?? []" :key="a.id" class="card block app">
          <div class="pics">
            <img v-if="a.image" :src="appImageUrl(a.image)!" alt="Logo" class="shot" />
            <div v-else class="shot empty mi" aria-hidden="true">apps</div>
            <img
              v-if="a.screenshot"
              :src="appImageUrl(a.screenshot)!"
              alt="網站截圖"
              class="shot wide"
            />
          </div>
          <div class="body">
            <h2>
              {{ a.name }}
              <span
                class="badge"
                :class="{
                  ok: a.status === 'approved',
                  bad: a.status === 'rejected' || a.status === 'removed',
                }"
                >{{ APP_STATUS[a.status] }}</span
              >
              <span v-if="a.published && a.status !== 'approved'" class="badge warn">上架中</span>
            </h2>
            <p class="pre">{{ a.description }}</p>
            <p class="small">
              <a
                v-for="l in links(a)"
                :key="l.label"
                :href="l.url"
                target="_blank"
                rel="noopener noreferrer"
                class="link"
                >{{ l.label }}<span class="mi" aria-hidden="true">open_in_new</span></a
              >
            </p>
            <p class="small muted">
              類別：{{ categoryLabel(a.category) }}・用到的資料：{{ topicNames(a.topics) }}
            </p>
            <p class="small muted">
              申請者：<RouterLink :to="{ path: '/admin/users', query: { id: a.user_id } }"
                >{{ a.display_name }}（#{{ a.user_id }}）</RouterLink
              >
              ・{{ a.show_author ? '顯示作者' : '不顯示作者' }}・更新於 {{ time(a.updated_at) }}
            </p>
            <p v-if="changes(a).length" class="small warn">修改項目：{{ changes(a).join('、') }}</p>
            <p v-if="a.review_note" class="small bad">原因：{{ a.review_note }}</p>

            <p
              v-if="a.checked_at"
              class="small"
              :class="a.check_status === 'issue' ? 'bad' : 'muted'"
            >
              {{ time(a.checked_at) }} {{ CHECK_TEXT[a.check_status]
              }}{{ a.check_status === 'issue' ? `：${a.check_note}` : '' }}
            </p>
            <div v-if="a.published" class="review">
              <input
                v-model="checkNotes[a.id]"
                class="input"
                :data-field="`check-${a.id}`"
                :aria-invalid="!!fields.errors[`check-${a.id}`]"
                maxlength="200"
                placeholder="抽測發現的問題，會顯示給作者"
                @input="fields.clear(`check-${a.id}`)"
              />
              <button
                v-if="a.check_status !== 'testing'"
                type="button"
                class="btn edit"
                :disabled="busy === a.id"
                @click="check(a, 'testing')"
              >
                <span class="mi" aria-hidden="true">science</span>開始抽測
              </button>
              <button
                type="button"
                class="btn ok"
                :disabled="busy === a.id"
                @click="check(a, 'ok')"
              >
                <span class="mi" aria-hidden="true">fact_check</span>抽測完成
              </button>
              <button
                type="button"
                class="btn warn"
                :disabled="busy === a.id"
                @click="check(a, 'issue')"
              >
                <span class="mi" aria-hidden="true">report</span>回報問題
              </button>
            </div>
            <FieldError :message="fields.errors[`check-${a.id}`]" />
            <div v-if="a.status === 'pending' || a.published" class="review">
              <input
                v-model="notes[a.id]"
                class="input"
                :data-field="`review-${a.id}`"
                :aria-invalid="!!fields.errors[`review-${a.id}`]"
                maxlength="200"
                placeholder="不通過或下架的原因"
                @input="fields.clear(`review-${a.id}`)"
              />
              <template v-if="a.status === 'pending'">
                <button
                  type="button"
                  class="btn ok"
                  :disabled="busy === a.id"
                  @click="act(a, 'approve')"
                >
                  <span class="mi" aria-hidden="true">check</span>通過
                </button>
                <button
                  type="button"
                  class="btn danger"
                  :disabled="busy === a.id"
                  @click="act(a, 'reject')"
                >
                  <span class="mi" aria-hidden="true">undo</span>不通過
                </button>
              </template>
              <button
                v-if="a.published"
                type="button"
                class="btn danger"
                :disabled="busy === a.id"
                @click="act(a, 'remove')"
              >
                <span class="mi" aria-hidden="true">block</span>下架
              </button>
            </div>
            <FieldError :message="fields.errors[`review-${a.id}`]" />
          </div>
        </section>
      </div>
      <div class="side s4">
        <section class="panel">
          <div class="panel-head">
            <h2>類別</h2>
            <span class="muted small">{{ all.length }} 個申請</span>
          </div>
          <BarRank :items="categories" unit="個" />
        </section>
        <section class="panel">
          <div class="panel-head"><h2>最常用到的資料</h2></div>
          <BarRank :items="topics" unit="個" />
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.grid.stats5 {
  grid-template-columns: repeat(5, minmax(0, 1fr));
}
.grid.stats5 > .stat {
  grid-column: auto;
}
@media (max-width: 64em) {
  .grid.stats5 {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .grid.stats5 > .stat:last-child {
    grid-column: 1 / -1;
  }
}
.pick {
  border: 1px solid transparent;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.pick.on {
  border-color: var(--tone);
}
.list-col > .block:last-child {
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
.app {
  display: flex;
  gap: var(--font-m);
}
.shot {
  flex-shrink: 0;
  width: 240px;
  height: 150px;
  border-radius: var(--radius);
  object-fit: contain;
  background: var(--surface-muted);
}
.pics {
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex-shrink: 0;
}
.pics .shot:not(.wide) {
  width: 120px;
  height: 120px;
}
.shot.empty {
  display: grid;
  place-items: center;
  font-size: 2rem;
  color: var(--text-muted);
}
.body {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.body h2 {
  gap: 0.5rem;
  margin-bottom: 0.25rem;
}
.body p {
  margin: 0;
}
.pre {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.link {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  margin-right: 1rem;
}
.link .mi {
  font-size: 0.9rem;
}
.review {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 0.5rem;
}
.review .input {
  flex: 1 1 16rem;
}
.small {
  font-size: var(--font-s);
}
@media (max-width: 47.4375em) {
  .app {
    flex-direction: column;
  }
  .pics {
    flex-direction: row;
    flex-wrap: wrap;
  }
  .pics .shot.wide {
    width: 100%;
    height: auto;
    aspect-ratio: 16 / 9;
  }
}
</style>
