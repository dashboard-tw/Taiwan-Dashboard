<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import AdminFormDialog from '../../components/admin/AdminFormDialog.vue'
import { ask } from '../../lib/ask'
import { computed, onMounted, ref } from 'vue'
import {
  createChannel,
  deleteChannel,
  getChannels,
  testChannel,
  updateChannel,
  type ChannelInput,
  type ChannelKind,
  type ChannelList,
  type NotifyChannel,
  type OutboxRow,
} from '../../api/admin'
import { ApiError } from '../../api/client'
import BarRank from '../../components/dash/BarRank.vue'
import DonutList from '../../components/dash/DonutList.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { useFieldErrors } from '../../composables/useFieldErrors'
import FieldError from '../../components/FieldError.vue'

usePageTitle('通知頻道')

const KINDS: Record<ChannelKind, string> = {
  discord: 'Discord',
  slack: 'Slack',
  telegram: 'Telegram',
  json: 'JSON webhook',
}
const STATUS: Record<OutboxRow['status'], { label: string; cls: string }> = {
  pending: { label: '排隊中', cls: 'warn' },
  sending: { label: '送出中', cls: 'warn' },
  sent: { label: '已送出', cls: 'ok' },
  failed: { label: '失敗', cls: 'bad' },
}

const data = ref<ChannelList | null>(null)
const recent = computed(() => data.value?.recent ?? [])
const sent = computed(() => recent.value.filter((r) => r.status === 'sent').length)
const failed = computed(() => recent.value.filter((r) => r.status === 'failed').length)
const okPct = computed(() => {
  const done = sent.value + failed.value
  return done ? Math.round((sent.value / done) * 100) : 100
})
const STATUS_COLORS: Record<OutboxRow['status'], string> = {
  sent: '#3fb27f',
  pending: '#f0a43a',
  sending: '#5a9cf8',
  failed: '#ed5a5a',
}
const statusItems = computed(() =>
  (Object.keys(STATUS) as OutboxRow['status'][]).map((k) => ({
    label: STATUS[k].label,
    value: recent.value.filter((r) => r.status === k).length,
    color: STATUS_COLORS[k],
  })),
)
const loadError = ref('')
const editing = ref<number | 'new' | null>(null)
const form = ref<ChannelInput>(blank())
const formError = ref('')
const busy = ref(false)
const notice = ref<{ ok: boolean; text: string } | null>(null)

function blank(): ChannelInput {
  return {
    name: '',
    kind: 'discord',
    url: '',
    token: '',
    chat: '',
    secret: '',
    events: [],
    enabled: true,
  }
}

const eventLabel = computed<Record<string, string>>(() => ({
  test: '測試',
  ...Object.fromEntries((data.value?.events ?? []).map((e) => [e.key, e.label])),
}))
const byEvent = computed(() => {
  const m = new Map<string, number>()
  for (const r of recent.value) m.set(r.event, (m.get(r.event) ?? 0) + 1)
  return [...m]
    .map(([e, value]) => ({ label: eventLabel.value[e] ?? e, value }))
    .sort((a, b) => b.value - a.value)
    .slice(0, 6)
})
const current = computed(() =>
  typeof editing.value === 'number'
    ? (data.value?.channels.find((c) => c.id === editing.value) ?? null)
    : null,
)

function message(e: unknown) {
  return e instanceof ApiError ? e.message : '操作失敗，請再試一次'
}

async function load() {
  try {
    data.value = await getChannels()
    loadError.value = ''
  } catch (e) {
    loadError.value = message(e)
  }
}
onMounted(load)

function startNew() {
  form.value = blank()
  editing.value = 'new'
  fields.clear()
  formError.value = ''
}

function startEdit(c: NotifyChannel) {
  form.value = { ...blank(), name: c.name, kind: c.kind, events: [...c.events], enabled: c.enabled }
  editing.value = c.id
  fields.clear()
  formError.value = ''
}

const fields = useFieldErrors()

async function save() {
  const f = form.value
  const isNewOne = !current.value
  const tg = f.kind === 'telegram'
  if (
    !fields.check([
      ['ch-name', !!f.name.trim(), '請填寫名稱'],
      ['ch-token', !isNewOne || !tg || !!f.token.trim(), '請填寫 Bot token'],
      ['ch-chat', !isNewOne || !tg || !!f.chat.trim(), '請填寫 Chat ID'],
      ['ch-url', !isNewOne || tg || !!f.url.trim(), '請填寫 Webhook 網址'],
    ])
  )
    return
  busy.value = true
  formError.value = ''
  try {
    if (editing.value === 'new') await createChannel(form.value)
    else if (typeof editing.value === 'number') await updateChannel(editing.value, form.value)
    editing.value = null
    notice.value = { ok: true, text: '已儲存' }
    await load()
  } catch (e) {
    formError.value = message(e)
  } finally {
    busy.value = false
  }
}

