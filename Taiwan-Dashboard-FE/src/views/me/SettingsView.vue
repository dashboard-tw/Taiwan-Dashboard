<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ask, askText } from '../../lib/ask'
import { openAuthPopup, waitForAuthPopup } from '../../lib/authPopup'
import { computed, nextTick, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiError } from '../../api/client'
import { getProviders, type Provider } from '../../api/auth'
import {
  deleteAccount,
  getAccount,
  renameAccount,
  saveApiSurvey,
  startLinkProvider,
  unlinkProvider,
  type Account,
  type ApiSurvey,
} from '../../api/me'
import ApiSurveyDialog from '../../components/ApiSurveyDialog.vue'
import { useApiClients } from '../../composables/useApiClients'
import { usePageTitle } from '../../composables/usePageTitle'
import { useAuth } from '../../stores/auth'
import { askReauth } from '../../lib/reauth'
import { byProviderOrder } from '../../lib/providerOrder'
import { IDENTITIES, PURPOSES, PUSH, topicNames } from '../../lib/apiSurvey'
import BrandIcon from '../../components/BrandIcon.vue'
import './me.css'

usePageTitle('帳號設定')
const auth = useAuth()
const route = useRoute()
const router = useRouter()

const PROVIDERS: Record<string, string> = {
  dev: '開發用登入',
  github: 'GitHub',
  google: 'Google',
  apple: 'Apple',
  gov: '政府單一身分驗證',
}

const linked = typeof route.query.linked === 'string' ? route.query.linked : ''
const linkError = typeof route.query.link_error === 'string' ? route.query.link_error : ''
const linkNotice = linked ? `已綁定 ${PROVIDERS[linked] ?? linked}` : ''
const LINK_ERRORS: Record<string, string> = {
  taken: '綁定失敗，這個帳號已用於另一個臺灣儀表板帳號。',
  provider: '綁定失敗，請先解除目前綁定的帳號。',
  signed_out: '綁定失敗，請重新登入後再試。',
  cancelled: '已取消綁定。',
  too_new: '綁定失敗，GitHub 帳號需註冊滿 30 天。',
  expired: '綁定逾時，請再試一次。',
}
const linkWarning = linkError ? (LINK_ERRORS[linkError] ?? '綁定失敗，請再試一次。') : ''
if (linked || linkError) void router.replace({ query: {} })

const account = ref<Account | null>(null)
const error = ref('')
const providers = ref<Provider[]>([])
onMounted(async () => {
  try {
    account.value = await getAccount()
  } catch {
    error.value = '無法載入帳號資料，請重新整理。'
  }
  try {
    providers.value = (await getProviders()).filter((p) => !p.dev)
  } catch {
    providers.value = []
  }
})

const methods = computed(() => {
  const have = account.value?.providers ?? []
  const ids = [
    ...new Set([...providers.value.map((p) => p.id), ...have.filter((p) => p !== 'dev')]),
  ]
  return byProviderOrder(ids, (id) => id).map((id) => ({
    id,
    name: PROVIDERS[id] ?? id,
    linked: have.includes(id),
  }))
})
const linkedCount = computed(() => account.value?.providers.length ?? 0)
const methodBusy = ref('')
const methodError = ref('')
async function bind(id: string) {
  methodBusy.value = id
  methodError.value = ''
  if (typeof BroadcastChannel !== 'undefined') {
    const popup = openAuthPopup({ mode: 'link', provider: id })
    if (popup) {
      const abort = new AbortController()
      try {
        const result = await waitForAuthPopup(abort.signal)
        if ('error' in result) methodError.value = result.error
        else window.location.assign(result.url)
      } finally {
        methodBusy.value = ''
      }
      return
    }
  }
  try {
    window.location.href = await startLinkProvider(id)
  } catch (e) {
    methodError.value = e instanceof ApiError ? e.message : '綁定失敗，請再試一次。'
    methodBusy.value = ''
  }
}
async function unbind(id: string) {
  if (!(await ask({ title: `解除綁定 ${PROVIDERS[id] ?? id}？`, confirm: '解除綁定' }))) return
  methodBusy.value = id
  methodError.value = ''
  try {
    await unlinkProvider(id)
    account.value = await getAccount()
  } catch (e) {
    methodError.value = e instanceof ApiError ? e.message : '解除失敗，請再試一次。'
  } finally {
    methodBusy.value = ''
  }
}

