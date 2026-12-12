<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ask } from '../../lib/ask'
import { computed, ref, watch } from 'vue'
import { updateFeedback, type AdminFeedback } from '../../api/admin'
import { ApiError } from '../../api/client'
import { statusLabel, type FeedbackStatus } from '../../api/feedback'

const props = defineProps<{ item: AdminFeedback }>()
const emit = defineEmits<{ changed: [] }>()

const STATUSES: FeedbackStatus[] = ['open', 'forwarded', 'replied', 'done', 'declined']

const status = ref<FeedbackStatus>('open')
const agencies = ref('')
const dataset = ref('')
const fields = ref('')
const hidden = ref(false)
const note = ref('')
const busy = ref(false)
const error = ref('')
const saved = ref(false)

watch(
  () => props.item,
  (f) => {
    status.value = f.status
    agencies.value = f.forwarded_to.join('、')
    dataset.value = f.dataset_name
    fields.value = f.data_fields
    hidden.value = !!f.hidden_at
    note.value = f.hidden_note
  },
  { immediate: true },
)

function agencyList(s: string) {
  return s
    .split(/[、,，\n]/)
    .map((a) => a.trim())
    .filter(Boolean)
}

const suggestions = computed(() =>
  [...new Set([props.item.suggested_agency, ...props.item.agencies].filter(Boolean))].filter(
    (a) => !agencyList(agencies.value).includes(a),
  ),
)

function addAgency(name: string) {
  agencies.value = [...agencyList(agencies.value), name].join('、')
}

async function save() {
  if (busy.value) return
  if (
    hidden.value &&
    !props.item.hidden_at &&
    !(await ask({ title: '隱藏這則意見？', confirm: '隱藏' }))
  )
    return
  busy.value = true
  error.value = ''
  saved.value = false
  try {
    await updateFeedback(props.item.id, {
      status: status.value,
      forwarded_to: agencyList(agencies.value),
      hidden: hidden.value,
      hidden_note: note.value,
      dataset_name: dataset.value,
      data_fields: fields.value,
    })
    saved.value = true
    emit('changed')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '儲存失敗，請再試一次。'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="manage" aria-labelledby="fb-manage">
    <h2 id="fb-manage">管理</h2>
    <p class="who">
      提出者：<RouterLink :to="{ path: '/admin/users', query: { id: item.user_id } }"
        >{{ item.user_name }} #{{ item.user_id }}</RouterLink
      >
    </p>
    <form class="form" @submit.prevent="save">
      <label class="field">
        <span>狀態<span class="req-mark" aria-hidden="true">*</span></span>
        <select v-model="status" class="input">
          <option v-for="s in STATUSES" :key="s" :value="s">{{ statusLabel(s, item.kind) }}</option>
        </select>
      </label>
      <label class="field">
        <span>轉交機關</span>
        <input v-model="agencies" class="input" maxlength="400" aria-describedby="fb-agency-hint" />
      </label>
      <p id="fb-agency-hint" class="hint">用頓號分開。</p>
      <div v-if="suggestions.length" class="chips">
        <button
          v-for="a in suggestions"
          :key="a"
          type="button"
          class="chip"
          :aria-label="`加入 ${a}`"
          @click="addAgency(a)"
        >
          <span class="mi" aria-hidden="true">add</span>{{ a }}
        </button>
      </div>
      <template v-if="item.kind === 'want'">
        <label class="field">
          <span>建議資料集名稱</span>
          <input v-model="dataset" class="input" maxlength="100" />
        </label>
        <label class="field">
          <span>建議開放的欄位</span>
          <textarea v-model="fields" class="input" rows="3" maxlength="500"></textarea>
        </label>
      </template>
      <label class="check"><input v-model="hidden" type="checkbox" />隱藏這則意見</label>
      <label v-if="hidden" class="field">
        <span>隱藏原因</span>
        <input v-model="note" class="input" maxlength="200" />
      </label>
      <p class="warn" :class="{ empty: !error }" role="alert">{{ error }}</p>
      <div class="actions">
        <button type="submit" class="btn-highlight" :disabled="busy">儲存</button>
        <span class="hint" role="status">{{ saved ? '已儲存' : '' }}</span>
      </div>
    </form>
  </section>
</template>

<style scoped>
.manage {
  margin-top: 1.25rem;
  padding-top: 1rem;
  border-top: 1px solid var(--border);
}
h2 {
  margin: 0 0 0.5rem;
  font-size: var(--font-m);
}
.who {
  margin: 0 0 0.75rem;
  color: var(--text-secondary);
  font-size: 0.875rem;
  overflow-wrap: anywhere;
}
.who a {
  color: var(--accent);
}
.form {
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.input {
  width: 100%;
  padding: 0.35rem 0.6rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text-primary);
  font: inherit;
  font-size: 1rem;
}
textarea.input {
  resize: vertical;
}
.hint {
  margin: -0.35rem 0 0;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.actions .hint {
  margin: 0;
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 0.15rem 0.6rem 0.15rem 0.4rem;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  font-size: 0.875rem;
  cursor: pointer;
}
.chip:hover {
  border-color: var(--accent);
}
.chip .mi {
  font-size: 1rem;
}
.check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.warn.empty {
  margin: 0;
  padding: 0;
  border: 0;
}
.actions {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}
.btn-highlight {
  padding: 0.4rem 1.4rem;
}
</style>