async function remove(c: NotifyChannel) {
  if (
    !(await ask({
      title: `刪除「${c.name}」？`,
      typeText: c.name,
      typeLabel: '請輸入名稱',
      confirm: '刪除',
      danger: true,
    }))
  )
    return
  try {
    await deleteChannel(c.id)
    if (editing.value === c.id) editing.value = null
    notice.value = { ok: true, text: `已刪除「${c.name}」` }
    await load()
  } catch (e) {
    notice.value = { ok: false, text: message(e) }
  }
}

async function test(c: NotifyChannel) {
  notice.value = null
  try {
    await testChannel(c.id)
    notice.value = { ok: true, text: `測試訊息已送到「${c.name}」` }
  } catch (e) {
    notice.value = { ok: false, text: message(e) }
  }
  await load()
}

function time(iso: string | null) {
  if (!iso) return ''
  return new Date(iso).toLocaleString('zh-TW', {
    timeZone: 'Asia/Taipei',
    hour12: false,
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}
</script>

<template>
  <div>
    <h1 class="page-title"><span class="mi" aria-hidden="true">campaign</span>通知頻道</h1>
    <p v-if="data && !data.can_save" class="notice warn">沒有設定 EMAIL_KEY，無法儲存頻道。</p>
    <p v-if="loadError" class="notice bad" role="alert">{{ loadError }}</p>
    <p v-if="notice" :class="['notice', { bad: !notice.ok }]" role="status">{{ notice.text }}</p>

    <div v-if="data" class="grid">
      <div class="stat s3">
        <span class="stat-label"><span class="chip mi" aria-hidden="true">campaign</span>頻道</span>
        <span class="stat-value"
          >{{ data.channels.length
          }}<small>啟用 {{ data.channels.filter((c) => c.enabled).length }}</small></span
        >
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">notifications</span>最近的通知</span
        >
        <span class="stat-value">{{ recent.length }}<small>則</small></span>
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">task_alt</span>送出成功</span
        >
        <span class="stat-value">{{ okPct }}<small>%</small></span>
        <span class="meter"><span :style="{ width: `${okPct}%` }"></span></span>
      </div>
      <div class="stat s3" :class="{ hot: failed > 0 }">
        <span class="stat-label"><span class="chip mi" aria-hidden="true">error</span>失敗</span>
        <span class="stat-value">{{ failed }}<small>則</small></span>
      </div>
    </div>

    <AdminFormDialog
      :open="editing !== null && !!data"
      :title="editing === 'new' ? '新增頻道' : `編輯：${current?.name ?? ''}`"
      @close="editing = null"
    >
      <div v-if="data" class="form">
        <div class="row">
          <label class="field">
            <span>名稱<span class="req-mark" aria-hidden="true">*</span></span>
            <input
              v-model="form.name"
              type="text"
              maxlength="40"
              placeholder="例如：公開頻道"
              data-field="ch-name"
              :aria-invalid="!!fields.errors['ch-name']"
              @input="fields.clear('ch-name')"
            />
            <FieldError :message="fields.errors['ch-name']" />
          </label>
          <label class="field">
            <span>種類<span class="req-mark" aria-hidden="true">*</span></span>
            <select v-model="form.kind">
              <option v-for="k in data.kinds" :key="k" :value="k">{{ KINDS[k] }}</option>
            </select>
          </label>
        </div>

        <p v-if="current" class="sub">目前：{{ current.hint }}</p>
        <template v-if="form.kind === 'telegram'">
          <div class="row">
            <label class="field">
              <span
                >Bot token<span v-if="!current" class="req-mark" aria-hidden="true">*</span></span
              >
              <input
                v-model="form.token"
                type="password"
                autocomplete="off"
                :placeholder="current ? '不改請留空' : ''"
                data-field="ch-token"
                :aria-invalid="!!fields.errors['ch-token']"
                @input="fields.clear('ch-token')"
              />
              <FieldError :message="fields.errors['ch-token']" />
            </label>
            <label class="field">
              <span>Chat ID<span v-if="!current" class="req-mark" aria-hidden="true">*</span></span>
              <input
                v-model="form.chat"
                type="text"
                placeholder="-100… 或 @頻道名稱"
                data-field="ch-chat"
                :aria-invalid="!!fields.errors['ch-chat']"
                @input="fields.clear('ch-chat')"
              />
              <FieldError :message="fields.errors['ch-chat']" />
            </label>
          </div>
        </template>
        <label v-else class="field">
          <span
            >Webhook 網址<span v-if="!current" class="req-mark" aria-hidden="true">*</span></span
          >
          <input
            v-model="form.url"
            type="password"
            autocomplete="off"
            :placeholder="current ? '不改請留空' : 'https://'"
            data-field="ch-url"
            :aria-invalid="!!fields.errors['ch-url']"
            @input="fields.clear('ch-url')"
          />
          <FieldError :message="fields.errors['ch-url']" />
        </label>
        <label v-if="form.kind === 'json'" class="field">
          <span>簽章密鑰（選填）</span>
          <input v-model="form.secret" type="password" autocomplete="off" />
        </label>

        <fieldset class="events">
          <legend>要收的事件</legend>
          <label v-for="e in data.events" :key="e.key" class="check">
            <input v-model="form.events" type="checkbox" :value="e.key" />{{ e.label }}
          </label>
        </fieldset>
        <label class="check"><input v-model="form.enabled" type="checkbox" />啟用</label>

        <p v-if="formError" class="notice bad" role="alert">{{ formError }}</p>
      </div>
      <template #actions>
        <button type="button" class="btn" @click="editing = null">取消</button>
        <button type="button" class="btn-highlight" :disabled="busy" @click="save">儲存</button>
      </template>
    </AdminFormDialog>

    <div v-if="data" class="grid">
      <section class="card block s8" aria-labelledby="channel-list">
        <div class="list-head">
          <h2 id="channel-list">頻道</h2>
          <button type="button" class="btn-highlight" @click="startNew">
            <span class="mi" aria-hidden="true">add</span>新增頻道
          </button>
        </div>
        <table class="wide-table">
          <thead>
            <tr>
              <th>名稱</th>
              <th>種類</th>
              <th>事件</th>
              <th>最近一次</th>
              <th><span class="visually-hidden">操作</span></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in data.channels" :key="c.id">
              <td>
                {{ c.name }}
                <span v-if="!c.enabled" class="badge muted">停用</span>
                <span class="sub">{{ c.hint }}</span>
              </td>
              <td>{{ KINDS[c.kind] }}</td>
              <td>{{ c.events.map((e) => eventLabel[e] ?? e).join('、') || '沒有' }}</td>
              <td>
                <template v-if="c.last_at">
                  <span :class="c.last_ok ? 'ok' : 'bad'">{{ c.last_ok ? '成功' : '失敗' }}</span>
                  {{ time(c.last_at) }}
                  <span v-if="!c.last_ok" class="sub error-cell">{{ c.last_error }}</span>
                </template>
                <span v-else class="muted">還沒送過</span>
              </td>
              <td>
                <div class="ops">
                  <button type="button" class="btn" @click="test(c)">送測試</button>
                  <button type="button" class="btn edit" @click="startEdit(c)">編輯</button>
                  <button type="button" class="btn danger" @click="remove(c)">刪除</button>
                </div>
              </td>
            </tr>
            <tr v-if="data.channels.length === 0">
              <td colspan="5" class="muted">還沒有頻道</td>
            </tr>
          </tbody>
        </table>
        <ul class="entries">
          <li v-for="c in data.channels" :key="c.id">
            <div class="e-head">
              <strong>{{ c.name }}</strong>
              <span class="chip-tag">{{ KINDS[c.kind] }}</span>
              <span v-if="!c.enabled" class="badge muted">停用</span>
              <span class="e-right small">
                <template v-if="c.last_at">
                  <span :class="c.last_ok ? 'ok' : 'bad'">{{ c.last_ok ? '成功' : '失敗' }}</span>
                  {{ time(c.last_at) }}
                </template>
                <span v-else class="muted">還沒送過</span>
              </span>
            </div>
            <p class="e-sub muted small">{{ c.hint }}</p>
            <div class="e-tags">
              <span v-for="e in c.events" :key="e">{{ eventLabel[e] ?? e }}</span>
              <span v-if="c.events.length === 0" class="muted small">沒有要收的事件</span>
            </div>
            <p v-if="c.last_at && !c.last_ok" class="e-error">{{ c.last_error }}</p>
            <div class="ops e-ops">
              <button type="button" class="btn" @click="test(c)">送測試</button>
              <button type="button" class="btn edit" @click="startEdit(c)">編輯</button>
              <button type="button" class="btn danger" @click="remove(c)">刪除</button>
            </div>
          </li>
          <li v-if="data.channels.length === 0" class="muted">還沒有頻道</li>
        </ul>
      </section>
      <div class="side s4">
        <section class="panel">
          <div class="panel-head"><h2>送出狀態</h2></div>
          <DonutList :items="statusItems" total-label="則" />
        </section>
        <section class="panel">
          <div class="panel-head"><h2>最常發的事件</h2></div>
          <BarRank :items="byEvent" unit="則" />
        </section>
      </div>
    </div>

    <section v-if="data" class="card block" aria-labelledby="channel-recent">
      <h2 id="channel-recent">最近的通知</h2>
      <table class="wide-table">
        <thead>
          <tr>
            <th>頻道</th>
            <th>事件</th>
            <th>內容</th>
            <th>狀態</th>
            <th>時間</th>
            <th>原因</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in data.recent" :key="r.id">
            <td>{{ r.channel }}</td>
            <td>{{ eventLabel[r.event] ?? r.event }}</td>
            <td>{{ r.title }}</td>
            <td>
              <span class="badge" :class="STATUS[r.status].cls">{{ STATUS[r.status].label }}</span>
            </td>
            <td>{{ time(r.sent_at ?? r.created_at) }}</td>
            <td class="error-cell">{{ r.last_error }}</td>
          </tr>
          <tr v-if="data.recent.length === 0">
            <td colspan="6" class="muted">還沒有通知</td>
          </tr>
        </tbody>
      </table>
      <ul class="entries">
        <li v-for="r in data.recent" :key="r.id">
          <div class="e-head">
            <strong>{{ r.title }}</strong>
            <span class="badge" :class="STATUS[r.status].cls">{{ STATUS[r.status].label }}</span>
          </div>
          <p class="e-sub muted small">
            {{ r.channel }}・{{ eventLabel[r.event] ?? r.event }}・{{
              time(r.sent_at ?? r.created_at)
            }}
          </p>
          <p v-if="r.last_error" class="e-error">{{ r.last_error }}</p>
        </li>
        <li v-if="data.recent.length === 0" class="muted">還沒有通知</li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.grid > .block {
  margin-bottom: 0;
}
.hot {
  --tone: #ed5a5a;
}
.side {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
.side .panel {
  margin: 0;
}
.list-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 0.75rem;
}
.list-head h2 {
  margin: 0;
}
.list-head .btn-highlight {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
}
.list-head .mi {
  font-size: 1.1rem;
}
.form {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.75rem;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 0.875rem;
}
.field input,
.field select {
  padding: 0.45rem 0.5rem;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text-primary);
  font: inherit;
}
.events {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1rem;
  margin: 0;
  padding: 0.5rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  font-size: 0.875rem;
}
.events legend {
  padding: 0 4px;
  color: var(--text-muted);
}
.check {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.875rem;
}
.actions,
.ops {
  display: flex;
  gap: 0.5rem;
}
.ops {
  justify-content: flex-end;
  white-space: nowrap;
}
.notice:not(.bad) {
  color: var(--text-primary);
}
@media (max-width: 47.4375em) {
  .row {
    grid-template-columns: minmax(0, 1fr);
  }
}
.entries {
  display: none;
  margin: 0;
  padding: 0;
  list-style: none;
}
.entries > li {
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
  padding: 0.75rem 0;
  border-bottom: 1px solid var(--border);
}
.entries > li:first-child {
  border-top: 1px solid var(--border);
}
.e-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.25rem 0.625rem;
}
.e-right {
  margin-left: auto;
}
.e-sub,
.e-error {
  margin: 0;
  overflow-wrap: anywhere;
}
.e-error {
  color: var(--danger-text);
  font-size: 0.8125rem;
}
.chip-tag,
.e-tags span:not(.muted) {
  padding: 0.0625rem 0.5rem;
  border: 1px solid var(--border);
  border-radius: 999px;
  color: var(--text-secondary);
  font-size: 0.75rem;
}
.e-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem;
}
.e-ops {
  justify-content: flex-end;
}
@media (max-width: 75em) {
  .grid > .s8 {
    grid-column: 1 / -1;
    order: 1;
  }
  .wide-table {
    display: none;
  }
  .entries {
    display: block;
  }
}
</style>
