<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ask, showCopy } from '../../lib/ask'
import { track } from '../../lib/track'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ApiError } from '../../api/client'
import {
  createApiClient,
  deleteApiClient,
  rotateClientSecret,
  saveApiSurvey,
  setClientEnabled,
  type ApiClient,
  type ApiSurvey,
} from '../../api/me'
import WelcomeCard from '../../components/me/WelcomeCard.vue'
import ApiSurveyDialog from '../../components/ApiSurveyDialog.vue'
import FillableCommand, { type CommandPart } from '../../components/FillableCommand.vue'
import AreaTrend from '../../components/dash/AreaTrend.vue'
import { MB, mb, time, useApiClients } from '../../composables/useApiClients'
import { usePageTitle } from '../../composables/usePageTitle'
import { askReauth } from '../../lib/reauth'
import './me.css'

usePageTitle('API 憑證')
const route = useRoute()
const { state, error, load, clients, limits, dev, maxClients, survey, surveyCurrent, keyTotals } =
  useApiClients()
onMounted(load)

const KEY_COLORS = ['#5a9cf8', '#3fb27f', '#f0a742', '#a78bfa']
const days = computed(() => (state.value?.usage ?? []).map((d) => d.day))
const allRequests = computed(() => keyTotals.value.reduce((a, k) => a + k.requests, 0))
const keyCards = computed(() =>
  clients.value.map((c, i) => {
    const byDay = new Map<string, number>()
    for (const u of state.value?.usage_by_key ?? [])
      if (u.key_id === c.id) byDay.set(u.day, u.requests)
    const t = keyTotals.value.find((k) => k.id === c.id)
    const requests = t?.requests ?? 0
    return {
      c,
      color: KEY_COLORS[i % KEY_COLORS.length]!,
      daily: days.value.map((d) => byDay.get(d) ?? 0),
      requests,
      bytes: t?.bytes ?? 0,
      rejected: t?.rejected ?? 0,
      share: allRequests.value ? Math.round((requests / allRequests.value) * 100) : 0,
    }
  }),
)
const usedPct = computed(() =>
  dev.value ? 0 : Math.min(100, Math.round((clients.value.length / maxClients.value) * 100)),
)
const ttl = computed(() => {
  const s = state.value?.token_ttl ?? 3600
  return s % 3600 === 0 ? `${s / 3600} 小時` : `${Math.round(s / 60)} 分鐘`
})
const tierName = computed(() =>
  dev.value ? '開發' : state.value?.tier === 'partner' ? '合作' : '一般',
)
const step = ref<'token' | 'call'>('token')

const canCreate = computed(() => dev.value || clients.value.length < maxClients.value)
const onboarding = computed(() => !!state.value && !surveyCurrent.value && !clients.value.length)
const needsAgree = computed(() => !!state.value && !surveyCurrent.value && !onboarding.value)

const fresh = ref<{ name: string; clientId: string; secret: string } | null>(null)
const copied = ref('')
const busy = ref(false)
const creating = ref(false)
const formError = ref('')
const surveyOpen = ref(false)

async function copy(text: string, what: string) {
  try {
    await navigator.clipboard.writeText(text)
    copied.value = what
  } catch {
    void showCopy(text, '請複製')
  }
}

async function agree(s: ApiSurvey) {
  busy.value = true
  formError.value = ''
  try {
    await saveApiSurvey(s)
    surveyOpen.value = false
    await load()
  } catch (e) {
    formError.value = e instanceof ApiError ? e.message : '儲存失敗，請稍後再試'
  } finally {
    busy.value = false
  }
}

const newName = ref('')
const nameInput = ref<HTMLInputElement | null>(null)
const freeSlots = computed(() =>
  dev.value ? 0 : Math.max(0, maxClients.value - clients.value.length),
)
async function create() {
  if (busy.value) return
  const name = newName.value.trim()
  if (!name) {
    error.value = '請輸入憑證名稱'
    return
  }
  busy.value = true
  creating.value = true
  error.value = ''
  try {
    const r = await createApiClient(name)
    track('api_credential_create')
    await load()
    fresh.value = { name: r.client.name, clientId: r.client.client_id, secret: r.client_secret }
    copied.value = ''
    newName.value = ''
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '建立失敗，請稍後再試'
  } finally {
    busy.value = false
    creating.value = false
  }
}

