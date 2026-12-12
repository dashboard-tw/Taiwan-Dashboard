<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import WizardDialog, { type WizardStep } from './wizard/WizardDialog.vue'
import { ask } from '../lib/ask'
import { track } from '../lib/track'
import { ApiError } from '../api/client'
import {
  APP_CATEGORIES,
  MAX_APP_IMAGE_BYTES,
  appImageUrl,
  categoryLabel,
  createApp,
  updateApp,
  uploadAppImage,
  type AppFields,
  type MyApp,
} from '../api/apps'
import { TOPICS } from '../lib/apiSurvey'

const props = defineProps<{ open: boolean; app: MyApp | null; apps: MyApp[] }>()
const emit = defineEmits<{ close: []; saved: [MyApp[]] }>()

const DRAFT_KEY = 'dtw.app-draft'

const blank = (): AppFields => ({
  category: 'web',
  name: '',
  description: '',
  web_url: '',
  ios_url: '',
  android_url: '',
  topics: [],
  show_author: true,
})

type Key = 'cat' | 'basic' | 'img' | 'topics' | 'confirm'
const ALL: Record<Key, WizardStep> = {
  cat: { title: '類別', sub: '應用的種類' },
  basic: { title: '基本資料', sub: '名稱、連結、介紹' },
  img: { title: '圖片', sub: '可以跳過' },
  topics: { title: '用到的資料', sub: '可以複選' },
  confirm: { title: '確認送出', sub: '同意規定' },
}

const step = ref(0)
const appId = ref(0)
const form = ref<AppFields>(blank())
const picked = ref(false)
const agreed = ref(false)
const file = ref<File | null>(null)
const preview = ref<string | null>(null)
const shotFile = ref<File | null>(null)
const shotPreview = ref<string | null>(null)
const busy = ref(false)
const error = ref('')
const hint = ref('')
const dragging = ref<'' | 'logo' | 'shot'>('')
const initial = ref('')

const isNew = computed(() => !props.app)
const keys = computed<Key[]>(() =>
  isNew.value
    ? ['cat', 'basic', 'img', 'topics', 'confirm']
    : ['basic', 'img', 'topics', 'confirm'],
)
const steps = computed(() => keys.value.map((k) => ALL[k]))
const cur = computed(() => keys.value[step.value]!)
const last = computed(() => keys.value.length - 1)

function readDraft(): { form: AppFields; picked: boolean } | null {
  try {
    const raw = localStorage.getItem(DRAFT_KEY)
    if (!raw) return null
    const d = JSON.parse(raw) as { form?: Partial<AppFields>; picked?: boolean }
    return { form: { ...blank(), ...d.form }, picked: !!d.picked }
  } catch {
    return null
  }
}
function clearDraft() {
  try {
    localStorage.removeItem(DRAFT_KEY)
  } catch {
    /* ignore */
  }
}

watch(
  () => props.open,
  (open) => {
    if (!open) return
    const a = props.app
    step.value = 0
    appId.value = a?.id ?? 0
    error.value = ''
    hint.value = ''
    agreed.value = false
    setFile(null)
    setShot(null)
    if (a) {
      form.value = {
        category: a.category,
        name: a.name,
        description: a.description,
        web_url: a.web_url,
        ios_url: a.ios_url,
        android_url: a.android_url,
        topics: [...a.topics],
        show_author: a.show_author,
      }
      picked.value = true
      preview.value = appImageUrl(a.image)
      shotPreview.value = appImageUrl(a.screenshot)
    } else {
      const d = readDraft()
      form.value = d?.form ?? blank()
      picked.value = d?.picked ?? false
    }
    initial.value = JSON.stringify(form.value)
  },
  { immediate: true },
)

watch(
  [form, picked],
  () => {
    if (!props.open || !isNew.value || appId.value) return
    try {
      localStorage.setItem(DRAFT_KEY, JSON.stringify({ form: form.value, picked: picked.value }))
    } catch {
      /* ignore */
    }
  },
  { deep: true },
)

