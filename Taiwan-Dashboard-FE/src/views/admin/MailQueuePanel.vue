<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  getMailQueue,
  getMailTemplates,
  retryMail,
  type MailQueue,
  type QueuedMail,
} from '../../api/admin'
import { ApiError } from '../../api/client'
import AdminPager from '../../components/admin/AdminPager.vue'

const STATUS: Record<QueuedMail['status'], { label: string; cls: string }> = {
  pending: { label: '排隊中', cls: 'warn' },
  sending: { label: '寄送中', cls: 'warn' },
  sent: { label: '已寄出', cls: 'ok' },
  failed: { label: '失敗', cls: 'bad' },
  skipped: { label: '略過', cls: 'muted' },
}

const queue = ref<MailQueue | null>(null)
const error = ref('')
const busy = ref(0)
const filter = reactive<{ status: QueuedMail['status'] | ''; template: string; page: number }>({
  status: '',
  template: '',
  page: 1,
})
const templates = ref<{ key: string; name: string }[]>([])
const filtered = computed(() => !!(filter.status || filter.template))

let seq = 0
async function load() {
  const n = ++seq
  try {
    const q = await getMailQueue({ ...filter })
    if (n !== seq) return
    queue.value = q
    error.value = ''
  } catch (e) {
    if (n === seq) error.value = e instanceof ApiError ? e.message : '佇列狀態暫時無法取得'
  }
}
watch(
  () => [filter.status, filter.template],
  () => {
    filter.page = 1
    void load()
  },
)
watch(
  () => filter.page,
  () => void load(),
)
onMounted(async () => {
  void load()
  try {
    templates.value = (await getMailTemplates()).templates
      .filter((t) => t.key !== 'footer')
      .map((t) => ({ key: t.key, name: t.name }))
  } catch {
    templates.value = []
  }
})
function resetFilter() {
  filter.status = ''
  filter.template = ''
}

async function retry(id: number) {
  busy.value = id
  try {
    await retryMail(id)
    await load()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '操作失敗，請再試一次'
  } finally {
    busy.value = 0
  }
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
  <section class="card block" aria-labelledby="mail-queue-title">
    <h2 id="mail-queue-title">
      寄送佇列
      <button type="button" class="refresh" @click="load">
        <span class="mi" aria-hidden="true">refresh</span>重新整理
      </button>
    </h2>
    <div class="q-filters">
      <label>
        <span>狀態</span>
        <select v-model="filter.status" class="select">
          <option value="">全部</option>
          <option v-for="(v, k) in STATUS" :key="k" :value="k">{{ v.label }}</option>
        </select>
      </label>
      <label>
        <span>信件</span>
        <select v-model="filter.template" class="select">
          <option value="">全部</option>
          <option v-for="t in templates" :key="t.key" :value="t.key">{{ t.name }}</option>
        </select>
      </label>
      <button v-if="filtered" type="button" class="btn" @click="resetFilter">清除篩選</button>
      <span v-if="queue" class="muted small q-total">共 {{ queue.total }} 封</span>
    </div>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
    <template v-if="queue">
      <p v-if="queue.sandbox" class="notice warn">沙盒模式：信不會真的寄出。</p>
      <table class="q-table">
        <thead>
          <tr>
            <th>信件</th>
            <th>狀態</th>
            <th class="num">嘗試</th>
            <th>建立</th>
            <th>寄出/下次嘗試</th>
            <th>原因</th>
            <th><span class="visually-hidden">操作</span></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in queue.recent" :key="m.id">
            <td>{{ m.name }}</td>
            <td>
              <span class="badge" :class="STATUS[m.status].cls">{{ STATUS[m.status].label }}</span>
            </td>
            <td class="num">{{ m.attempts }}</td>
            <td>{{ time(m.created_at) }}</td>
            <td>
              {{
                m.sent_at ? time(m.sent_at) : m.status === 'pending' ? time(m.next_attempt_at) : ''
              }}
            </td>
            <td class="error-cell">{{ m.last_error }}</td>
            <td>
              <button
                v-if="m.status === 'failed'"
                type="button"
                class="btn warn"
                :disabled="busy === m.id"
                @click="retry(m.id)"
              >
                重寄
              </button>
            </td>
          </tr>
          <tr v-if="queue.recent.length === 0">
            <td colspan="7" class="muted">{{ filtered ? '沒有符合的信' : '還沒有寄過信' }}</td>
          </tr>
        </tbody>
      </table>
      <ul class="q-cards">
        <li v-for="m in queue.recent" :key="m.id">
          <div class="qc-head">
            <strong>{{ m.name }}</strong>
            <span class="badge" :class="STATUS[m.status].cls">{{ STATUS[m.status].label }}</span>
            <span v-if="m.attempts > 1" class="muted small">嘗試 {{ m.attempts }} 次</span>
          </div>
          <p class="qc-time muted small">
            建立 {{ time(m.created_at) }}
            <template v-if="m.sent_at">・寄出 {{ time(m.sent_at) }}</template>
            <template v-else-if="m.status === 'pending'"
              >・下次嘗試 {{ time(m.next_attempt_at) }}</template
            >
          </p>
          <p v-if="m.last_error" class="qc-error" :class="{ soft: m.status !== 'failed' }">
            {{ m.last_error }}
          </p>
          <div v-if="m.status === 'failed'" class="qc-foot">
            <button type="button" class="btn warn" :disabled="busy === m.id" @click="retry(m.id)">
              重寄
            </button>
          </div>
        </li>
        <li v-if="queue.recent.length === 0" class="muted">
          {{ filtered ? '沒有符合的信' : '還沒有寄過信' }}
        </li>
      </ul>
      <AdminPager
        :page="queue.page"
        :pages="queue.pages"
        label="寄送佇列分頁"
        @go="filter.page = $event"
      />
    </template>
  </section>
</template>

<style scoped>
.q-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 0.75rem 1rem;
  margin: 0.5rem 0 0.75rem;
}
.q-filters label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.q-filters .select {
  min-width: 9rem;
}
.q-total {
  margin-left: auto;
}
@media (max-width: 47.4375em) {
  .q-filters {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  }
  .q-filters .select {
    width: 100%;
    min-width: 0;
  }
  .q-total {
    margin-left: 0;
  }
}
.q-cards {
  display: none;
  margin: 0;
  padding: 0;
  list-style: none;
}
.q-cards > li {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  column-gap: 1rem;
  row-gap: 0.25rem;
  padding: 0.75rem 0;
  border-bottom: 1px solid var(--border);
}
.q-cards > li:first-child {
  border-top: 1px solid var(--border);
}
.q-cards > li > :not(.qc-foot) {
  grid-column: 1;
}
.qc-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.25rem 0.625rem;
}
.qc-time,
.qc-error {
  margin: 0;
}
.qc-error {
  color: var(--danger-text);
  font-size: 0.8125rem;
  overflow-wrap: anywhere;
}
.qc-error.soft {
  color: var(--text-muted);
}
.qc-foot {
  grid-column: 2;
  grid-row: 1 / span 3;
  align-self: center;
}
@media (max-width: 75em) {
  .q-table {
    display: none;
  }
  .q-cards {
    display: block;
  }
}
.refresh {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius);
  background: none;
  color: var(--text-muted);
  font-size: var(--font-s);
  font-weight: 400;
  cursor: pointer;
}
.refresh .mi {
  font-size: 1rem;
}
</style>