const MAX_NAME = 30
const editing = ref(false)
const RENAME_DAYS = 90
const nameDraft = ref('')
const nameError = ref('')
const savingName = ref(false)
const nameInput = ref<HTMLInputElement | null>(null)
async function startRename() {
  nameDraft.value = account.value?.display_name ?? ''
  nameError.value = ''
  editing.value = true
  await nextTick()
  nameInput.value?.select()
}
async function saveName() {
  const name = nameDraft.value.trim()
  if (!name || [...name].length > MAX_NAME) {
    nameError.value = `名稱要 1 到 ${MAX_NAME} 個字`
    return
  }
  if (name === account.value?.display_name) {
    editing.value = false
    return
  }
  if (
    !(await ask({
      title: `改成「${name}」？`,
      message: `改名後 ${RENAME_DAYS} 天內不能再改。`,
      confirm: '確定改名',
    }))
  )
    return
  savingName.value = true
  nameError.value = ''
  try {
    const saved = await renameAccount(name)
    if (account.value) {
      account.value.display_name = saved.display_name
      account.value.rename_after = saved.rename_after
    }
    if (auth.me) auth.me.display_name = saved.display_name
    editing.value = false
  } catch (e) {
    nameError.value = e instanceof ApiError ? e.message : '儲存失敗，請再試一次。'
  } finally {
    savingName.value = false
  }
}
const renameAfter = computed(() => {
  const at = account.value?.rename_after
  if (!at || new Date(at).getTime() <= Date.now()) return ''
  return new Date(at).toLocaleDateString('zh-TW', { timeZone: 'Asia/Taipei' })
})
const joined = computed(() =>
  account.value
    ? new Date(account.value.created_at).toLocaleDateString('zh-TW', { timeZone: 'Asia/Taipei' })
    : '',
)

const days = computed(() =>
  account.value
    ? Math.max(1, Math.ceil((Date.now() - new Date(account.value.created_at).getTime()) / 86400000))
    : 0,
)
const TIERS: Record<string, string> = { free: '一般額度', partner: '合作額度', dev: '開發帳號' }

const api = useApiClients()
const showSurvey = computed(() => !!api.state.value && !api.dev.value)
onMounted(api.load)
const surveyEditing = ref(false)
const surveySaved = ref(false)
const surveyBusy = ref(false)
const surveyError = ref('')
async function saveSurvey(v: ApiSurvey) {
  surveyBusy.value = true
  surveyError.value = ''
  try {
    await saveApiSurvey(v)
    await api.load()
    surveyEditing.value = false
    surveySaved.value = true
  } catch (e) {
    surveyError.value = e instanceof ApiError ? e.message : '儲存失敗，請稍後再試'
  } finally {
    surveyBusy.value = false
  }
}