function setFile(f: File | null) {
  if (preview.value?.startsWith('blob:')) URL.revokeObjectURL(preview.value)
  file.value = f
  preview.value = f ? URL.createObjectURL(f) : null
}
function setShot(f: File | null) {
  if (shotPreview.value?.startsWith('blob:')) URL.revokeObjectURL(shotPreview.value)
  shotFile.value = f
  shotPreview.value = f ? URL.createObjectURL(f) : null
}
function accept(f: File | null, which: 'logo' | 'shot') {
  error.value = ''
  if (!f) return
  if (f.size > MAX_APP_IMAGE_BYTES) {
    error.value = '圖片最大 2 MB'
    return
  }
  if (!['image/png', 'image/jpeg', 'image/webp'].includes(f.type)) {
    error.value = '只能上傳 PNG、JPEG 或 WebP 圖片'
    return
  }
  if (which === 'shot') setShot(f)
  else setFile(f)
}
function pick(e: Event, which: 'logo' | 'shot') {
  const input = e.target as HTMLInputElement
  accept(input.files?.[0] ?? null, which)
  input.value = ''
}
function drop(e: DragEvent, which: 'logo' | 'shot') {
  dragging.value = ''
  accept(e.dataTransfer?.files?.[0] ?? null, which)
}

const FIELDS = {
  app: { name: 'App 名稱', desc: 'App 介紹', descHint: '這個 App 可以做什麼', image: 'App 圖示' },
  web: { name: '網站名稱', desc: '網站介紹', descHint: '這個網站可以做什麼', image: '網站 Logo' },
  innovation: {
    name: '作品名稱',
    desc: '作品介紹',
    descHint: '這個作品的內容',
    image: '作品 Logo',
  },
} as const
const fields = computed(() => FIELDS[form.value.category])
const linkLabel = computed(() => (form.value.category === 'web' ? '網站網址' : '作品連結'))

function choose(c: AppFields['category']) {
  form.value.category = c
  picked.value = true
}
function toggle(t: string) {
  const list = form.value.topics
  form.value.topics = list.includes(t) ? list.filter((x) => x !== t) : [...list, t]
}

const linkOk = computed(() => {
  const f = form.value
  return f.category === 'app' ? !!(f.ios_url.trim() || f.android_url.trim()) : !!f.web_url.trim()
})
function problem(k: Key): string {
  const f = form.value
  if (k === 'cat' && !picked.value) return '請選一個類別'
  if (k === 'basic') {
    if (!f.name.trim()) return `請填寫${fields.value.name}`
    if (!linkOk.value)
      return f.category === 'app' ? '請至少填一個下載連結' : `請填寫${linkLabel.value}`
    if (!f.description.trim()) return `請填寫${fields.value.desc}`
  }
  if (k === 'topics' && !f.topics.length) return '請至少選一個'
  if (k === 'confirm' && !agreed.value) return '請勾選我同意以上規定'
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
  else void submit()
}

async function submit() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  const payload = { ...form.value }
  if (payload.category !== 'app') {
    payload.ios_url = ''
    payload.android_url = ''
  }
  try {
    let list: MyApp[]
    let id = appId.value
    if (id) {
      list = await updateApp(id, payload)
    } else {
      const before = new Set(props.apps.map((a) => a.id))
      list = await createApp(payload)
      track('showcase_submit')
      id = list.find((a) => !before.has(a.id))?.id ?? 0
      appId.value = id
      clearDraft()
    }
    emit('saved', list)
    const uploads: [File | null, 'image' | 'screenshot'][] = [
      [file.value, 'image'],
      [payload.category === 'web' ? shotFile.value : null, 'screenshot'],
    ]
    for (const [f, kind] of uploads) {
      if (!f || !id) continue
      try {
        emit('saved', await uploadAppImage(id, f, kind))
        if (kind === 'image') file.value = null
        else shotFile.value = null
      } catch (e) {
        const what = kind === 'image' ? 'Logo' : '截圖'
        error.value = `${what}上傳失敗：${e instanceof ApiError ? e.message : '請再試一次'}`
        return
      }
    }
    initial.value = JSON.stringify(form.value)
    emit('close')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '送出失敗，請再試一次'
  } finally {
    busy.value = false
  }
}

