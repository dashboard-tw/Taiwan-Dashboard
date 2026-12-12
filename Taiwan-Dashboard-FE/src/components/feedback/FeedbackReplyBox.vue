<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { createFeedbackReply, getReplySignature, setReplySignature } from '../../api/admin'
import { ApiError } from '../../api/client'
import { useFieldErrors } from '../../composables/useFieldErrors'
import FieldError from '../FieldError.vue'

const props = defineProps<{ id: number }>()
const emit = defineEmits<{ changed: [] }>()

const body = ref('')
const busy = ref(false)
const error = ref('')
const signature = ref('')
const fallback = ref('臺灣儀表板')
const editingSig = ref(false)
const sigDraft = ref('')

onMounted(async () => {
  try {
    const s = await getReplySignature()
    signature.value = s.signature
    fallback.value = s.default
  } catch {
    signature.value = ''
  }
})

const fields = useFieldErrors()

async function send() {
  if (busy.value) return
  if (!fields.check([['fb-reply', !!body.value.trim(), '請填寫回覆內容']])) return
  busy.value = true
  error.value = ''
  try {
    await createFeedbackReply(props.id, body.value)
    body.value = ''
    emit('changed')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '送出失敗，請再試一次。'
  } finally {
    busy.value = false
  }
}

function editSig() {
  sigDraft.value = signature.value
  editingSig.value = true
}

async function saveSig() {
  error.value = ''
  try {
    signature.value = (await setReplySignature(sigDraft.value)).signature
    editingSig.value = false
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '儲存失敗，請再試一次。'
  }
}
</script>

<template>
  <form class="reply-form" novalidate @submit.prevent="send">
    <label for="fb-reply" class="label"
      >回覆<span class="req-mark" aria-hidden="true">*</span></label
    >
    <textarea
      id="fb-reply"
      v-model="body"
      class="input"
      rows="4"
      maxlength="1000"
      aria-describedby="fb-reply-hint"
      data-field="fb-reply"
      :aria-invalid="!!fields.errors['fb-reply']"
      @input="fields.clear('fb-reply')"
    ></textarea>
    <FieldError :message="fields.errors['fb-reply']" />
    <p id="fb-reply-hint" class="hint">送出後會公開，並寄信給提出者。</p>
    <div v-if="editingSig" class="sig">
      <label for="fb-sig">署名</label>
      <input
        id="fb-sig"
        v-model="sigDraft"
        class="input short"
        maxlength="30"
        :placeholder="fallback"
      />
      <button type="button" class="btn-plain" @click="saveSig">儲存署名</button>
      <button type="button" class="btn-plain" @click="editingSig = false">取消</button>
    </div>
    <p v-else class="sig">
      署名：{{ signature || fallback }}
      <button type="button" class="link" @click="editSig">修改</button>
    </p>
    <p class="warn" :class="{ empty: !error }" role="alert">{{ error }}</p>
    <div>
      <button type="submit" class="btn-highlight" :disabled="busy">
        {{ busy ? '送出中' : '送出回覆' }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.reply-form {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin-top: 1.25rem;
}
.label {
  font-weight: 500;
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
}
.input.short {
  width: auto;
  max-width: 14em;
}
textarea.input {
  resize: vertical;
}
.hint,
.sig {
  margin: 0;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.sig {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
}
.link {
  padding: 0;
  border: 0;
  background: none;
  color: var(--accent);
  font: inherit;
  text-decoration: underline;
  cursor: pointer;
}
.btn-plain {
  padding: 0.3rem 0.8rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  cursor: pointer;
}
.btn-plain:hover {
  background: var(--surface-muted);
}
.warn.empty {
  margin: 0;
  padding: 0;
  border: 0;
}
.btn-highlight {
  padding: 0.4rem 1.4rem;
}
</style>
