<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiError, getComponents } from '../api/client'
import { FEEDBACK_KINDS, createFeedback, type FeedbackKind } from '../api/feedback'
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
const error = ref('')
const busy = ref(false)
const charts = ref<ComponentInfo[]>([])

onMounted(async () => {
  try {
    charts.value = [...(await getComponents())].sort((a, b) =>
      a.name.localeCompare(b.name, 'zh-TW'),
    )
  } catch {
    charts.value = []
  }
})

const ready = computed(
  () =>
    title.value.trim() !== '' &&
    body.value.trim() !== '' &&
    (kind.value === 'want' || component.value !== ''),
)
const loginLink = computed(() => `/login?redirect=${encodeURIComponent(route.fullPath)}`)

async function submit() {
  if (!ready.value || busy.value) return
  busy.value = true
  error.value = ''
  try {
    const id = await createFeedback({
      kind: kind.value,
      title: title.value,
      body: body.value,
      component: component.value,
      anonymous: anonymous.value,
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
  <div class="page">
    <p class="crumb">
      <RouterLink :to="`/feedback/${kind}`"
        ><span class="mi" aria-hidden="true">arrow_back</span>意見交流</RouterLink
      >
    </p>
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">edit_note</span>提出意見</h1>
    </div>

    <p v-if="!auth.loaded" class="card box muted">載入中</p>
    <div v-else-if="!auth.me" class="card box">
      <p>登入後才能提出意見。</p>
      <RouterLink :to="loginLink" class="btn-highlight">登入</RouterLink>
    </div>
    <form v-else class="card box form" @submit.prevent="submit">
      <fieldset class="field">
        <legend>類型</legend>
        <div class="kinds">
          <label v-for="k in FEEDBACK_KINDS" :key="k.value" class="check">
            <input v-model="kind" type="radio" name="kind" :value="k.value" />{{ k.label }}
          </label>
        </div>
      </fieldset>
      <label class="field">
        <span>標題</span>
        <input
          v-model="title"
          class="input"
          maxlength="60"
          required
          :placeholder="kind === 'want' ? '各縣市太陽光電設置容量' : '臺中市停水區數和公告不一樣'"
        />
      </label>
      <label class="field">
        <span>相關圖表<template v-if="kind === 'want'">，可以不選</template></span>
        <select v-model="component" class="input" :required="kind === 'issue'">
          <option value="">{{ kind === 'want' ? '不選' : '選擇圖表' }}</option>
          <option v-for="c in charts" :key="c.slug" :value="c.slug">{{ c.name }}</option>
        </select>
      </label>
      <label class="field">
        <span>說明</span>
        <textarea
          v-model="body"
          class="input"
          rows="6"
          maxlength="1000"
          required
          :placeholder="
            kind === 'want' ? '想用在哪裡，希望多久更新一次' : '哪裡不對，你看到的正確數字是多少'
          "
        ></textarea>
      </label>
      <label class="check"> <input v-model="anonymous" type="checkbox" />不顯示我的名稱 </label>
      <ul class="notes">
        <li>標題和說明會公開。不要寫 Email、電話或其他個人資料。</li>
        <li>每天最多送出 3 則。</li>
        <li>有回覆時會寄信通知你。</li>
      </ul>
      <p v-if="error" class="warn" role="alert">{{ error }}</p>
      <div class="actions">
        <button type="submit" class="btn-highlight" :disabled="!ready || busy">
          {{ busy ? '送出中' : '送出' }}
        </button>
      </div>
    </form>
  </div>
</template>

<style scoped>
.crumb {
  margin: 0 0 0.5rem;
  font-size: var(--font-s);
}
.crumb a {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--text-secondary);
  text-decoration: none;
}
.crumb a:hover {
  color: var(--accent);
}
.crumb .mi {
  font-size: 1rem;
}
.box {
  max-width: 40em;
  padding: var(--font-m);
}
.box p {
  margin: 0 0 0.75rem;
}
.form {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 0;
  border: 0;
  font-size: 0.875rem;
}
.field > span:first-child,
legend {
  color: var(--text-secondary);
}
legend {
  margin-bottom: 4px;
  padding: 0;
}
.kinds {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.25rem;
}
.input {
  padding: 5px 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text-primary);
  font: inherit;
}
textarea.input {
  resize: vertical;
}
.check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 0.875rem;
}
.notes {
  margin: 0;
  padding-left: 1.25rem;
  color: var(--text-secondary);
  font-size: var(--font-s);
  line-height: 1.7;
}
.actions {
  display: flex;
  gap: 0.5rem;
}
.btn-highlight {
  padding: 4px 16px;
}
.btn-highlight:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>