async function rotate(c: ApiClient) {
  const ok = await ask({
    title: `重新產生「${c.name}」的 Secret？`,
    message: '舊的 Secret 和已取得的 token 會立即失效。',
    typeText: c.name,
    typeLabel: '請輸入憑證名稱',
    confirm: '重新產生',
    danger: true,
  })
  if (!ok) return
  busy.value = true
  error.value = ''
  try {
    const secret = await rotateClientSecret(c.id)
    fresh.value = { name: c.name, clientId: c.client_id, secret }
    copied.value = ''
  } catch (e) {
    if (askReauth(e, route.fullPath)) return
    error.value = e instanceof ApiError ? e.message : '重新產生失敗，請稍後再試'
  } finally {
    busy.value = false
  }
}

async function toggle(c: ApiClient) {
  if (
    c.enabled &&
    !(await ask({
      title: `停用「${c.name}」？`,
      message: '已取得的 token 會立即失效。',
      confirm: '停用',
      danger: true,
    }))
  )
    return
  busy.value = true
  error.value = ''
  try {
    await setClientEnabled(c.id, !c.enabled)
    await load()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '更新失敗，請稍後再試'
  } finally {
    busy.value = false
  }
}

async function remove(c: ApiClient) {
  if (
    !(await ask({
      title: `刪除「${c.name}」？`,
      message: '刪除後無法復原。',
      typeText: c.name,
      typeLabel: '請輸入憑證名稱',
      confirm: '刪除',
      danger: true,
    }))
  )
    return
  busy.value = true
  error.value = ''
  try {
    await deleteApiClient(c.id)
    if (fresh.value?.clientId === c.client_id) fresh.value = null
    await load()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '刪除失敗，請稍後再試'
  } finally {
    busy.value = false
  }
}

const base = `${location.origin}/api/v1`
const ID = { key: 'client_id', placeholder: '你的 Client Id' }
const SECRET = { key: 'client_secret', placeholder: '你的 Client Secret' }
const TOKEN = { key: 'token', placeholder: '你的 Access Token' }
const fill = ref<Record<string, string>>({})
watch(
  [fresh, clients],
  () => {
    const next = { ...fill.value }
    if (fresh.value) {
      next.client_id = fresh.value.clientId
      next.client_secret = fresh.value.secret
    } else if (!next.client_id && clients.value[0]) {
      next.client_id = clients.value[0].client_id
    }
    fill.value = next
  },
  { immediate: true },
)
function maskId(id: string) {
  const parts = id.split('-')
  return parts.length > 2 ? `${parts[0]}-************-${parts[parts.length - 1]}` : id
}
function maskSecret(secret: string) {
  return secret.length > 24 ? `${secret.slice(0, 8)}-************-${secret.slice(-8)}` : secret
}
function maskFill(key: string, value: string) {
  if (fresh.value && (value === fresh.value.clientId || value === fresh.value.secret)) return value
  if (key === 'client_id') return maskId(value)
  if (key === 'client_secret') return maskSecret(value)
  return value
}
function dismissSecret() {
  fresh.value = null
  fill.value = { ...fill.value, client_secret: '' }
}
const tokenExample: CommandPart[] = [
  `curl -X POST ${base}/auth/token \\\n  -d grant_type=client_credentials \\\n  -d client_id=`,
  ID,
  ' \\\n  -d client_secret=',
  SECRET,
]
const callExample: CommandPart[] = [
  'curl -H "Authorization: Bearer ',
  TOKEN,
  `" \\\n  ${base}/datasets/aqi_obs/latest?county=63000`,
]
</script>