async function close() {
  if (busy.value) return
  const dirty = JSON.stringify(form.value) !== initial.value || !!file.value || !!shotFile.value
  if (dirty && (!isNew.value || appId.value)) {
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

const summary = computed(() => {
  const f = form.value
  const rows: { k: string; v: string; to: Key | null }[] = [
    { k: '類別', v: categoryLabel(f.category), to: isNew.value ? 'cat' : null },
    { k: '名稱', v: f.name, to: 'basic' },
  ]
  if (f.category === 'app') {
    if (f.ios_url) rows.push({ k: 'App Store', v: f.ios_url, to: 'basic' })
    if (f.android_url) rows.push({ k: 'Google Play', v: f.android_url, to: 'basic' })
  } else rows.push({ k: '連結', v: f.web_url, to: 'basic' })
  rows.push({ k: '圖片', v: preview.value || shotPreview.value ? '已加上' : '沒有', to: 'img' })
  rows.push({ k: '資料', v: f.topics.map((t) => TOPICS[t] ?? t).join('、'), to: 'topics' })
  return rows
})
</script>

<template>
  <WizardDialog
    :open="open"
    :title="isNew ? '申請應用活化' : '修改應用'"
    sub="審核通過後上架，額度自動提高。"
    :steps="steps"
    :current="step"
    :reachable="reachable"
    :busy="busy"
    :finish="isNew ? '送出審核' : '送出修改'"
    :foot="isNew ? '草稿會自動儲存' : ''"
    :hint="hint"
    :error="error"
    @close="close"
    @go="go"
    @next="next"
  >
    <template v-if="cur === 'cat'">
      <h2 tabindex="-1">這是哪一種應用？<span class="req-mark" aria-hidden="true">*</span></h2>
      <p class="wz-sub">選一個最接近的。</p>
      <div class="wz-cards" role="radiogroup" aria-label="類別">
        <button
          v-for="c in APP_CATEGORIES"
          :key="c.value"
          type="button"
          role="radio"
          class="wz-card"
          :class="{ on: picked && form.category === c.value }"
          :aria-checked="picked && form.category === c.value"
          @click="choose(c.value)"
        >
          <span class="wz-ico"
            ><span class="mi" aria-hidden="true">{{ c.icon }}</span></span
          >
          <span class="wz-card-text"
            ><b>{{ c.label }}</b
            ><span>{{ c.hint }}</span></span
          >
          <span class="wz-rd" aria-hidden="true"></span>
        </button>
      </div>
    </template>

    <template v-else-if="cur === 'basic'">
      <h2 tabindex="-1">基本資料</h2>
      <p class="wz-sub">
        {{ isNew ? '這些內容會顯示在應用活化頁面。' : `類別：${categoryLabel(form.category)}` }}
      </p>
      <label class="wz-f">
        <span class="wz-l"
          >{{ fields.name }}<span class="req-mark" aria-hidden="true">*</span></span
        >
        <input v-model="form.name" class="wz-in" maxlength="40" />
      </label>
      <template v-if="form.category === 'app'">
        <label class="wz-f">
          <span class="wz-l">App Store 連結<span class="req-mark" aria-hidden="true">*</span></span>
          <input
            v-model="form.ios_url"
            class="wz-in"
            type="url"
            placeholder="https://apps.apple.com/…"
          />
        </label>
        <label class="wz-f">
          <span class="wz-l"
            >Google Play 連結<span class="req-mark" aria-hidden="true">*</span></span
          >
          <input
            v-model="form.android_url"
            class="wz-in"
            type="url"
            placeholder="https://play.google.com/…"
          />
          <span class="wz-hint">兩個連結至少填一個</span>
        </label>
        <label class="wz-f">
          <span class="wz-l">官方網站<em>選填</em></span>
          <input v-model="form.web_url" class="wz-in" type="url" placeholder="https://" />
        </label>
      </template>
      <label v-else class="wz-f">
        <span class="wz-l">{{ linkLabel }}<span class="req-mark" aria-hidden="true">*</span></span>
        <input v-model="form.web_url" class="wz-in" type="url" placeholder="https://" />
        <span v-if="form.category === 'innovation'" class="wz-hint"
          >報告、文章、影片或 GitHub 都可以</span
        >
      </label>
      <label class="wz-f">
        <span class="wz-l"
          >{{ fields.desc }}<span class="req-mark" aria-hidden="true">*</span></span
        >
        <textarea
          v-model="form.description"
          class="wz-in"
          rows="3"
          maxlength="200"
          :placeholder="fields.descHint"
        ></textarea>
        <span class="wz-hint"
          ><span>一兩句話就好</span><span>{{ form.description.length }} / 200</span></span
        >
      </label>
    </template>

    <template v-else-if="cur === 'img'">
      <h2 tabindex="-1">加上圖片</h2>
      <p class="wz-sub">有圖片比較容易被看到，也可以之後再補。</p>
      <div class="up" :class="{ single: form.category !== 'web' }">
        <label
          class="drop"
          :class="{ over: dragging === 'logo' }"
          @dragover.prevent="dragging = 'logo'"
          @dragleave="dragging = ''"
          @drop.prevent="drop($event, 'logo')"
        >
          <img v-if="preview" :src="preview" alt="" class="pv" />
          <span v-else class="ico"><span class="mi" aria-hidden="true">image</span></span>
          <b>{{ fields.image }}</b>
          <span>{{ preview ? '點一下更換' : '正方形' }}</span>
          <input
            type="file"
            accept="image/png,image/jpeg,image/webp"
            :aria-label="fields.image"
            @change="pick($event, 'logo')"
          />
        </label>
        <label
          v-if="form.category === 'web'"
          class="drop"
          :class="{ over: dragging === 'shot' }"
          @dragover.prevent="dragging = 'shot'"
          @dragleave="dragging = ''"
          @drop.prevent="drop($event, 'shot')"
        >
          <img v-if="shotPreview" :src="shotPreview" alt="" class="pv wide" />
          <span v-else class="ico"><span class="mi" aria-hidden="true">upload</span></span>
          <b>網站截圖</b>
          <span>{{ shotPreview ? '點一下更換' : '拖曳圖片到這裡，或點一下選擇' }}</span>
          <input
            type="file"
            accept="image/png,image/jpeg,image/webp"
            aria-label="網站截圖"
            @change="pick($event, 'shot')"
          />
        </label>
      </div>
      <p class="wz-hint">PNG、JPEG 或 WebP，2 MB 以內</p>
    </template>

    <template v-else-if="cur === 'topics'">
      <h2 tabindex="-1">用到哪些資料？<span class="req-mark" aria-hidden="true">*</span></h2>
      <p class="wz-sub">選你的應用有用到的主題。</p>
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

    <template v-else>
      <h2 tabindex="-1">確認後送出</h2>
      <p class="wz-sub">送出後會開始審核，結果會顯示在我的應用。</p>
      <dl class="wz-sum">
        <div v-for="r in summary" :key="r.k" class="wz-sum-row">
          <dt>{{ r.k }}</dt>
          <dd>{{ r.v }}</dd>
          <button v-if="r.to" type="button" class="wz-edit" @click="goKey(r.to)">修改</button>
          <span v-else></span>
        </div>
      </dl>
      <ul class="wz-rules">
        <li>有使用本站 API，而且可以正常使用。</li>
        <li>沒有廣告或違法內容，不冒用政府名義。</li>
        <li>無法使用或違反規定時會下架。</li>
      </ul>
      <label class="wz-ck"><input v-model="form.show_author" type="checkbox" />顯示我的名稱</label>
      <label class="wz-ck"
        ><input v-model="agreed" type="checkbox" />我同意以上規定<span
          class="req-mark"
          aria-hidden="true"
          >*</span
        ></label
      >
    </template>
  </WizardDialog>
</template>

<style scoped>
.up {
  display: grid;
  grid-template-columns: 9rem minmax(0, 1fr);
  gap: 0.75rem;
}
.up.single {
  grid-template-columns: 11rem;
}
.drop {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.35rem;
  min-height: 9rem;
  padding: 1rem 0.75rem;
  border: 1.5px dashed var(--border);
  border-radius: 14px;
  color: var(--text-secondary);
  font-size: 0.75rem;
  text-align: center;
  cursor: pointer;
  transition:
    border-color 0.2s,
    background 0.2s;
}
.drop:hover,
.drop.over {
  border-color: #5a9cf8;
  background: color-mix(in srgb, #5a9cf8 6%, transparent);
}
.drop:has(input:focus-visible) {
  outline: 2px solid var(--focus);
}
.drop b {
  color: var(--text-primary);
  font-size: 0.85rem;
}
.drop .ico {
  display: grid;
  place-items: center;
  width: 2.1rem;
  height: 2.1rem;
  border-radius: 10px;
  background: var(--surface-muted);
}
.drop .ico .mi {
  font-size: 1.15rem;
}
.drop input {
  position: absolute;
  inset: 0;
  opacity: 0;
  cursor: pointer;
}
.pv {
  width: 3.5rem;
  height: 3.5rem;
  border-radius: 10px;
  object-fit: contain;
  background: var(--surface-muted);
}
.pv.wide {
  width: 8rem;
  height: 4.5rem;
}
@media (max-width: 40em) {
  .up {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
