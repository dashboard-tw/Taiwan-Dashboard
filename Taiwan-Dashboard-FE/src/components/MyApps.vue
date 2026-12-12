<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ask } from '../lib/ask'
import { onMounted, ref, watch } from 'vue'
import AppApplyDialog from './AppApplyDialog.vue'
import { ApiError } from '../api/client'
import {
  APP_STATUS,
  appImageUrl,
  categoryLabel,
  deleteApp,
  getMyApps,
  type MyApp,
} from '../api/apps'
import { TOPICS } from '../lib/apiSurvey'

const props = defineProps<{ hasClient: boolean | null }>()
const emit = defineEmits<{ changed: []; apps: [MyApp[]] }>()

const apps = ref<MyApp[]>([])
const loadError = ref('')
watch(apps, (v) => emit('apps', v), { immediate: true })
onMounted(async () => {
  try {
    const r = await getMyApps()
    apps.value = r.apps
  } catch {
    loadError.value = '載入失敗，請重新整理。'
  }
})

const dialogOpen = ref(false)
const dialogApp = ref<MyApp | null>(null)
function start(a?: MyApp) {
  dialogApp.value = a ?? null
  dialogOpen.value = true
}
function saved(list: MyApp[]) {
  apps.value = list
  emit('changed')
}

async function remove(a: MyApp) {
  const ok = await ask({
    title: `刪除「${a.name}」？`,
    message: a.published ? '刪除後會從應用活化下架。' : '刪除後無法復原。',
    typeText: a.name,
    typeLabel: '請輸入應用名稱',
    confirm: '刪除',
    danger: true,
  })
  if (!ok) return
  try {
    await deleteApp(a.id)
    apps.value = apps.value.filter((x) => x.id !== a.id)
    emit('changed')
  } catch (e) {
    loadError.value = e instanceof ApiError ? e.message : '刪除失敗，請再試一次'
  }
}

function day(iso: string | null) {
  return iso ? new Date(iso).toLocaleDateString('zh-TW', { timeZone: 'Asia/Taipei' }) : ''
}
function meta(a: MyApp) {
  const when =
    a.status === 'approved' && a.published_at
      ? `${day(a.published_at)} 上架`
      : `${day(a.updated_at)} 送出`
  const topics = a.topics.map((t) => TOPICS[t] ?? t).join('、')
  return topics ? `${when} · ${topics}` : when
}

const STAGES = ['送出', '審核', '上架', '抽測', '完成']
function stage(a: MyApp) {
  if (a.status === 'approved') {
    if (a.check_status === 'ok') return 5
    if (a.check_status === 'testing' || a.check_status === 'issue') return 3
    return 2
  }
  return 1
}
function stageState(a: MyApp, i: number) {
  const n = stage(a)
  const bad = (a.status === 'rejected' && i === 1) || (a.check_status === 'issue' && i === 3)
  if (bad) return 'bad'
  if (i < n) return 'done'
  if (i === n) return 'now'
  return ''
}

function statusText(a: MyApp) {
  if (a.status === 'pending' && a.published) return '修改審核中'
  if (a.status === 'rejected' && a.published) return '修改未通過'
  return APP_STATUS[a.status]
}
</script>

<template>
  <section class="panel apps-panel">
    <div class="panel-head">
      <h2>我的應用</h2>
      <div class="actions">
        <RouterLink to="/showcase/app" class="btn"
          ><span class="mi" aria-hidden="true">apps</span>應用活化</RouterLink
        >
        <button v-if="props.hasClient" type="button" class="btn-highlight" @click="start()">
          <span class="mi" aria-hidden="true">add</span>申請應用活化
        </button>
      </div>
    </div>
    <p v-if="loadError" class="warn small" role="alert">{{ loadError }}</p>
    <div v-if="!apps.length" class="empty">
      <span class="mi" aria-hidden="true">apps</span>
      <p>還沒有申請紀錄。</p>
    </div>

    <ul v-if="apps.length" class="apps">
      <li v-for="a in apps" :key="a.id">
        <img v-if="a.image" :src="appImageUrl(a.image)!" alt="" class="thumb" />
        <span v-else class="thumb empty-thumb mi" aria-hidden="true">apps</span>
        <div class="info">
          <div class="head">
            <strong>{{ a.name }}</strong>
            <span class="badge">{{ categoryLabel(a.category) }}</span>
            <span class="badge" :class="a.status">{{ statusText(a) }}</span>
          </div>
          <span class="muted small">{{ meta(a) }}</span>
          <ol class="track" :aria-label="`${a.name}的進度`">
            <li v-for="(t, i) in STAGES" :key="t" :class="stageState(a, i)">
              <span class="pip" aria-hidden="true"
                ><span v-if="stageState(a, i) === 'done'" class="mi">check</span
                ><span v-else-if="stageState(a, i) === 'bad'" class="mi">priority_high</span
                ><template v-else>{{ i + 1 }}</template></span
              >{{ t
              }}<span v-if="stageState(a, i) === 'now'" class="visually-hidden"
                >，目前在這一步</span
              >
            </li>
          </ol>
          <p v-if="a.review_note" class="note small">原因：{{ a.review_note }}</p>
          <p v-if="a.check_status === 'issue'" class="note small">
            {{ day(a.checked_at) }} 抽測發現問題：{{ a.check_note }}
          </p>
          <span v-else-if="a.check_status === 'ok'" class="muted small"
            >{{ day(a.checked_at) }} 抽測完成</span
          >
          <span v-else-if="a.check_status === 'testing'" class="muted small"
            >{{ day(a.checked_at) }} 開始抽測</span
          >
        </div>
        <div class="actions">
          <button type="button" class="btn edit" @click="start(a)">
            <span class="mi" aria-hidden="true">edit</span>修改
          </button>
          <button type="button" class="btn danger" @click="remove(a)">
            <span class="mi" aria-hidden="true">delete</span>刪除
          </button>
        </div>
      </li>
    </ul>

    <p v-if="apps.length" class="muted small">上架後修改內容，需要重新審核。</p>
    <p v-if="props.hasClient === false" class="muted small">
      建立 API 憑證後才能申請。<RouterLink to="/me/api/keys">前往 API 憑證</RouterLink>
    </p>
    <AppApplyDialog
      :open="dialogOpen"
      :app="dialogApp"
      :apps="apps"
      @close="dialogOpen = false"
      @saved="saved"
    />
  </section>
