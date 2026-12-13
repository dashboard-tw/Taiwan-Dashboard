<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ask, type AskOptions } from '../../lib/ask'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  getAdminOverview,
  getAdminUser,
  revokeUserKey,
  searchUsersByEmail,
  updateAdminUser,
  type AdminOverview,
  type AdminUser,
  type AdminUserDetail,
} from '../../api/admin'
import { ApiError } from '../../api/client'
import AreaTrend from '../../components/dash/AreaTrend.vue'
import StatWave from '../../components/dash/StatWave.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { useFieldErrors } from '../../composables/useFieldErrors'
import FieldError from '../../components/FieldError.vue'
import { IDENTITIES, PURPOSES, PUSH } from '../../lib/apiSurvey'
import { formatNumber } from '../../lib/format'

usePageTitle('用戶管理')
const route = useRoute()
const router = useRouter()

const overview = ref<AdminOverview | null>(null)
onMounted(() => {
  getAdminOverview().then(
    (o) => (overview.value = o),
    () => {},
  )
})
const days = computed(() => overview.value?.days ?? [])
const newUsers14 = computed(() => days.value.reduce((a, d) => a + d.new_users, 0))
const userTotals = computed(() => {
  let n = (overview.value?.users.total ?? 0) - newUsers14.value
  return days.value.map((d) => (n += d.new_users))
})
const activePct = computed(() => {
  const u = overview.value?.users
  return u && u.total ? Math.round((u.active_7d / u.total) * 100) : 0
})

const email = ref('')
const searching = ref(false)
const results = ref<AdminUser[] | null>(null)
const error = ref('')
const message = ref<{ ok: boolean; text: string } | null>(null)

const fields = useFieldErrors()

async function search() {
  const q = email.value.trim()
  if (
    !fields.check([
      ['user-email', !!q, '請輸入 Email'],
      ['user-email', !q || q.includes('@'), '請輸入完整的 Email'],
    ])
  )
    return
  searching.value = true
  error.value = ''
  message.value = null
  try {
    results.value = await searchUsersByEmail(q)
    if (results.value.length === 1) open(results.value[0]!.id)
  } catch (e) {
    results.value = null
    error.value = e instanceof ApiError ? e.message : '搜尋失敗'
  } finally {
    searching.value = false
  }
}

const selected = computed(() => {
  const id = Number(route.query.id)
  return Number.isInteger(id) && id > 0 ? id : null
})
function open(id: number) {
  void router.replace({ query: { id: String(id) } })
}

const detail = ref<AdminUserDetail | null>(null)
const loading = ref(false)
async function loadDetail() {
  detail.value = null
  if (!selected.value) return
  loading.value = true
  try {
    detail.value = await getAdminUser(selected.value)
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '帳號資料暫時無法取得'
  } finally {
    loading.value = false
  }
}
watch(selected, loadDetail, { immediate: true })

const busy = ref(false)
async function change(label: string, opts: AskOptions, fn: () => Promise<void>) {
  if (!(await ask(opts))) return
  busy.value = true
  message.value = null
  try {
    await fn()
    message.value = { ok: true, text: label }
    await loadDetail()
  } catch (e) {
    message.value = { ok: false, text: e instanceof ApiError ? e.message : '修改失敗' }
  } finally {
    busy.value = false
  }
}
function toggleAdmin(d: AdminUserDetail) {
  const name = d.user.display_name
  const toAdmin = d.user.role !== 'admin'
  void change(
    toAdmin ? `已將「${name}」設為管理員` : `已取消「${name}」的管理員`,
    toAdmin
      ? {
          title: `將「${name}」設為管理員？`,
          message: '對方可以進入後台，修改資料與元件。',
          confirm: '設為管理員',
          danger: true,
        }
      : {
          title: `取消「${name}」的管理員？`,
          message: '對方將無法進入後台。',
          confirm: '取消管理員',
        },
    () => updateAdminUser(d.user.id, { role: toAdmin ? 'admin' : 'user' }),
  )
}
function toggleStatus(d: AdminUserDetail) {
  const name = d.user.display_name
  const disable = d.user.status === 'active'
  void change(
    disable ? `已停用「${name}」` : `已啟用「${name}」`,
    disable
      ? {
          title: `停用「${name}」？`,
          message: '對方會在所有裝置登出。API 憑證也會立即失效。',
          confirm: '停用',
          danger: true,
        }
      : { title: `重新啟用「${name}」？`, confirm: '啟用' },
    () => updateAdminUser(d.user.id, { status: disable ? 'disabled' : 'active' }),
  )
}
function revokeClients(d: AdminUserDetail) {
  const name = d.user.display_name
  void change(
    `已刪除「${name}」的所有 API 憑證`,
    {
      title: `刪除「${name}」的所有 API 憑證？`,
      message: '使用中的程式會立即失效。對方之後可以重新建立。',
      typeText: name,
      typeLabel: '請輸入用戶名稱',
      confirm: '刪除',
      danger: true,
    },
    () => revokeUserKey(d.user.id),
  )
}

