<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiError, getComponents } from '../api/client'
import {
  FEEDBACK_KINDS,
  createFeedback,
  getFeedbackOptions,
  type FeedbackKind,
  type FeedbackOptions,
} from '../api/feedback'
import type { ComponentInfo } from '../api/types'
import { usePageTitle } from '../composables/usePageTitle'
import { useAuth } from '../stores/auth'

usePageTitle('提出意見')
const route = useRoute()
const router = useRouter()
const auth = useAuth()

const kind = ref<FeedbackKind>(route.query.kind === 'issue' ? 'issue' : 'want')
const title = ref('')
const body = ref('')
const component = ref(String(route.query.component ?? ''))
const anonymous = ref(false)
const dataFields = ref('')
const agency = ref('')
const identity = ref('')
const industry = ref('')
const error = ref('')
const busy = ref(false)
const charts = ref<ComponentInfo[]>([])
const options = ref<FeedbackOptions>({ identities: [], agencies: [], industries: [] })

onMounted(async () => {
  const [c, o] = await Promise.allSettled([getComponents(), getFeedbackOptions()])
  if (c.status === 'fulfilled') {
    charts.value = [...c.value].sort((a, b) => a.name.localeCompare(b.name, 'zh-TW'))
  }
  if (o.status === 'fulfilled') options.value = o.value
})

const want = computed(() => kind.value === 'want')
const loginLink = computed(() => `/login?redirect=${encodeURIComponent(route.fullPath)}`)

async function submit() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    const id = await createFeedback({
      kind: kind.value,
      title: title.value,
      body: body.value,
      component: component.value,
      anonymous: anonymous.value,
      dataset_name: '',
      data_fields: want.value ? dataFields.value : '',
      suggested_agency: want.value ? agency.value : '',
      identity: want.value ? identity.value : '',
      industry: want.value ? industry.value : '',
    })
    await router.push(`/feedback/${id}`)
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '送出失敗，請稍後再試。'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="page new">
    <nav class="crumbs" aria-label="位置">
      <RouterLink to="/feedback/want">意見交流</RouterLink>
      <span class="mi" aria-hidden="true">chevron_right</span>
      <span>提出意見</span>
    </nav>
    <div class="page-title">
      <h1>提出意見</h1>
    </div>

    <p v-if="!auth.loaded" class="card box muted">載入中</p>
    <div v-else-if="!auth.me" class="card box">
      <p>登入後才能提出意見。</p>
      <RouterLink :to="loginLink" class="btn-highlight">登入</RouterLink>
    </div>
    <form v-else class="card box form" @submit.prevent="submit">
      <fieldset class="row">
        <legend class="label">類型<span class="req-mark" aria-hidden="true">*</span></legend>
        <div class="kinds">
          <label v-for="k in FEEDBACK_KINDS" :key="k.value" class="check">
            <input v-model="kind" type="radio" name="kind" :value="k.value" />{{ k.label }}
          </label>
        </div>
      </fieldset>
      <div class="row">
        <label for="fb-title" class="label"
          >標題<span class="req-mark" aria-hidden="true">*</span></label
        >
        <input
          id="fb-title"
          v-model="title"
          class="input"
          maxlength="60"
          required
          :placeholder="want ? '例如：各縣市太陽光電設置容量' : '例如：臺中市停水區數和公告不一樣'"
        />
      </div>
      <div v-if="want" class="row">
        <label for="fb-fields" class="label">建議開放的欄位<span class="opt">選填</span></label>
        <div>
          <textarea
            id="fb-fields"
            v-model="dataFields"
            class="input"
            rows="3"
            maxlength="500"
            aria-describedby="fb-fields-hint"
            placeholder="例如：縣市、月份、屋頂型容量、地面型容量"
          ></textarea>
          <p id="fb-fields-hint" class="hint">不確定可以不填。</p>
        </div>
      </div>
      <div v-else class="row">
        <label for="fb-chart" class="label"
          >相關圖表<span class="req-mark" aria-hidden="true">*</span></label
        >
        <select id="fb-chart" v-model="component" class="input" required>
          <option value="">請選擇</option>
          <option v-for="c in charts" :key="c.slug" :value="c.slug">{{ c.name }}</option>
        </select>
      </div>
      <div class="row">
        <label for="fb-body" class="label"
          >{{ want ? '建議原因' : '說明' }}<span class="req-mark" aria-hidden="true">*</span></label
        >
        <textarea
          id="fb-body"
          v-model="body"
          class="input"
          rows="6"
          maxlength="1000"
          required
          :placeholder="
            want ? '例如：想做找充電樁的地圖，希望每月更新' : '例如：公告只有 1 區，圖表顯示 3 區'
          "
        ></textarea>
      </div>
      <template v-if="want">
        <div class="row">
          <label for="fb-agency" class="label">建議轉交機關<span class="opt">選填</span></label>
          <select id="fb-agency" v-model="agency" class="input narrow">
            <option value="">不選</option>
            <option v-for="a in options.agencies" :key="a" :value="a">{{ a }}</option>
          </select>
        </div>
        <div class="row">
          <label for="fb-identity" class="label"
            >身分別<span class="req-mark" aria-hidden="true">*</span></label
          >
          <select id="fb-identity" v-model="identity" class="input narrow" required>
            <option value="">請選擇</option>
            <option v-for="a in options.identities" :key="a" :value="a">{{ a }}</option>
          </select>
        </div>
        <div class="row">
          <label for="fb-industry" class="label"
            >產業領域<span class="req-mark" aria-hidden="true">*</span></label
          >
          <select id="fb-industry" v-model="industry" class="input narrow" required>
            <option value="">請選擇</option>
            <option v-for="a in options.industries" :key="a" :value="a">{{ a }}</option>
          </select>
        </div>
        <div class="row">
          <label for="fb-chart" class="label">相關圖表<span class="opt">選填</span></label>
          <select id="fb-chart" v-model="component" class="input narrow">
            <option value="">不選</option>
            <option v-for="c in charts" :key="c.slug" :value="c.slug">{{ c.name }}</option>
          </select>
        </div>
      </template>
      <div class="row">
        <span class="label">名稱</span>
        <label class="check"> <input v-model="anonymous" type="checkbox" />不顯示我的名稱 </label>
      </div>
      <div class="row">
        <span class="label"></span>
        <div>
          <ul class="notes">
            <li>填寫的內容都會公開。不要寫 Email、電話或其他個人資料。</li>
            <li>送出後不能修改。</li>
            <li>每天最多送出 3 則。</li>
            <li>有回覆時會寄信通知你。</li>
          </ul>
          <p class="warn" :class="{ empty: !error }" role="alert">{{ error }}</p>
          <div class="actions">
            <button type="submit" class="btn-highlight" :disabled="busy">
              {{ busy ? '送出中' : '送出' }}
            </button>
            <RouterLink :to="`/feedback/${kind}`" class="btn-plain">取消</RouterLink>
          </div>
        </div>
      </div>
    </form>
  </div>