</template>

<style scoped>
p {
  margin: 0;
}
.apps-panel {
  display: flex;
  flex-direction: column;
}
.empty {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  padding: 2rem 0;
  color: var(--text-muted);
}
.empty .mi {
  font-size: 2.5rem;
}
.empty p {
  margin: 0;
}
.apps {
  display: flex;
  flex-direction: column;
  margin: 0;
  padding: 0;
  list-style: none;
}
.apps > li {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 1rem;
  padding: 0.875rem 0;
  border-bottom: 1px solid var(--border);
}
.apps > li:last-child {
  border-bottom: 0;
}
.apps .thumb {
  width: 3.5rem;
  height: 3.5rem;
  border-radius: 10px;
}
@media (max-width: 47.4375em) {
  .apps > li {
    grid-template-columns: auto minmax(0, 1fr);
  }
  .apps > li .actions {
    grid-column: 1 / -1;
    justify-content: flex-end;
  }
}
.thumb {
  flex-shrink: 0;
  width: 72px;
  height: 45px;
  border-radius: 4px;
  object-fit: contain;
  background: var(--surface-muted);
}
.thumb.wide {
  width: 96px;
  height: 60px;
}
.thumb.empty-thumb {
  display: grid;
  place-items: center;
  color: var(--text-secondary);
}
.track {
  display: flex;
  max-width: 40rem;
  margin: 0.9rem 0 0.5rem;
  padding: 0;
  list-style: none;
}
.track li {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 0.45rem;
  align-items: center;
  color: var(--text-secondary);
  font-size: 0.8rem;
}
.track li:not(:last-child)::after {
  position: absolute;
  top: calc(0.8rem - 1.5px);
  left: calc(50% + 1.05rem);
  right: calc(-50% + 1.05rem);
  height: 3px;
  border-radius: 2px;
  background: var(--border);
  content: '';
}
.track li.done:not(:last-child)::after {
  background: var(--accent);
}
.track .pip {
  display: grid;
  place-items: center;
  width: 1.6rem;
  height: 1.6rem;
  border: 2px solid var(--border);
  border-radius: 50%;
  background: var(--surface);
  color: var(--text-secondary);
  font-size: 0.78rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.track .done .pip,
.track .bad .pip {
  color: #fff;
}
.track .now .pip {
  color: var(--accent);
}
.track .pip .mi {
  font-size: 1rem;
}
.track .done .pip {
  border-color: var(--accent);
  background: var(--accent);
}
.track .now {
  color: var(--text);
  font-weight: 600;
}
.track .now .pip {
  border-color: var(--accent);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--accent) 25%, transparent);
}
.track .bad {
  color: var(--danger-text);
  font-weight: 600;
}
.track .bad .pip {
  border-color: var(--danger-text);
  background: var(--danger-text);
}
.info {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
.head strong {
  overflow-wrap: anywhere;
}
.badge {
  padding: 1px 8px;
  border-radius: 999px;
  border: 1px solid var(--border);
  font-size: var(--font-s);
  color: var(--text-secondary);
}
.badge.approved {
  border-color: var(--ok-text, #3fb950);
  color: var(--ok-text, #3fb950);
}
.badge.rejected,
.badge.removed {
  border-color: var(--danger-text);
  color: var(--danger-text);
}
.note {
  margin: 0;
  color: var(--danger-text);
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
.small {
  font-size: var(--font-s);
}
</style>