<template>
  <div class="page me">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">key</span>API 憑證</h1>
      <div class="tools">
        <RouterLink to="/developers" class="btn"
          ><span class="mi" aria-hidden="true">description</span>API 文件</RouterLink
        >
      </div>
    </div>
    <p v-if="error" class="warn" role="alert">{{ error }}</p>

    <template v-if="!state">
      <span class="skeleton skeleton-block" style="height: 12rem"></span>
    </template>

    <template v-else-if="onboarding">
      <WelcomeCard title="還沒有憑證" :steps="['看使用規範', '回答 4 題調查', '建立憑證']">
        <template #art>
          <div class="ill-term">
            <span class="dots"><i></i><i></i><i></i></span>
            <code><b>$</b> curl /api/v1/datasets</code>
            <code class="ok">200 OK</code>
            <code class="dim">{ "rows": [ … ] }</code>
          </div>
          <div class="ill-card">
            <span class="ill-key mi">key</span>
            <span class="ill-label">Client ID</span>
            <span class="ill-val">4f40••••••••</span>
            <span class="ill-label">Client Secret</span>
            <span class="ill-val">••••••••••••••</span>
          </div>
        </template>
        <span>看過使用規範並回答 4 題調查後，</span>
        <span>就能建立憑證，用程式取得資料。</span>
        <template #actions>
          <button type="button" class="btn-highlight" @click="surveyOpen = true">
            開始<span class="mi" aria-hidden="true">arrow_forward</span>
          </button>
          <RouterLink to="/developers" class="welcome-doc">先看 API 文件</RouterLink>
        </template>
      </WelcomeCard>
    </template>

    <template v-else>
      <section v-if="needsAgree" class="agree-bar" role="status">
        <span class="agree-ico mi" aria-hidden="true">gavel</span>
        <div>
          <strong>使用規範已更新</strong>
          <p>重新同意後才能建立或重新產生憑證。</p>
        </div>
        <button type="button" class="btn-highlight" @click="surveyOpen = true">
          查看並同意<span class="mi" aria-hidden="true">arrow_forward</span>
        </button>
      </section>
      <section v-if="fresh" class="panel fresh" role="status">
        <div class="panel-head">
          <h2>「{{ fresh.name }}」的 Client Secret</h2>
        </div>
        <p class="secret">
          <code>{{ fresh.secret }}</code>
          <button
            type="button"
            class="btn"
            :aria-label="`複製 ${fresh.name} 的 Client Secret`"
            @click="copy(fresh.secret, 'secret')"
          >
            <span class="mi" aria-hidden="true">{{
              copied === 'secret' ? 'check' : 'content_copy'
            }}</span
            >{{ copied === 'secret' ? '已複製' : '複製' }}
          </button>
        </p>
        <p class="muted small">
          完整的 Secret 只會顯示這一次，請先保存。
          <button type="button" class="link-btn" @click="dismissSecret">我已保存</button>
        </p>
      </section>

      <div class="grid" :class="{ locked: needsAgree }">
        <div class="s8 keys">
          <section v-if="keyCards.length" class="panel key-table">
            <h2 class="visually-hidden">我的憑證</h2>
            <table>
              <thead>
                <tr>
                  <th scope="col">名稱</th>
                  <th scope="col">Client ID / Secret</th>
                  <th scope="col">30 天呼叫</th>
                  <th scope="col" class="k-trend">趨勢</th>
                  <th scope="col" class="k-time">最後使用</th>
                  <th scope="col"><span class="visually-hidden">操作</span></th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="k in keyCards" :key="k.c.id" :class="{ off: !k.c.enabled }">
                  <td class="k-name">
                    <span class="chip mi" :style="{ '--tone': k.color }" aria-hidden="true"
                      >key</span
                    >
                    <span>
                      <strong>{{ k.c.name }}</strong>
                      <span class="badge" :class="{ off: !k.c.enabled }">{{
                        k.c.enabled ? '啟用中' : '已停用'
                      }}</span>
                      <span class="k-last muted small">{{ time(k.c.last_used_at) }}</span>
                    </span>
                  </td>
                  <td class="k-ids" data-label="Client ID">
                    <span class="k-id">
                      <code>{{
                        fresh?.clientId === k.c.client_id ? k.c.client_id : maskId(k.c.client_id)
                      }}</code>
                      <button
                        type="button"
                        class="icon-btn"
                        :aria-label="`複製 ${k.c.name} 的 Client Id`"
                        :title="copied === `id-${k.c.id}` ? '已複製' : '複製'"
                        @click="copy(k.c.client_id, `id-${k.c.id}`)"
                      >
                        <span class="mi" aria-hidden="true">{{
                          copied === `id-${k.c.id}` ? 'check' : 'content_copy'
                        }}</span>
                      </button>
                    </span>
                    <code v-if="k.c.secret_hint" class="k-secret">{{ k.c.secret_hint }}</code>
                    <span v-else class="muted small">Secret 重新產生後顯示</span>
                  </td>
                  <td class="num" data-label="30 天呼叫">
                    <strong>{{ k.requests.toLocaleString() }}</strong>
                    <span class="muted small"
                      ><template v-if="keyCards.length > 1">占 {{ k.share }}% · </template
                      >{{ mb(k.bytes) }} MB</span
                    >
                    <span v-if="k.rejected > 0" class="small hot">被擋 {{ k.rejected }}</span>
                  </td>
                  <td class="k-trend">
                    <AreaTrend
                      mini
                      :labels="days"
                      :series="[{ name: k.c.name, data: k.daily }]"
                      :colors="[k.color]"
                      height="2.25rem"
                    />
                  </td>
                  <td class="k-time" data-label="最後使用">
                    {{ time(k.c.last_used_at) }}
                    <span class="muted small">建立於 {{ time(k.c.created_at) }}</span>
                  </td>
                  <td class="k-actions">
                    <div class="k-btns">
                      <span v-if="needsAgree" class="lock-note" title="同意後可以重新產生 Secret"
                        ><span class="mi" aria-hidden="true">lock</span></span
                      >
                      <button
                        v-else
                        type="button"
                        class="btn edit"
                        :disabled="busy"
                        :aria-label="`重新產生 ${k.c.name} 的 Secret`"
                        @click="rotate(k.c)"
                      >
                        <span class="mi" aria-hidden="true">autorenew</span>重新產生
                      </button>
                      <button
                        type="button"
                        class="btn"
                        :class="k.c.enabled ? 'warn' : 'ok'"
                        :disabled="busy"
                        @click="toggle(k.c)"
                      >
                        <span class="mi" aria-hidden="true">{{
                          k.c.enabled ? 'block' : 'check_circle'
                        }}</span
                        >{{ k.c.enabled ? '停用' : '啟用' }}
                      </button>
                      <button
                        type="button"
                        class="btn danger"
                        :disabled="busy"
                        :aria-label="`刪除 ${k.c.name}`"
                        @click="remove(k.c)"
                      >
                        <span class="mi" aria-hidden="true">delete</span>刪除
                      </button>
                    </div>
                  </td>
                </tr>
                <tr v-for="n in freeSlots" :key="`free-${n}`" class="free">
                  <td colspan="6">
                    <button
                      v-if="canCreate && !needsAgree"
                      type="button"
                      class="free-slot"
                      @click="nameInput?.focus()"
                    >
                      <span class="mi" aria-hidden="true">add</span>空位，可以再建立一組憑證
                    </button>
                    <span v-else class="free-slot">空位</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </section>
          <section v-if="!clients.length" class="panel empty">
            <span class="mi" aria-hidden="true">key</span>
            <p>還沒有憑證。在右邊輸入名稱就能建立。</p>
          </section>
        </div>

        <div class="s4 stack">
          <section class="panel">
            <div class="panel-head">
              <h2>建立憑證</h2>
              <span class="muted small"
                >{{ clients.length }}{{ dev ? '' : ` / ${maxClients}` }} 組</span
              >
            </div>
            <span v-if="!dev" class="meter"
              ><span :style="{ width: `${usedPct}%` }" :class="{ high: usedPct >= 100 }"></span
            ></span>
            <p v-if="needsAgree" class="lock-note">
              <span class="mi" aria-hidden="true">lock</span>同意使用規範後可以建立
            </p>
            <form v-else-if="canCreate" class="create" @submit.prevent="create">
              <input
                ref="nameInput"
                v-model="newName"
                class="input"
                maxlength="30"
                placeholder="憑證名稱，例如：我的分析程式"
                aria-label="憑證名稱"
              />
              <button type="submit" class="btn-highlight" :disabled="busy" :aria-busy="creating">
                <span class="mi" aria-hidden="true">add</span>
                {{ creating ? '建立中' : '建立' }}
              </button>
            </form>
            <p v-else class="muted small">已達 {{ maxClients }} 組上限，請先刪除不用的憑證。</p>
            <p class="muted small">Client Secret 只會顯示一次。</p>
          </section>

          <section class="panel">
            <div class="panel-head">
              <h2>額度</h2>
              <span class="badge">{{ tierName }}</span>
            </div>
            <dl class="quota">
              <dt>每天次數</dt>
              <dd>{{ limits.Unlimited ? '不限' : limits.PerDay.toLocaleString() }}</dd>
              <dt>每分鐘次數</dt>
              <dd>{{ limits.Unlimited ? '不限' : limits.PerMinute }}</dd>
              <dt>每天流量</dt>
              <dd>{{ limits.Unlimited ? '不限' : `${Math.round(limits.BytesPerDay / MB)} MB` }}</dd>
              <dt>Token 有效時間</dt>
              <dd>{{ ttl }}</dd>
            </dl>
            <p v-if="!dev && maxClients > 1" class="muted small">所有憑證共用額度。</p>
            <RouterLink to="/me/api" class="more">查看用量</RouterLink>
          </section>
        </div>

        <section class="panel s12">
          <div class="panel-head">
            <h2>快速開始</h2>
            <div class="actions seg" role="group" aria-label="切換步驟">
              <button type="button" :aria-pressed="step === 'token'" @click="step = 'token'">
                1. 取得 Token
              </button>
              <button type="button" :aria-pressed="step === 'call'" @click="step = 'call'">
                2. 呼叫 API
              </button>
            </div>
          </div>
          <FillableCommand
            v-if="step === 'token'"
            v-model="fill"
            :parts="tokenExample"
            :mask="maskFill"
          />
          <FillableCommand v-else v-model="fill" :parts="callExample" />
          <p class="muted small cmd-note">
            token 過期時 API 會回應 401，重新取得就好。其他程式語言請見
            <a href="https://github.com/dashboard-tw/SampleCode" target="_blank" rel="noopener"
              >GitHub 範例程式</a
            >。整個月份的大量下載請見
            <RouterLink to="/developers/endpoints/download-index">API 文件</RouterLink>。
          </p>
        </section>
      </div>
    </template>
    <ApiSurveyDialog
      :open="surveyOpen"
      :initial="survey"
      terms
      title="同意規範並填寫調查"
      finish="同意並繼續"
      :busy="busy"
      :error="formError"
      @close="surveyOpen = false"
      @submit="agree"
    />
  </div>