</template>

<style scoped>
.new {
  max-width: 48em;
  margin-inline: auto;
}
.crumbs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  margin: 0 0 0.75rem;
  color: var(--text-muted);
  font-size: 0.875rem;
}
.crumbs a {
  padding: 2px 0;
  color: var(--text-secondary);
}
.crumbs a:hover {
  color: var(--accent);
}
.crumbs .mi {
  font-size: 1rem;
}
.box {
  margin-top: 1.25rem;
  padding: 1.5rem;
}
.box > p {
  margin: 0 0 0.75rem;
}
.form {
  display: flex;
  flex-direction: column;
  gap: 1.1rem;
}
.row {
  display: grid;
  grid-template-columns: 8.5em minmax(0, 1fr);
  align-items: start;
  gap: 1rem;
  margin: 0;
  padding: 0;
  border: 0;
}
.label {
  float: left;
  padding: 0.45rem 0 0;
  font-weight: 500;
}
.opt {
  display: block;
  color: var(--text-secondary);
  font-size: var(--font-s);
  font-weight: 400;
}
.kinds {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.5rem;
  padding-top: 0.45rem;
}
.input {
  width: 100%;
  padding: 0.45rem 0.7rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text-primary);
  font: inherit;
}
.input.narrow {
  max-width: 20em;
}
.input::placeholder {
  color: var(--text-muted);
}
.input:focus {
  border-color: var(--accent);
  outline: 2px solid var(--accent-soft);
}
textarea.input {
  display: block;
  resize: vertical;
  line-height: 1.7;
}
.hint {
  margin: 0.3rem 0 0;
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding-top: 0.45rem;
}
.kinds .check {
  padding-top: 0;
}
.notes {
  margin: 0 0 1rem;
  padding-left: 1.25rem;
  color: var(--text-secondary);
  font-size: var(--font-s);
  line-height: 1.7;
}
.warn.empty {
  margin: 0;
  padding: 0;
  border: 0;
}
.actions {
  display: flex;
  gap: 0.5rem;
}
.btn-highlight {
  padding: 0.4rem 1.4rem;
}
.btn-highlight:disabled {
  opacity: 0.5;
  cursor: default;
}
.btn-plain {
  display: inline-flex;
  align-items: center;
  padding: 0.4rem 1.2rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  color: var(--text-primary);
  text-decoration: none;
}
.btn-plain:hover {
  background: var(--surface-muted);
}
@media (max-width: 40em) {
  .box {
    padding: 1rem;
  }
  .row {
    grid-template-columns: minmax(0, 1fr);
    gap: 0.35rem;
  }
  .label {
    padding: 0;
  }
  .opt {
    display: inline;
    margin-left: 0.5em;
  }
  .row > .label:empty {
    display: none;
  }
}
</style>
