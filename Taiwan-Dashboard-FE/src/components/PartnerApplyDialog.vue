<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import WizardDialog from './wizard/WizardDialog.vue'
import { ask } from '../lib/ask'
import { ApiError } from '../api/client'
import {
  applyPartner,
  updateApplication,
  type ApplicationInput,
  type PartnerApplication,
} from '../api/partners'
import { BADGE_KINDS, ORG_TYPES, PERIODS, badgeLabel } from '../lib/partners'

const props = defineProps<{ open: boolean; application: PartnerApplication | null }>()
const emit = defineEmits<{ close: []; saved: [string] }>()

const DRAFT_KEY = 'dtw.partner-draft'

function blank(): ApplicationInput {
  return {
    org_type: 'company',
    name: '',
    url: 'https://',
    intro: '',
    contact_name: '',
    contact_title: '',
    contact_phone: '',
    kind: 'ops',
    description: '',
    wants: '',
    period: 'long',
    start_month: '',
    badge_url: '',
    listed: true,
  }
}

const STEPS = [
  { title: '關於你們', sub: '身分、名稱、網站' },
  { title: '聯絡人', sub: '審核時聯絡誰' },
  { title: '合作方式', sub: '可以提供什麼' },
  { title: '時程與徽章', sub: '可以跳過' },
  { title: '確認送出', sub: '閱讀徽章規範' },
]

const step = ref(0)
const form = ref<ApplicationInput>(blank())
const agreed = ref(false)
const busy = ref(false)
const error = ref('')
const hint = ref('')
const initial = ref('')

const isNew = computed(() => !props.application)

watch(
  () => props.open,
  (open) => {
    if (!open) return
    const a = props.application
    step.value = 0
    error.value = ''
    hint.value = ''
    if (a) {
      form.value = {
        org_type: a.org_type,
        name: a.name,
        url: a.url,
        intro: a.intro,
        contact_name: a.contact_name,
        contact_title: a.contact_title,
        contact_phone: a.contact_phone,
        kind: a.kind,
        description: a.description,
        wants: a.wants,
        period: a.period,
        start_month: a.start_month,
        badge_url: a.badge_url,
        listed: a.listed,
      }
      agreed.value = true
    } else {
      form.value = { ...blank(), ...readDraft() }
      agreed.value = false
    }
    initial.value = JSON.stringify(form.value)
  },
  { immediate: true },
)

function readDraft(): Partial<ApplicationInput> {
  try {
    return JSON.parse(localStorage.getItem(DRAFT_KEY) ?? '{}') as Partial<ApplicationInput>
  } catch {
    return {}
  }
}
watch(
  form,
  () => {
    if (!props.open || !isNew.value) return
    try {
      localStorage.setItem(DRAFT_KEY, JSON.stringify(form.value))
    } catch {
      /* ignore */
    }
  },
  { deep: true },
)

const urlOk = (u: string) => /^https?:\/\/[^\s/]+\.[^\s]+$/.test(u.trim())

function problem(i: number): string {
  const f = form.value
  if (i === 0) {
    if (!f.name.trim()) return '請填寫名稱'
    if (!urlOk(f.url)) return '請填寫網站網址'
    if (!f.intro.trim()) return '請填寫介紹'
  }
  if (i === 1 && !f.contact_name.trim()) return '請填寫聯絡人姓名'
  if (i === 2 && !f.description.trim()) return '請填寫可以提供的內容'
  if (i === 3 && f.badge_url.trim() && !urlOk(f.badge_url)) return '徽章網址格式不對'
  if (i === 4 && !agreed.value) return '請勾選我已閱讀徽章使用規範'
  return ''
}
const reachable = computed(() => {
  let i = 0
  while (i < STEPS.length - 1 && !problem(i)) i++
  return i
})

function go(i: number) {
  hint.value = ''
  step.value = i
}
function next() {
  const p = problem(step.value)
  if (p) {
    hint.value = p
    return
  }
  if (step.value < STEPS.length - 1) go(step.value + 1)
  else void submit()
}

