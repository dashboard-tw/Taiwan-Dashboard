<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import DialogContainer from './DialogContainer.vue'
import { current } from '../../lib/ask'

const text = ref('')
const field = ref<HTMLInputElement | HTMLTextAreaElement | null>(null)
const cancelBtn = ref<HTMLButtonElement | null>(null)
const okBtn = ref<HTMLButtonElement | null>(null)

const req = computed(() => current.value)
const icon = computed(() => {
  const r = req.value
  if (!r) return ''
  if (r.copy !== undefined) return 'content_copy'
  return r.danger ? 'delete' : 'error'
})
const copyRows = computed(() => Math.min(12, (req.value?.copy ?? '').split('\n').length))
const ready = computed(() => {
  const r = req.value
  if (!r) return false
  if (r.typeText !== undefined) return text.value.trim() === r.typeText.trim()
  if (r.input?.required) return text.value.trim() !== ''
  return true
})

watch(req, async (r) => {
  text.value = ''
  if (!r) return
  await nextTick()
  if (field.value) {
    field.value.focus()
    if (r.copy !== undefined) {
      field.value.select()
      field.value.scrollTop = 0
      field.value.scrollLeft = 0
    }
  } else if (r.danger) {
    cancelBtn.value?.focus()
  } else {
    okBtn.value?.focus()
  }
})

function cancel() {
  req.value?.resolve(null)
}
function ok() {
  const r = req.value
  if (!r || !ready.value) return
  r.resolve(r.input ? text.value.trim() : '')
}
</script>

<template>
  <DialogContainer
    :open="!!req"
    :label="req?.title ?? ''"
    :panel-class="req?.copy !== undefined ? 'ask-panel ask-copy' : 'ask-panel'"
    @close="cancel"
  >
    <form v-if="req" :class="['ask', { wide: req.copy !== undefined }]" @submit.prevent="ok">
      <div class="body">
        <span
          :class="['icon', { danger: req.danger, info: req.copy !== undefined }]"
          aria-hidden="true"
          ><span class="mi">{{ icon }}</span></span
        >
        <div class="text">
          <h2>{{ req.title }}</h2>
          <p v-if="req.message">{{ req.message }}</p>
          <template v-if="req.typeText !== undefined">
            <label class="type-label" for="ask-type"
              >{{ req.typeLabel ?? '請輸入' }} <b>{{ req.typeText }}</b
              ><span class="req-mark" aria-hidden="true">*</span></label
            >
            <input
              id="ask-type"
              ref="field"
              v-model="text"
              class="input"
              autocomplete="off"
              spellcheck="false"
            />
          </template>
          <template v-else-if="req.input">
            <label class="type-label" for="ask-input"
              >{{ req.input.label
              }}<span v-if="req.input.required" class="req-mark" aria-hidden="true">*</span></label
            >
            <input
              id="ask-input"
              ref="field"
              v-model="text"
              class="input"
              autocomplete="off"
              :maxlength="req.input.maxlength"
            />
          </template>
        </div>
      </div>
      <textarea
        v-if="req.copy !== undefined"
        ref="field"
        class="input copy"
        readonly
        :rows="copyRows"
        wrap="off"
        spellcheck="false"
        :value="req.copy"
        aria-label="要複製的文字"
      ></textarea>
      <div class="foot">
        <button v-if="req.cancel !== ''" ref="cancelBtn" type="button" class="btn" @click="cancel">
          {{ req.cancel ?? '取消' }}
        </button>
        <button
          ref="okBtn"
          type="submit"
          :class="req.danger ? 'btn-danger' : 'btn-highlight'"
          :disabled="!ready"
        >
          {{ req.confirm ?? '確定' }}
        </button>
      </div>
    </form>
  </DialogContainer>
</template>

<style>
.dialog-panel.ask-panel {
  padding: 1.35rem 1.4rem 1.1rem;
  border-color: color-mix(in srgb, var(--border) 60%, transparent);
  border-radius: 14px;
  box-shadow: 0 1.25rem 3.5rem rgb(0 0 0 / 45%);
}
.dialog-panel.ask-copy {
  padding: 1.1rem 1.1rem 1rem;
  overflow-x: hidden;
}
</style>

<style scoped>
.ask {
  width: min(26rem, calc(100vw - 4rem));
}
.body {
  display: flex;
  gap: 0.85rem;
  align-items: flex-start;
}
.icon {
  display: grid;
  flex: none;
  place-items: center;
  width: 2.25rem;
  height: 2.25rem;
  border-radius: 50%;
  background: color-mix(in srgb, #f0a43a 18%, transparent);
  color: #f0a43a;
}
.icon.danger {
  background: color-mix(in srgb, #ed5a5a 18%, transparent);
  color: #ed5a5a;
}
.icon.info {
  background: color-mix(in srgb, #5a9cf8 18%, transparent);
  color: #5a9cf8;
}
.icon .mi {
  font-size: 1.25rem;
}
.text {
  flex: 1;
  min-width: 0;
}
h2 {
  margin: 0.35rem 0 0.4rem;
  font-size: var(--font-m);
  overflow-wrap: anywhere;
}
p {
  margin: 0;
  color: var(--text-secondary);
  line-height: 1.6;
}
.type-label {
  display: block;
  margin: 0.85rem 0 0.35rem;
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.type-label b {
  padding: 0.1rem 0.45rem;
  border-radius: 6px;
  background: var(--surface-muted);
  color: var(--text-primary);
  overflow-wrap: anywhere;
}
.input {
  width: 100%;
  box-sizing: border-box;
  padding: 0.55rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg, var(--surface));
  color: var(--text-primary);
  font: inherit;
}
.input:focus {
  outline: 2px solid var(--accent-strong);
  outline-offset: -1px;
}
.ask.wide {
  width: 32rem;
  max-width: 100%;
}
.ask.wide .body {
  align-items: center;
  gap: 0.75rem;
}
.ask.wide h2 {
  margin: 0 0 0.15rem;
}
.ask.wide p {
  font-size: var(--font-s);
  line-height: 1.5;
}
.copy {
  display: block;
  margin-top: 0.9rem;
  padding: 0.7rem 0.85rem;
  overflow: auto;
  font-family: var(--font-mono, ui-monospace, monospace);
  font-size: 0.8125rem;
  line-height: 1.6;
  min-height: 5.5rem;
  max-height: calc(100dvh - 13rem);
  white-space: pre;
  resize: none;
}
.ask.wide .foot {
  margin-top: 0.9rem;
}
.copy::selection {
  background: color-mix(in srgb, var(--accent) 35%, transparent);
  color: inherit;
}
.foot {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  margin-top: 1.25rem;
}
.foot button {
  padding: 0.5rem 1.1rem;
  border-radius: 8px;
}
.btn {
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface-muted);
  color: var(--text-primary);
  font: inherit;
  cursor: pointer;
}
.btn-danger {
  border: 0;
  border-radius: var(--radius);
  background: #c43c3c;
  color: #ffffff;
  font: inherit;
  cursor: pointer;
}
.btn-danger:disabled,
.btn-highlight:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
</style>