const deleting = ref(false)
const deleteError = ref('')
async function remove() {
  const base = {
    title: '刪除帳號？',
    message: '帳號、API 憑證和問卷資料會全部刪除，無法復原。',
    confirm: '刪除帳號',
    danger: true,
  }
  let email: string | undefined
  if (account.value?.has_email) {
    const typed = await askText({
      ...base,
      input: { label: '請輸入這個帳號的 Email', maxlength: 254, required: true },
    })
    if (typed === null) return
    email = typed
  } else if (!(await ask({ ...base, typeText: '刪除帳號' }))) {
    return
  }
  deleting.value = true
  deleteError.value = ''
  try {
    await deleteAccount(email)
    auth.me = null
    void router.replace('/')
  } catch (e) {
    if (askReauth(e, route.fullPath)) return
    deleteError.value = e instanceof ApiError ? e.message : '刪除失敗，請再試一次。'
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div class="page me">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">manage_accounts</span>帳號設定</h1>
    </div>
    <p v-if="error" class="warn" role="alert">{{ error }}</p>
    <p v-if="linkNotice" class="notice" role="status">
      <span class="mi" aria-hidden="true">link</span>{{ linkNotice }}
    </p>
    <p v-if="linkWarning" class="warn" role="alert">{{ linkWarning }}</p>

    <div class="grid">
      <div class="stat s3">
        <span class="stat-label"><span class="mi" aria-hidden="true">cake</span>加入天數</span>
        <span class="stat-value">{{ account ? days : '—' }}<small>天</small></span>
        <span class="stat-note">{{ joined }}</span>
      </div>
      <div class="stat s3">
        <span class="stat-label"><span class="mi" aria-hidden="true">link</span>登入方式</span>
        <span class="stat-value"
          >{{ account ? linkedCount : '—' }}<small>/ {{ methods.length }} 已綁定</small></span
        >
      </div>
      <div class="stat s3">
        <span class="stat-label"><span class="mi" aria-hidden="true">speed</span>API 額度</span>
        <span class="stat-value small-value">{{ TIERS[api.state.value?.tier ?? 'free'] }}</span>
      </div>
      <div class="stat s3">
        <span class="stat-label"><span class="mi" aria-hidden="true">key</span>API 憑證</span>
        <span class="stat-value"
          >{{ api.clients.value.length }}<small>/ {{ api.maxClients.value }} 組</small></span
        >
      </div>
    </div>

    <div class="flow">
      <section class="panel">
        <div class="panel-head"><h2>基本資料</h2></div>
        <dl class="rows">
          <dt>名稱</dt>
          <dd>
            <form v-if="editing" class="rename" @submit.prevent="saveName">
              <input
                ref="nameInput"
                v-model="nameDraft"
                class="input"
                :maxlength="MAX_NAME * 2"
                autocomplete="nickname"
                aria-label="新的名稱"
                @keydown.esc="editing = false"
              />
              <button type="submit" class="btn-highlight" :disabled="savingName">
                {{ savingName ? '儲存中' : '儲存' }}
              </button>
              <button type="button" class="btn" :disabled="savingName" @click="editing = false">
                取消
              </button>
              <p v-if="nameError" class="warn field-error" role="alert">{{ nameError }}</p>
              <p v-else class="rename-note field-error">
                <span class="mi" aria-hidden="true">schedule</span>改名後
                {{ RENAME_DAYS }} 天內不能再改
              </p>
            </form>
            <span v-else-if="account" class="name-row">
              <span>{{ account.display_name }}</span>
              <button
                v-if="!renameAfter"
                type="button"
                class="btn edit rename-btn"
                @click="startRename"
              >
                <span class="mi" aria-hidden="true">edit</span>改名
              </button>
            </span>
            <span v-else class="skeleton line"></span>
          </dd>
          <dt>身分</dt>
          <dd>
            <template v-if="account">{{
              account.role === 'admin' ? '管理員' : '一般使用者'
            }}</template>
            <span v-else class="skeleton line"></span>
          </dd>
          <dt>建立日期</dt>
          <dd>
            <template v-if="account">{{ joined }}</template>
            <span v-else class="skeleton line"></span>
          </dd>
        </dl>
        <div v-if="renameAfter" class="rename-lock">
          <span class="lock-icon" aria-hidden="true"><span class="mi">error</span></span>
          <p>名稱每 {{ RENAME_DAYS }} 天可以改一次。<br />{{ renameAfter }} 後可以再改。</p>
        </div>
        <p class="muted small">
          Email 加密保存，只在帳號有異常時用來聯絡。<RouterLink to="/privacy"
            >隱私權政策</RouterLink
          >
        </p>
      </section>

      <section class="panel">
        <div class="panel-head">
          <h2>登入方式</h2>
          <span class="muted small">綁定後，可以用任一種方式登入。</span>
        </div>
        <table v-if="account" class="list">
          <tbody>
            <tr v-for="m in methods" :key="m.id">
              <td class="method-name">
                <BrandIcon
                  v-if="m.id === 'github' || m.id === 'google' || m.id === 'apple'"
                  :name="m.id"
                />{{ m.name }}
              </td>
              <td>
                <span v-if="m.linked" class="badge">已綁定</span>
                <span v-else class="badge off">未綁定</span>
              </td>
              <td class="end">
                <button
                  v-if="!m.linked"
                  type="button"
                  class="btn ok"
                  :disabled="!!methodBusy"
                  @click="bind(m.id)"
                >
                  {{ methodBusy === m.id ? '前往中…' : '綁定' }}
                </button>
                <button
                  v-else-if="linkedCount > 1"
                  type="button"
                  class="btn warn"
                  :disabled="!!methodBusy"
                  @click="unbind(m.id)"
                >
                  {{ methodBusy === m.id ? '解除中' : '解除綁定' }}
                </button>
                <span v-else class="muted small">至少保留一種</span>
              </td>
            </tr>
          </tbody>
        </table>
        <span v-else class="skeleton line"></span>
        <p v-if="methodError" class="warn" role="alert">{{ methodError }}</p>
      </section>

      <section v-if="showSurvey" class="panel next-col">
        <div class="panel-head">
          <h2>API 使用資料</h2>
          <div v-if="api.survey.value" class="actions">
            <button
              type="button"
              class="btn edit"
              @click="((surveyEditing = true), (surveySaved = false))"
            >
              <span class="mi" aria-hidden="true">edit</span>修改
            </button>
          </div>
        </div>
        <ApiSurveyDialog
          :open="surveyEditing"
          :initial="api.survey.value"
          title="修改 API 使用資料"
          finish="儲存"
          :busy="surveyBusy"
          :error="surveyError"
          @close="surveyEditing = false"
          @submit="saveSurvey"
        />
        <dl v-if="api.survey.value" class="rows">
          <dt>身分類別</dt>
          <dd>{{ IDENTITIES[api.survey.value.identity] ?? api.survey.value.identity }}</dd>
          <dt>資料用途</dt>
          <dd>{{ PURPOSES[api.survey.value.purpose] ?? api.survey.value.purpose }}</dd>
          <dt>關注的資料</dt>
          <dd>{{ topicNames(api.survey.value.topics) }}</dd>
          <dt>應用名稱</dt>
          <dd>{{ api.survey.value.app_name || '—' }}</dd>
          <dt>應用連結</dt>
          <dd>{{ api.survey.value.app_url || '—' }}</dd>
          <dt>MQTT 即時推送</dt>
          <dd>{{ api.survey.value.wants_push ? PUSH[api.survey.value.wants_push] : '—' }}</dd>
        </dl>
        <p v-else class="muted">
          還沒有填寫。建立 API 憑證時會請你填寫。<RouterLink to="/me/api/keys"
            >前往 API 憑證</RouterLink
          >
        </p>
        <p v-if="surveySaved" class="ok small" role="status">已儲存</p>
      </section>

      <section class="panel danger" :class="{ 'next-col': !showSurvey }">
        <div class="panel-head"><h2>刪除帳號</h2></div>
        <p>帳號、API 憑證和問卷資料會全部刪除，無法復原。</p>
        <p v-if="auth.isAdmin" class="muted">管理員帳號無法在這裡刪除。</p>
        <template v-else>
          <p v-if="deleteError" class="warn" role="alert">{{ deleteError }}</p>
          <button type="button" class="delete" :disabled="deleting" @click="remove">
            <span class="mi" aria-hidden="true">delete_forever</span
            >{{ deleting ? '刪除中' : '刪除帳號' }}
          </button>
        </template>
      </section>
    </div>
  </div>
</template>

<style scoped>
.small-value {
  font-size: 1.25rem;
}
.line {
  display: inline-block;
  width: 8rem;
  height: 0.9rem;
}
.small a {
  color: var(--accent);
}
.danger {
  border: 1px solid color-mix(in srgb, var(--danger-text) 50%, transparent);
}
.danger > * + * {
  margin-top: 0.75rem;
}
.delete {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 12px;
  border: 0;
  border-radius: var(--radius);
  background: var(--danger-text);
  color: #ffffff;
  font: inherit;
  cursor: pointer;
}
.delete:disabled {
  opacity: 0.45;
  cursor: default;
}
.notice {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: var(--font-m);
  color: var(--accent);
}
.rename {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
.rename .input {
  flex: 1 1 10rem;
  min-width: 0;
}
.rename-lock {
  display: flex;
  gap: 0.75rem;
  align-items: center;
  margin-top: 0.75rem;
  padding: 0.7rem 0.9rem;
  border-radius: 6px;
  background: color-mix(in srgb, #f0a43a 10%, transparent);
  color: #f3c27a;
}
.rename-lock p {
  margin: 0;
  line-height: 1.6;
}
.lock-icon {
  display: grid;
  flex: none;
  place-items: center;
  width: 2rem;
  height: 2rem;
  border-radius: 50%;
  background: color-mix(in srgb, #f0a43a 18%, transparent);
  color: #f0a43a;
}
.lock-icon .mi {
  font-size: 1.15rem;
}
.rename-note {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  color: #f0a43a;
  font-weight: 600;
}
.rename-note .mi {
  font-size: 1.1rem;
}
.method-name {
  width: 10rem;
  font-weight: 600;
}
.method-name .brand-icon {
  margin-right: 0.6rem;
  vertical-align: -0.25rem;
}
.list tr:first-child td {
  border-top: 0;
}
.field-error {
  flex-basis: 100%;
  margin: 0;
  font-size: var(--font-s);
}
.name-row {
  display: flex;
  gap: 0.75rem;
  align-items: center;
  justify-content: space-between;
}
.rename-btn {
  display: inline-flex;
  flex-shrink: 0;
  gap: 0.25rem;
  align-items: center;
  padding: 0.2rem 0.65rem;
  font-size: 0.875rem;
}
.rename-btn .mi {
  font-size: 1rem;
}
</style>
