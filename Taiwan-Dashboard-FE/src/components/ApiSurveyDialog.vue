<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import WizardDialog, { type WizardStep } from './wizard/WizardDialog.vue'
import ApiTerms from './ApiTerms.vue'
import { ask } from '../lib/ask'
import type { ApiSurvey } from '../api/me'
import { IDENTITIES, PURPOSES, PUSH, TOPICS, topicNames } from '../lib/apiSurvey'

const props = defineProps<{
  open: boolean
  initial: ApiSurvey | null
  terms?: boolean
  title: string
  finish: string
  busy: boolean
  error: string
}>()
const emit = defineEmits<{ close: []; submit: [ApiSurvey] }>()

type Key = 'terms' | 'who' | 'topics' | 'app' | 'confirm'
const ALL: Record<Key, WizardStep> = {
  terms: { title: '使用規範', sub: '看完後同意' },
  who: { title: '身分與用途', sub: '各選一個' },
  topics: { title: '關注的資料', sub: '可以複選' },
  app: { title: '你的應用', sub: '名稱可以跳過' },
  confirm: { title: '確認送出', sub: '檢查一遍' },
}

const blank = (): ApiSurvey => ({
  identity: '',
  purpose: '',
  app_name: '',
  app_url: '',
  topics: [],
  wants_push: '',
})

const step = ref(0)
const form = ref<ApiSurvey>(blank())
const agreed = ref(false)
const hint = ref('')
const initialJson = ref('')

const keys = computed<Key[]>(() =>
  props.terms ? ['terms', 'who', 'topics', 'app', 'confirm'] : ['who', 'topics', 'app', 'confirm'],
)
const steps = computed(() => keys.value.map((k) => ALL[k]))
const cur = computed(() => keys.value[step.value]!)
const last = computed(() => keys.value.length - 1)

watch(
  () => props.open,
  (open) => {
    if (!open) return
    const s = props.initial
    form.value = s ? { ...s, topics: [...s.topics] } : blank()
    step.value = 0
    agreed.value = false
    hint.value = ''
    initialJson.value = JSON.stringify(form.value)
  },
  { immediate: true },
)

function problem(k: Key): string {
  const f = form.value
  if (k === 'who') {
    if (!f.identity) return '請選擇身分類別'
    if (!f.purpose) return '請選擇資料用途'
  }
  if (k === 'topics' && !f.topics.length) return '請至少選一個'
  if (k === 'app' && !f.wants_push) return '請選擇是否需要即時推送'
  if (k === 'terms' && !agreed.value) return '請勾選我同意 API 使用規範'
  return ''
}
const reachable = computed(() => {
  let i = 0
  while (i < last.value && !problem(keys.value[i]!)) i++
  return i
})

function go(i: number) {
  hint.value = ''
  step.value = i
}
function goKey(k: Key) {
  const i = keys.value.indexOf(k)
  if (i >= 0 && i <= reachable.value) go(i)
}
function next() {
  const p = problem(cur.value)
  if (p) {
    hint.value = p
    return
  }
  if (step.value < last.value) go(step.value + 1)
  else emit('submit', { ...form.value, topics: [...form.value.topics] })
}

function toggle(t: string) {
  const list = form.value.topics
  form.value.topics = list.includes(t) ? list.filter((x) => x !== t) : [...list, t]
}

async function close() {
  if (props.busy) return
  if (JSON.stringify(form.value) !== initialJson.value) {
    const ok = await ask({
      title: '放棄填寫？',
      message: '填寫的內容不會儲存。',
      confirm: '放棄',
      danger: true,
    })
    if (!ok) return
  }
  emit('close')
}

const summary = computed(() => {
  const f = form.value
  return [
    { k: '身分類別', v: IDENTITIES[f.identity] ?? f.identity, to: 'who' as Key },
    { k: '資料用途', v: PURPOSES[f.purpose] ?? f.purpose, to: 'who' as Key },
    { k: '關注的資料', v: topicNames(f.topics), to: 'topics' as Key },
    { k: '應用名稱', v: f.app_name || '沒有填', to: 'app' as Key },
    { k: '應用連結', v: f.app_url || '沒有填', to: 'app' as Key },
    { k: '即時推送', v: (f.wants_push && PUSH[f.wants_push]) || '', to: 'app' as Key },
  ]
})
</script>