const PROVIDERS: Record<string, string> = {
  github: 'GitHub',
  google: 'Google',
  apple: 'Apple',
  gov: '政府登入',
  dev: '開發用',
}
const ACTIONS: Record<string, string> = {
  login: '登入',
  logout: '登出',
  'client.create': '建立 API 憑證',
  'client.rotate': '重新產生 Secret',
  'client.disable': '停用 API 憑證',
  'client.enable': '啟用 API 憑證',
  'client.delete': '刪除 API 憑證',
  'admin.user.update': '管理員修改帳號',
  'admin.apikey.revoke': '管理員刪除 API 憑證',
}

function time(iso: string | null, empty = '—') {
  if (!iso) return empty
  return new Date(iso).toLocaleString('zh-TW', {
    timeZone: 'Asia/Taipei',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}
function mb(bytes: number) {
  return formatNumber(bytes / 1024 / 1024, 1)
}
</script>

<template>
  <div>
    <h1 class="page-title"><span class="mi" aria-hidden="true">group</span>用戶管理</h1>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
    <p v-if="message" :class="['notice', { bad: !message.ok }]" role="status">
      {{ message.text }}
    </p>

    <div class="grid">
      <section class="panel s8 combo">
        <div>
          <div class="panel-head">
            <h2>新增帳號</h2>
            <span class="muted small">近 14 天</span>
          </div>
          <AreaTrend
            v-if="overview"
            type="bar"
            :labels="days.map((d) => d.day.slice(5).replace('-', '/'))"
            :series="[{ name: '新增帳號', data: days.map((d) => d.new_users) }]"
            :colors="['#3fb27f']"
            unit="個"
            height="13rem"
          />
          <span v-else class="skeleton" style="display: block; height: 13rem"></span>
        </div>
        <div>
          <div class="panel-head"><h2>用 Email 搜尋</h2></div>
          <form class="search" novalidate @submit.prevent="search">
            <input
              v-model="email"
              class="input"
              type="email"
              placeholder="user@example.com"
              aria-label="用戶 Email"
              autocomplete="off"
              data-field="user-email"
              :aria-invalid="!!fields.errors['user-email']"
              @input="fields.clear('user-email')"
            />
            <button type="submit" class="btn-highlight" :disabled="searching">
              <span class="mi" aria-hidden="true">search</span>{{ searching ? '搜尋中' : '搜尋' }}
            </button>
          </form>
          <FieldError :message="fields.errors['user-email']" />

          <p v-if="results && !results.length" class="muted">找不到使用這個 Email 的帳號。</p>
          <table v-else-if="results && results.length > 1">
            <thead>
              <tr>
                <th>名稱</th>
                <th>角色</th>
                <th>狀態</th>
                <th>建立時間</th>
                <th>最後登入</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="u in results"
                :key="u.id"
                class="clickable"
                :class="{ active: selected === u.id }"
                @click="open(u.id)"
              >
                <td>
                  {{ u.display_name }}<span class="sub">#{{ u.id }}</span>
                </td>
                <td>{{ u.role === 'admin' ? '管理員' : '一般' }}</td>
                <td :class="u.status === 'active' ? 'ok' : 'bad'">
                  {{ u.status === 'active' ? '使用中' : '已停用' }}
                </td>
                <td>{{ time(u.created_at) }}</td>
                <td>{{ time(u.last_login_at) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
      <div class="s4 minis">
        <div class="stat">
          <span class="stat-label"><span class="chip mi" aria-hidden="true">group</span>帳號</span>
          <span class="stat-value">{{ overview ? formatNumber(overview.users.total) : '—' }}</span>
          <span class="stat-note">近 14 天新增 {{ newUsers14 }}</span>
          <StatWave :data="userTotals" />
        </div>
        <div class="stat">
          <span class="stat-label"
            ><span class="chip mi" aria-hidden="true">person_add</span>近 7 天新增</span
          >
          <span class="stat-value"
            >{{ overview ? overview.users.new_7d : '—' }}<small>個</small></span
          >
          <StatWave :data="days.map((d) => d.new_users)" />
        </div>
        <div class="stat">
          <span class="stat-label"
            ><span class="chip mi" aria-hidden="true">login</span>近 7 天登入</span
          >
          <span class="stat-value"
            >{{ overview ? overview.users.active_7d : '—'
            }}<small>人，{{ activePct }}%</small></span
          >
          <span class="meter"><span :style="{ width: `${activePct}%` }"></span></span>
        </div>
        <div class="stat">
          <span class="stat-label"
            ><span class="chip mi" aria-hidden="true">devices</span>登入中裝置</span
          >
          <span class="stat-value">{{ overview ? overview.users.sessions : '—' }}</span>
          <span class="stat-note"
            >管理員 {{ overview?.users.admins ?? 0 }}，停用
            {{ overview?.users.disabled ?? 0 }}</span
          >
        </div>
      </div>
    </div>

    <section v-if="loading" class="card block">
      <span class="skeleton cell"></span>
    </section>

    <template v-else-if="detail">
      <section class="card block">
        <div class="head">
          <h2>
            {{ detail.user.display_name }}
            <span class="badge" :class="detail.user.role === 'admin' ? 'warn' : ''">{{
              detail.user.role === 'admin' ? '管理員' : '一般帳號'
            }}</span>
            <span class="badge" :class="detail.user.status === 'active' ? 'ok' : 'bad'">{{
              detail.user.status === 'active' ? '使用中' : '已停用'
            }}</span>
            <span v-if="detail.is_me" class="badge">你自己</span>
          </h2>
          <div class="actions">
            <button
              type="button"
              class="btn warn"
              :disabled="busy || detail.is_me"
              @click="toggleAdmin(detail)"
            >
              <span class="mi" aria-hidden="true">{{
                detail.user.role === 'admin' ? 'remove_moderator' : 'admin_panel_settings'
              }}</span
              >{{ detail.user.role === 'admin' ? '取消管理員' : '設為管理員' }}
            </button>
            <button
              type="button"
              class="btn"
              :class="detail.user.status === 'active' ? 'danger' : 'ok'"
              :disabled="busy || detail.is_me"
              @click="toggleStatus(detail)"
            >
              <span class="mi" aria-hidden="true">{{
                detail.user.status === 'active' ? 'block' : 'check_circle'
              }}</span
              >{{ detail.user.status === 'active' ? '停用帳號' : '重新啟用' }}
            </button>
          </div>
        </div>
        <p v-if="detail.is_me" class="muted small">不能修改自己的角色或狀態。</p>

        <dl class="facts">
          <div>
            <dt>用戶代碼</dt>
            <dd>#{{ detail.user.id }}</dd>
          </div>
          <div>
            <dt>建立時間</dt>
            <dd>{{ time(detail.user.created_at) }}</dd>
          </div>
          <div>
            <dt>最後登入</dt>
            <dd>{{ time(detail.user.last_login_at) }}</dd>
          </div>
          <div>
            <dt>最後活動</dt>
            <dd>{{ time(detail.last_seen_at) }}</dd>
          </div>
          <div>
            <dt>登入中的裝置</dt>
            <dd>{{ detail.active_sessions }} 台</dd>
          </div>
          <div>
            <dt>Email</dt>
            <dd>{{ detail.has_email ? '已加密保存' : '沒有保存' }}</dd>
          </div>
          <div>
            <dt>登入方式</dt>
            <dd>
              {{
                detail.providers.map((p) => PROVIDERS[p.provider] ?? p.provider).join('、') || '—'
              }}
            </dd>
          </div>
        </dl>
      </section>

      <div class="two">
        <section class="card block">
          <h2>
            API 憑證
            <button
              v-if="detail.clients.length"
              type="button"
              class="btn danger"
              :disabled="busy"
              @click="revokeClients(detail)"
            >
              <span class="mi" aria-hidden="true">delete</span>全部刪除
            </button>
          </h2>
          <dl class="facts">
            <div>
              <dt>今天</dt>
              <dd>
                {{ formatNumber(detail.usage_today.requests) }} 次，{{
                  mb(detail.usage_today.bytes)
                }}
                MB
              </dd>
            </div>
            <div>
              <dt>近 30 天</dt>
              <dd>
                {{ formatNumber(detail.usage_30d.requests) }} 次，{{ mb(detail.usage_30d.bytes) }}
                MB
              </dd>
            </div>
          </dl>
          <p v-if="!detail.clients.length" class="muted">沒有 API 憑證。</p>
          <table v-else>
            <thead>
              <tr>
                <th>名稱</th>
                <th>狀態</th>
                <th>建立</th>
                <th>最後使用</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="k in detail.clients" :key="k.client_id">
                <td>
                  {{ k.name
                  }}<span class="sub"
                    ><code>{{ k.client_id }}</code></span
                  >
                </td>
                <td :class="k.enabled ? 'ok' : 'bad'">{{ k.enabled ? '啟用' : '停用' }}</td>
                <td>{{ time(k.created_at) }}</td>
                <td>{{ time(k.last_used_at, '從未使用') }}</td>
              </tr>
            </tbody>
          </table>

          <h2 class="gap">使用調查</h2>
          <p v-if="!detail.survey" class="muted">還沒有填寫。</p>
          <dl v-else class="facts">
            <div>
              <dt>身分</dt>
              <dd>{{ IDENTITIES[detail.survey.identity] ?? detail.survey.identity }}</dd>
            </div>
            <div>
              <dt>用途</dt>
              <dd>{{ PURPOSES[detail.survey.purpose] ?? detail.survey.purpose }}</dd>
            </div>
            <div>
              <dt>MQTT 即時推送</dt>
              <dd>{{ detail.survey.wants_push ? PUSH[detail.survey.wants_push] : '—' }}</dd>
            </div>
            <div>
              <dt>更新時間</dt>
              <dd>{{ time(detail.survey.updated_at) }}</dd>
            </div>
          </dl>
        </section>

        <section class="card block">
          <h2>最近紀錄</h2>
          <p v-if="!detail.events.length" class="muted">沒有紀錄。</p>
          <table v-else>
            <thead>
              <tr>
                <th>時間</th>
                <th>動作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(ev, i) in detail.events" :key="i">
                <td class="nowrap">{{ time(ev.created_at) }}</td>
                <td>
                  {{ ACTIONS[ev.action] ?? ev.action
                  }}<span v-if="ev.target" class="sub">{{ ev.target }}</span>
                </td>
              </tr>
            </tbody>
          </table>
        </section>
      </div>
    </template>
  </div>
</template>

<style scoped>
.grid > .block {
  margin-bottom: 0;
}
.search {
  display: flex;
  gap: 8px;
  max-width: 32rem;
  margin-bottom: 6px;
}
.search .input {
  flex: 1;
  min-width: 0;
  padding: 6px 10px;
}
.small {
  font-size: var(--font-s);
}
.head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px 16px;
}
.head h2 {
  flex-wrap: wrap;
  gap: 8px;
}
.actions {
  display: flex;
  gap: 8px;
}
.facts {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(11rem, 1fr));
  gap: 12px 24px;
  margin: 8px 0 12px;
}
.facts dt {
  color: var(--text-muted);
  font-size: var(--font-s);
}
.facts dd {
  margin: 2px 0 0;
  font-size: 0.9375rem;
}
.two {
  display: grid;
  grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
  gap: var(--font-m);
  align-items: start;
}
.two .block {
  margin-bottom: 0;
}
.gap {
  margin-top: 1.25rem;
}
.nowrap {
  white-space: nowrap;
}
code {
  font-size: 0.8rem;
}
@media (max-width: 68.75em) {
  .two {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