</template>

<style scoped>
.agree-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  align-items: center;
  margin-bottom: 1.5rem;
  padding: 1rem 1.25rem;
  border: 1px solid color-mix(in srgb, #f0a43a 40%, transparent);
  border-radius: 12px;
  background: color-mix(in srgb, #f0a43a 9%, var(--surface));
}
.agree-bar div {
  flex: 1;
  min-width: 12rem;
}
.agree-bar p {
  margin: 0.15rem 0 0;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.agree-ico {
  display: grid;
  place-items: center;
  width: 2.5rem;
  height: 2.5rem;
  border-radius: 11px;
  background: color-mix(in srgb, #f0a43a 20%, transparent);
  color: #f0a43a;
  font-size: 1.3rem;
}
.agree-bar .btn-highlight {
  display: inline-flex;
  gap: 0.3rem;
  align-items: center;
}
.locked .key-table td:not(.k-actions) {
  opacity: 0.55;
}
.lock-note {
  display: inline-flex;
  gap: 0.35rem;
  align-items: center;
  margin: 0;
  color: #f0a43a;
  font-size: 0.85rem;
}
.lock-note .mi {
  font-size: 1rem;
}
.ill-term,
.ill-card {
  position: absolute;
  display: flex;
  flex-direction: column;
  border-radius: 14px;
  text-align: left;
}
.ill-term {
  top: 0;
  left: 0;
  gap: 0.35rem;
  width: 15rem;
  padding: 0.75rem 1rem 1rem;
  border: 1px solid var(--border);
  background: var(--bg);
  font-size: 0.75rem;
}
.ill-term .dots {
  display: flex;
  gap: 0.3rem;
  margin-bottom: 0.4rem;
}
.ill-term .dots i {
  width: 0.5rem;
  height: 0.5rem;
  border-radius: 50%;
  background: var(--border);
}
.ill-term code {
  color: var(--text-secondary);
  white-space: nowrap;
}
.ill-term code b {
  color: #f0c27a;
  font-weight: 400;
}
.ill-term .ok {
  color: #7dd3a8;
}
.ill-term .dim {
  opacity: 0.6;
}
.ill-card {
  right: 0;
  bottom: 0;
  width: 13rem;
  padding: 1rem 1.1rem;
  border: 1px solid color-mix(in srgb, #5a9cf8 55%, transparent);
  background: linear-gradient(
    150deg,
    color-mix(in srgb, #5a9cf8 18%, var(--surface)),
    var(--surface) 70%
  );
  box-shadow: 0 20px 40px -18px rgb(0 0 0 / 70%);
}
.ill-key {
  display: grid;
  place-items: center;
  width: 2rem;
  height: 2rem;
  margin-bottom: 0.6rem;
  border-radius: 9px;
  background: color-mix(in srgb, #5a9cf8 22%, transparent);
  color: #8db8fa;
  font-size: 1.15rem !important;
}
.ill-label {
  color: var(--text-secondary);
  font-size: 0.68rem;
}
.ill-val {
  margin-bottom: 0.35rem;
  font-family: var(--font-mono, ui-monospace, monospace);
  font-size: 0.8rem;
  letter-spacing: 0.04em;
}
@media (max-width: 30em) {
  .ill-term {
    width: 13rem;
  }
  .ill-card {
    width: 11.5rem;
  }
}
.start {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  align-items: center;
  justify-content: space-between;
}
.start p {
  margin: 0;
}
.keys {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
.keys > .panel {
  margin: 0;
}
.key-table {
  display: flex;
  flex: 1;
  flex-direction: column;
  overflow-x: auto;
}
.key-table table {
  flex: 1;
  width: 100%;
  border-collapse: collapse;
}
.key-table tbody tr {
  height: 6.25rem;
}
.key-table tr.free td {
  padding-left: 0;
  padding-right: 0;
}
.free-slot {
  display: flex;
  gap: 0.4rem;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 4.5rem;
  border: 1px dashed var(--border-strong);
  border-radius: 8px;
  background: none;
  color: var(--text-muted);
  font: inherit;
  font-size: 0.875rem;
}
button.free-slot {
  cursor: pointer;
}
button.free-slot:hover,
button.free-slot:focus-visible {
  border-color: var(--accent);
  color: var(--accent);
}
.key-table th {
  padding: 0 0.6rem 0.6rem;
  border-bottom: 1px solid var(--border);
  color: var(--text-muted);
  font-size: 0.8125rem;
  font-weight: 400;
  text-align: left;
  white-space: nowrap;
}
.key-table td {
  padding: 0.85rem 0.6rem;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}
.key-table tbody tr:last-child td {
  border-bottom: 0;
}
.key-table :is(th, td):first-child {
  padding-left: 0;
}
.key-table :is(th, td):last-child {
  padding-right: 0;
}
.key-table tr.off td {
  opacity: 0.6;
}
.key-table td.num,
.k-ids,
.k-time {
  display: table-cell;
}
.key-table td.num > *,
.k-ids > *,
.k-time > * {
  display: block;
}
.key-table td.num {
  white-space: nowrap;
}
.key-table td.num strong {
  font-size: 1.125rem;
  font-variant-numeric: tabular-nums;
}
.hot {
  color: var(--danger-text);
}
.k-name {
  white-space: nowrap;
}
.k-name > span:last-child {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.2rem;
  vertical-align: middle;
}
.k-name .chip {
  margin-right: 0.6rem;
  vertical-align: middle;
}
.k-ids code {
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--surface-muted);
  font-size: 0.8125rem;
  white-space: nowrap;
}
.k-id {
  display: flex !important;
  align-items: center;
  gap: 4px;
}
.k-secret {
  display: inline-block !important;
  margin-top: 0.3rem;
  color: var(--text-muted);
}
.k-trend {
  width: 100%;
  min-width: 5rem;
}
td.k-trend > div {
  width: 0;
  min-width: 100%;
  overflow: hidden;
}
.k-last {
  display: none;
}
@media (max-width: 99.9375em) {
  .key-table .k-time {
    display: none !important;
  }
  .k-last {
    display: inline;
  }
}
.k-time {
  white-space: nowrap;
}
.k-actions {
  white-space: nowrap;
  text-align: right;
}
.k-btns {
  display: inline-grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.35rem;
}
.k-btns > :first-child {
  grid-column: 1 / -1;
}
.k-btns .btn,
.k-btns .lock-note {
  justify-content: center;
}
.k-actions {
  width: 1%;
}
@media (max-width: 47.4375em) {
  .key-table thead {
    display: none;
  }
  .key-table tr {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 0.5rem 1rem;
    padding: 0.9rem 0;
    border-bottom: 1px solid var(--border);
  }
  .key-table tbody tr:last-child {
    border-bottom: 0;
  }
  .key-table tbody tr:first-child {
    padding-top: 0;
  }
  .key-table td {
    display: block !important;
    padding: 0 !important;
    border: 0;
  }
  .key-table tbody tr:not(.free) {
    grid-template-columns: minmax(0, 1fr);
    gap: 0.6rem;
  }
  .key-table .k-ids,
  .key-table .k-actions {
    grid-column: 1 / -1;
    text-align: left;
  }
  .key-table .k-trend {
    width: auto;
    min-width: 0;
  }
  .key-table .k-actions {
    width: auto;
  }
  .k-btns {
    display: grid;
    grid-template-columns: 2fr 1fr 1fr;
  }
  .k-btns > :first-child {
    grid-column: auto;
  }
  .key-table tbody tr {
    height: auto;
  }
  .key-table tr.free td {
    grid-column: 1 / -1;
  }
}
.empty {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  color: var(--text-muted);
}
.empty p {
  margin: 0;
}
.quota {
  display: grid;
  grid-template-columns: 1fr auto;
  margin: 0 0 0.75rem;
}
.quota dt,
.quota dd {
  margin: 0;
  padding: 0.5rem 0;
  border-bottom: 1px solid var(--border);
}
.quota dt {
  color: var(--text-muted);
}
.quota dd {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.cmd-note {
  margin: 0.75rem 0 0;
}
.more {
  font-size: 0.875rem;
}
.meter {
  display: block;
  margin: 0 0 1rem;
}
.create {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.create .input {
  flex: 1 1 14rem;
}
.fresh {
  border-left: 3px solid var(--accent);
  border-radius: 0 8px 8px 0;
}
.secret {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.secret code {
  padding: 4px 8px;
  border-radius: 4px;
  background: var(--surface-muted);
  word-break: break-all;
}
.link-btn {
  margin-left: 6px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--accent);
  font: inherit;
  text-decoration: underline;
  cursor: pointer;
}
</style>