<template>
  <WizardDialog
    :open="open"
    :title="title"
    sub="回答只用於本站內部統計，不會提供給其他單位。"
    :steps="steps"
    :current="step"
    :reachable="reachable"
    :busy="busy"
    :finish="finish"
    :hint="hint"
    :error="error"
    @close="close"
    @go="go"
    @next="next"
  >
    <template v-if="cur === 'terms' && terms">
      <h2 tabindex="-1">API 使用規範</h2>
      <p class="wz-sub">看完後勾選同意，再按下一步。</p>
      <div class="terms-wrap" tabindex="0" aria-label="API 使用規範">
        <ApiTerms />
      </div>
      <label class="wz-ck"
        ><input v-model="agreed" type="checkbox" />我同意 API 使用規範<span
          class="req-mark"
          aria-hidden="true"
          >*</span
        ></label
      >
    </template>

    <template v-else-if="cur === 'who'">
      <h2 tabindex="-1">你是誰？會怎麼用？</h2>
      <p class="wz-sub">各選一個最接近的。</p>
      <fieldset class="wz-f">
        <legend class="wz-l">身分類別<span class="req-mark" aria-hidden="true">*</span></legend>
        <div class="wz-chips">
          <button
            v-for="(label, k) in IDENTITIES"
            :key="k"
            type="button"
            class="wz-c"
            :class="{ on: form.identity === k }"
            :aria-pressed="form.identity === k"
            @click="form.identity = k"
          >
            {{ label }}
          </button>
        </div>
      </fieldset>
      <fieldset class="wz-f gap">
        <legend class="wz-l">資料用途<span class="req-mark" aria-hidden="true">*</span></legend>
        <div class="wz-chips">
          <button
            v-for="(label, k) in PURPOSES"
            :key="k"
            type="button"
            class="wz-c"
            :class="{ on: form.purpose === k }"
            :aria-pressed="form.purpose === k"
            @click="form.purpose = k"
          >
            {{ label }}
          </button>
        </div>
      </fieldset>
    </template>

    <template v-else-if="cur === 'topics'">
      <h2 tabindex="-1">關注哪些資料？<span class="req-mark" aria-hidden="true">*</span></h2>
      <p class="wz-sub">選你會用到的主題。</p>
      <div class="wz-chips">
        <button
          v-for="(label, k) in TOPICS"
          :key="k"
          type="button"
          class="wz-c"
          :class="{ on: form.topics.includes(k) }"
          :aria-pressed="form.topics.includes(k)"
          @click="toggle(k)"
        >
          {{ label }}
        </button>
      </div>
      <p class="wz-count">已選 {{ form.topics.length }} 個</p>
    </template>

    <template v-else-if="cur === 'app'">
      <h2 tabindex="-1">你的應用</h2>
      <p class="wz-sub">還沒有應用可以先跳過名稱和連結。</p>
      <div class="wz-row2">
        <label class="wz-f">
          <span class="wz-l">應用或專案名稱<em>選填</em></span>
          <input
            v-model="form.app_name"
            class="wz-in"
            maxlength="50"
            placeholder="例如：空污與氣喘研究"
          />
        </label>
        <label class="wz-f">
          <span class="wz-l">應用或專案連結<em>選填</em></span>
          <input
            v-model="form.app_url"
            class="wz-in"
            type="url"
            maxlength="200"
            placeholder="https://"
          />
        </label>
      </div>
      <fieldset class="wz-f gap">
        <legend class="wz-l">
          希望未來新增 MQTT 即時推送嗎<span class="req-mark" aria-hidden="true">*</span>
        </legend>
        <div class="wz-chips">
          <button
            v-for="k in ['yes', 'maybe', 'no']"
            :key="k"
            type="button"
            class="wz-c"
            :class="{ on: form.wants_push === k }"
            :aria-pressed="form.wants_push === k"
            @click="form.wants_push = k"
          >
            {{ PUSH[k] }}
          </button>
        </div>
        <p class="wz-hint">資料更新時主動通知你的程式。目前還沒有這個功能。</p>
      </fieldset>
    </template>

    <template v-else>
      <h2 tabindex="-1">確認後送出</h2>
      <p class="wz-sub">之後可以在帳號設定修改。</p>
      <dl class="wz-sum">
        <div v-for="r in summary" :key="r.k" class="wz-sum-row">
          <dt>{{ r.k }}</dt>
          <dd>{{ r.v }}</dd>
          <button type="button" class="wz-edit" @click="goKey(r.to)">修改</button>
        </div>
      </dl>
    </template>
  </WizardDialog>
</template>

<style scoped>
.terms-wrap {
  padding: 0.25rem 1rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-muted);
}
.gap {
  margin-top: 1rem;
}
</style>