async function submit() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    const input = { ...form.value, agreed: agreed.value }
    if (props.application) {
      await updateApplication(props.application.id, input)
      initial.value = JSON.stringify(form.value)
      emit('saved', '已重新送出申請。')
    } else {
      await applyPartner(input)
      try {
        localStorage.removeItem(DRAFT_KEY)
      } catch {
        /* ignore */
      }
      emit('saved', '已送出申請。')
    }
    emit('close')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '送出失敗，請稍後再試。'
  } finally {
    busy.value = false
  }
}

async function close() {
  if (busy.value) return
  if (!isNew.value && JSON.stringify(form.value) !== initial.value) {
    const ok = await ask({
      title: '放棄修改？',
      message: '這次修改的內容不會儲存。',
      confirm: '放棄',
      danger: true,
    })
    if (!ok) return
  }
  emit('close')
}

const label = <T extends { value: string; label: string }>(list: T[], v: string) =>
  list.find((x) => x.value === v)?.label ?? v

const summary = computed(() => {
  const f = form.value
  const contact = [f.contact_name, f.contact_title, f.contact_phone].filter(Boolean).join('・')
  const when = [label(PERIODS, f.period), f.start_month && `${f.start_month} 開始`]
    .filter(Boolean)
    .join('・')
  return [
    { k: '身分', v: label(ORG_TYPES, f.org_type), to: 0 },
    { k: '名稱', v: f.name, to: 0 },
    { k: '網站', v: f.url, to: 0 },
    { k: '聯絡人', v: contact, to: 1 },
    { k: '合作類別', v: badgeLabel(f.kind), to: 2 },
    { k: '提供內容', v: f.description, to: 2 },
    { k: '想要的回饋', v: f.wants || '沒有填', to: 2 },
    { k: '期間', v: when, to: 3 },
    { k: '徽章網址', v: f.badge_url || '沒有填', to: 3 },
  ]
})
</script>

