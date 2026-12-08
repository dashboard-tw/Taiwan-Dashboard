<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ref } from 'vue'
import { updateFeedbackReply } from '../../api/admin'
import { ApiError } from '../../api/client'
import type { FeedbackReply } from '../../api/feedback'

const props = defineProps<{ id: number; reply: FeedbackReply; floor: number }>()
const emit = defineEmits<{ changed: [] }>()

const editing = ref(false)
const draft = ref('')
const busy = ref(false)
const error = ref('')

function edit() {
  draft.value = props.reply.body
  editing.value = true
}

async function run(change: { body?: string; hidden?: boolean }) {
  if (busy.value) return
  if (change.hidden && !confirm(`確定要隱藏 ${props.floor} 樓的回覆嗎？`)) return
  busy.value = true
  error.value = ''
  try {
    await updateFeedbackReply(props.id, props.reply.id, change)
    editing.value = false
    emit('changed')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '儲存失敗，請再試一次。'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="reply-tools">
    <form v-if="editing" class="edit" @submit.prevent="run({ body: draft })">
      <label :for="`fb-edit-${reply.id}`" class="visually-hidden">編輯 {{ floor }} 樓回覆</label>
      <textarea
        :id="`fb-edit-${reply.id}`"
        v-model="draft"
        class="input"
        rows="4"
        maxlength="1000"
        required
      ></textarea>
      <div class="row">
        <button type="submit" class="btn-plain" :disabled="busy">儲存</button>
        <button type="button" class="btn-plain" @click="editing = false">取消</button>
      </div>
    </form>
    <div v-else class="row">
      <button type="button" class="btn-plain" :aria-label="`編輯 ${floor} 樓`" @click="edit">
        編輯
      </button>
      <button
        v-if="reply.hidden"
        type="button"
        class="btn-plain"
        :aria-label="`恢復 ${floor} 樓`"
        :disabled="busy"
        @click="run({ hidden: false })"
      >
        恢復
      </button>
      <button
        v-else
        type="button"
        class="btn-plain"
        :aria-label="`隱藏 ${floor} 樓`"
        :disabled="busy"
        @click="run({ hidden: true })"
      >
        隱藏
      </button>
    </div>
    <p class="warn" :class="{ empty: !error }" role="alert">{{ error }}</p>
  </div>
</template>

<style scoped>
.reply-tools {
  margin-top: 0.6rem;
}
.edit {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.input {
  width: 100%;
  padding: 0.45rem 0.7rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text-primary);
  font: inherit;
  line-height: 1.7;
  resize: vertical;
}
.row {
  display: flex;
  gap: 0.5rem;
}
.btn-plain {
  padding: 0.2rem 0.7rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
  font-size: 0.875rem;
  cursor: pointer;
}
.btn-plain:hover {
  border-color: var(--accent);
}
.warn.empty {
  margin: 0;
  padding: 0;
  border: 0;
}
</style>
