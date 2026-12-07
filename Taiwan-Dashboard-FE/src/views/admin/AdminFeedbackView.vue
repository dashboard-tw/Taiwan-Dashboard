<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { getAdminFeedback, updateFeedback, type AdminFeedback } from '../../api/admin'
import { ApiError } from '../../api/client'
import { kindLabel, statusLabel, type FeedbackStatus } from '../../api/feedback'
import { usePageTitle } from '../../composables/usePageTitle'

usePageTitle('意見交流')

const FILTERS = [
  { value: 'open', label: '未回覆' },
  { value: 'forwarded', label: '已轉交' },
  { value: 'answered', label: '已處理' },
  { value: 'hidden', label: '已隱藏' },
  { value: 'all', label: '全部' },
] as const
type Filter = (typeof FILTERS)[number]['value']

const STATUSES: FeedbackStatus[] = ['open', 'forwarded', 'replied', 'done', 'declined']

const filter = ref<Filter>('open')
const list = ref<AdminFeedback[] | null>(null)
const error = ref('')
const busy = ref<number | null>(null)
const drafts = ref<
  Record<
    number,
    { status: FeedbackStatus; reply: string; agencies: string; hidden: boolean; note: string }
  >
>({})

async function load() {
  try {
    list.value = await getAdminFeedback()
    drafts.value = Object.fromEntries(
      list.value.map((f) => [
        f.id,
        {
          status: f.status,
          reply: f.reply,
          agencies: f.forwarded_to.join('、'),
          hidden: !!f.hidden_at,
          note: f.hidden_note,
        },
      ]),
    )
    error.value = ''
  } catch {
    error.value = '無法載入意見'
  }
}
onMounted(load)

const shown = computed(() =>
  (list.value ?? []).filter((f) => {
    switch (filter.value) {
      case 'open':
        return f.status === 'open' && !f.hidden_at
      case 'forwarded':
        return f.status === 'forwarded' && !f.hidden_at
      case 'answered':
        return f.status !== 'open' && f.status !== 'forwarded' && !f.hidden_at
      case 'hidden':
        return !!f.hidden_at
      default:
        return true
    }
  }),
)

async function save(f: AdminFeedback) {
  const d = drafts.value[f.id]!
  busy.value = f.id
  try {
    await updateFeedback(f.id, {
      status: d.status,
      reply: d.reply,
      forwarded_to: agencyList(d.agencies),
      hidden: d.hidden,
      hidden_note: d.note,
    })
    await load()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '儲存失敗，請再試一次'
  } finally {
    busy.value = null
  }
}

function agencyList(s: string) {
  return s
    .split(/[、,，\n]/)
    .map((a) => a.trim())
    .filter(Boolean)
}

function addAgency(id: number, name: string) {
  const d = drafts.value[id]!
  const list = agencyList(d.agencies)
  if (!list.includes(name)) d.agencies = [...list, name].join('、')
}

const time = (s: string) => new Date(s).toLocaleString('zh-TW', { hour12: false })
</script>

<template>
  <div>
    <h1 class="page-title">
      <span class="mi" aria-hidden="true">forum</span>意見交流
      <RouterLink to="/feedback/want" class="tools muted">查看公開頁面</RouterLink>
    </h1>
    <nav class="filters" aria-label="篩選">
      <button
        v-for="f in FILTERS"
        :key="f.value"
        type="button"
        class="btn"
        :class="{ on: filter === f.value }"
        @click="filter = f.value"
      >
        {{ f.label }}
      </button>
    </nav>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
    <p v-if="!list && !error" class="muted">載入中</p>
    <p v-else-if="list && !shown.length" class="muted">沒有符合的意見</p>

    <section v-for="f in shown" :key="f.id" class="card block item">
      <h2>
        <RouterLink v-if="!f.hidden_at" :to="`/feedback/${f.id}`"
          >#{{ f.id }} {{ f.title }}</RouterLink
        >
        <template v-else>#{{ f.id }} {{ f.title }}</template>
        <span class="badge">{{ kindLabel(f.kind) }}</span>
        <span class="badge" :class="{ ok: f.status !== 'open' }">{{
          statusLabel(f.status, f.kind)
        }}</span>
        <span v-if="f.hidden_at" class="badge bad">已隱藏</span>
      </h2>
      <p v-if="f.component_name" class="small muted">相關圖表：{{ f.component_name }}</p>
      <p class="pre">{{ f.body }}</p>
      <p class="small muted">
        提出者：<RouterLink :to="{ path: '/admin/users', query: { id: f.user_id } }"
          >{{ f.user_name }}（#{{ f.user_id }}）</RouterLink
        >・{{ f.anonymous ? '匿名' : '顯示名稱' }}・我也要 {{ f.votes }}・{{ time(f.created_at) }}
      </p>

      <div v-if="drafts[f.id]" class="edit">
        <label class="field">
          <span>回覆</span>
          <textarea
            v-model="drafts[f.id]!.reply"
            class="input"
            rows="3"
            maxlength="1000"
            placeholder="會公開，並寄信通知提出者"
          ></textarea>
        </label>
        <label class="field">
          <span>轉交機關，用頓號分開</span>
          <input
            v-model="drafts[f.id]!.agencies"
            class="input"
            maxlength="400"
            placeholder="經濟部能源署、環境部"
          />
        </label>
        <p v-if="f.agencies.length" class="small muted suggest">
          資料來源：<button
            v-for="a in f.agencies"
            :key="a"
            type="button"
            class="btn"
            @click="addAgency(f.id, a)"
          >
            {{ a }}
          </button>
        </p>
        <div class="row">
          <label class="field">
            <span>狀態</span>
            <select v-model="drafts[f.id]!.status" class="input">
              <option v-for="s in STATUSES" :key="s" :value="s">
                {{ statusLabel(s, f.kind) }}
              </option>
            </select>
          </label>
          <label class="check">
            <input v-model="drafts[f.id]!.hidden" type="checkbox" />隱藏
          </label>
          <input
            v-if="drafts[f.id]!.hidden"
            v-model="drafts[f.id]!.note"
            class="input note"
            maxlength="200"
            aria-label="隱藏原因"
            placeholder="隱藏原因，只有後台看得到"
          />
          <button type="button" class="btn" :disabled="busy === f.id" @click="save(f)">
            <span class="mi" aria-hidden="true">save</span>儲存
          </button>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.filters {
  display: flex;
  gap: 0.5rem;
  margin-bottom: var(--font-m);
}
.filters .on {
  border-color: var(--accent);
  color: var(--accent);
}
.item h2 {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin: 0 0 0.5rem;
  font-size: var(--font-ms);
}
.item h2 a {
  color: var(--text-primary);
}
.pre {
  white-space: pre-line;
  overflow-wrap: anywhere;
}
.edit {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  margin-top: 0.75rem;
  padding-top: 0.75rem;
  border-top: 1px solid var(--border);
}
.field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: var(--font-s);
}
.row {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 0.75rem;
}
.check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding-bottom: 6px;
}
.suggest {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0;
}
.note {
  flex: 1;
  min-width: 12em;
}
</style>