<template>
  <WizardDialog
    :open="open"
    :title="isNew ? '申請成為合作夥伴' : '修改申請'"
    sub="送出後我們會寄信跟你聯絡。"
    :steps="STEPS"
    :current="step"
    :reachable="reachable"
    :busy="busy"
    :finish="isNew ? '送出申請' : '重新送出'"
    :foot="isNew ? '草稿會自動儲存' : ''"
    :hint="hint"
    :error="error"
    @close="close"
    @go="go"
    @next="next"
  >
    <template v-if="step === 0">
      <h2 tabindex="-1">關於你們</h2>
      <p class="wz-sub">通過後會顯示在合作夥伴頁。</p>
      <fieldset class="wz-f">
        <legend class="wz-l">身分<span class="req-mark" aria-hidden="true">*</span></legend>
        <div class="wz-chips">
          <button
            v-for="o in ORG_TYPES"
            :key="o.value"
            type="button"
            class="wz-c"
            :class="{ on: form.org_type === o.value }"
            :aria-pressed="form.org_type === o.value"
            @click="form.org_type = o.value"
          >
            {{ o.label }}
          </button>
        </div>
      </fieldset>
      <div class="wz-row2">
        <label class="wz-f">
          <span class="wz-l">名稱<span class="req-mark" aria-hidden="true">*</span></span>
          <input v-model="form.name" class="wz-in" maxlength="60" />
        </label>
        <label class="wz-f">
          <span class="wz-l">網站<span class="req-mark" aria-hidden="true">*</span></span>
          <input v-model="form.url" class="wz-in" type="url" maxlength="200" />
        </label>
      </div>
      <label class="wz-f">
        <span class="wz-l">介紹<span class="req-mark" aria-hidden="true">*</span></span>
        <input v-model="form.intro" class="wz-in" maxlength="300" placeholder="一兩句話就好" />
        <span class="wz-hint"
          ><span></span><span>{{ form.intro.length }} / 300</span></span
        >
      </label>
    </template>

    <template v-else-if="step === 1">
      <h2 tabindex="-1">聯絡人</h2>
      <p class="wz-sub">通知會寄到你登入帳號的 Email。</p>
      <label class="wz-f">
        <span class="wz-l">姓名<span class="req-mark" aria-hidden="true">*</span></span>
        <input v-model="form.contact_name" class="wz-in" maxlength="60" autocomplete="name" />
      </label>
      <div class="wz-row2">
        <label class="wz-f">
          <span class="wz-l">職稱<em>選填</em></span>
          <input
            v-model="form.contact_title"
            class="wz-in"
            maxlength="60"
            autocomplete="organization-title"
          />
        </label>
        <label class="wz-f">
          <span class="wz-l">電話<em>選填</em></span>
          <input
            v-model="form.contact_phone"
            class="wz-in"
            type="tel"
            maxlength="30"
            autocomplete="tel"
          />
        </label>
      </div>
    </template>

    <template v-else-if="step === 2">
      <h2 tabindex="-1">想怎麼合作？<span class="req-mark" aria-hidden="true">*</span></h2>
      <p class="wz-sub">選一個最接近的。</p>
      <div class="wz-cards compact" role="radiogroup" aria-label="合作類別">
        <button
          v-for="k in BADGE_KINDS"
          :key="k.kind"
          type="button"
          role="radio"
          class="wz-card"
          :class="{ on: form.kind === k.kind }"
          :aria-checked="form.kind === k.kind"
          @click="form.kind = k.kind"
        >
          <span class="dot" :style="{ background: k.color }" aria-hidden="true"></span>
          <span class="wz-card-text"
            ><b>{{ k.label }}</b
            ><span>{{ k.short }}</span></span
          >
          <span class="wz-rd" aria-hidden="true"></span>
        </button>
      </div>
      <label class="wz-f gap">
        <span class="wz-l"
          ><span>可以提供的內容<span class="req-mark" aria-hidden="true">*</span></span
          ><span>{{ form.description.length }} / 1000</span></span
        >
        <textarea
          v-model="form.description"
          class="wz-in"
          rows="3"
          maxlength="1000"
          placeholder="例如哪些資料、多少雲端額度"
        ></textarea>
      </label>
      <label class="wz-f">
        <span class="wz-l"
          ><span>想要的回饋<em>選填</em></span
          ><span>{{ form.wants.length }} / 1000</span></span
        >
        <textarea v-model="form.wants" class="wz-in" rows="2" maxlength="1000"></textarea>
      </label>
    </template>

    <template v-else-if="step === 3">
      <h2 tabindex="-1">時程與徽章</h2>
      <p class="wz-sub">還沒決定可以先跳過。</p>
      <fieldset class="wz-f">
        <legend class="wz-l">合作期間<span class="req-mark" aria-hidden="true">*</span></legend>
        <div class="wz-chips">
          <button
            v-for="pe in PERIODS"
            :key="pe.value"
            type="button"
            class="wz-c"
            :class="{ on: form.period === pe.value }"
            :aria-pressed="form.period === pe.value"
            @click="form.period = pe.value"
          >
            {{ pe.label }}
          </button>
        </div>
      </fieldset>
      <div class="wz-row2">
        <label class="wz-f">
          <span class="wz-l">預計開始<em>選填</em></span>
          <input v-model="form.start_month" class="wz-in" type="month" />
        </label>
        <label class="wz-f">
          <span class="wz-l">會放徽章的網址<em>選填</em></span>
          <input
            v-model="form.badge_url"
            class="wz-in"
            type="url"
            maxlength="200"
            placeholder="https://"
          />
        </label>
      </div>
    </template>

    <template v-else>
      <h2 tabindex="-1">確認後送出</h2>
      <p class="wz-sub">送出後我們會寄信跟你聯絡。</p>
      <dl class="wz-sum">
        <div v-for="r in summary" :key="r.k" class="wz-sum-row">
          <dt>{{ r.k }}</dt>
          <dd>{{ r.v }}</dd>
          <button type="button" class="wz-edit" @click="go(r.to)">修改</button>
        </div>
      </dl>
      <label class="wz-ck"
        ><input v-model="form.listed" type="checkbox" />通過後列在本站的合作夥伴頁</label
      >
      <label class="wz-ck"
        ><input v-model="agreed" type="checkbox" />我已閱讀<RouterLink
          to="/partners/badge"
          target="_blank"
          >徽章使用規範</RouterLink
        ><span class="req-mark" aria-hidden="true">*</span></label
      >
    </template>
  </WizardDialog>
</template>

<style scoped>
.dot {
  flex: none;
  width: 0.75rem;
  height: 0.75rem;
  margin: 0 0.25rem;
  border-radius: 50%;
}
.gap {
  margin-top: 1rem;
}
</style>
