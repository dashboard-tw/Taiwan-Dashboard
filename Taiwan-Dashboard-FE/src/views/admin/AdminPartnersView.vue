<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import AdminFormDialog from '../../components/admin/AdminFormDialog.vue'
import { ask, askText } from '../../lib/ask'
import { computed, onMounted, ref } from 'vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { useFieldErrors } from '../../composables/useFieldErrors'
import FieldError from '../../components/FieldError.vue'
import BarRank from '../../components/dash/BarRank.vue'
import DonutList from '../../components/dash/DonutList.vue'
import { ApiError } from '../../api/client'
import type { Partner, PartnerApplication } from '../../api/partners'
import {
  addPartnerMember,
  approveApplication,
  createPartner,
  deletePartner,
  getAdminPartners,
  getPartnerApplications,
  issueBadge,
  rejectApplication,
  removePartnerMember,
  requestApplicationInfo,
  revokeBadge,
  searchUsersByEmail,
  updatePartner,
  uploadPartnerLogo,
  type AdminUser,
  type PartnerInput,
} from '../../api/admin'
import {
  BADGE_KINDS,
  ORG_TYPES,
  PERIODS,
  PARTNER_KINDS,
  badgeColor,
  badgeLabel,
  type BadgeKind,
} from '../../lib/partners'

usePageTitle('合作夥伴')

const list = ref<Partner[] | null>(null)
const loadError = ref('')
const notice = ref<{ ok: boolean; text: string } | null>(null)
const editing = ref<number | 'new' | null>(null)
const form = ref<PartnerInput>(blank())
const formError = ref('')
const busy = ref(false)
const issueKind = ref<BadgeKind>('ops')
const email = ref('')
const found = ref<AdminUser[] | null>(null)
const apps = ref<PartnerApplication[]>([])
type Review = {
  partner_id: number
  group: PartnerInput['group']
  description: string
  note: string
}
const reviews = ref<Record<number, Review>>({})
const isOpen = (a: PartnerApplication) => a.status === 'pending' || a.status === 'needs_info'
const pendingApps = computed(() => apps.value.filter(isOpen))
const waitingCount = computed(() => apps.value.filter((a) => a.status === 'pending').length)
const doneApps = computed(() => apps.value.filter((a) => !isOpen(a)).slice(0, 20))
const activeBadges = computed(() =>
  (list.value ?? []).flatMap((p) => p.badges.filter((b) => !b.revoked_at)),
)
const GROUP_COLORS = ['#5a9cf8', '#3fb27f', '#f0a43a', '#9b7cf0', '#ed5a5a', '#8a8f98']
const groupItems = computed(() => {
  const m = new Map<string, number>()
  for (const p of list.value ?? []) m.set(p.group, (m.get(p.group) ?? 0) + 1)
  return [...m].map(([g, value], i) => ({
    label: groupLabel[g as keyof typeof groupLabel] ?? g,
    value,
    color: GROUP_COLORS[i % GROUP_COLORS.length]!,
  }))
})
const badgeItems = computed(() => {
  const m = new Map<string, number>()
  for (const b of activeBadges.value) m.set(b.kind, (m.get(b.kind) ?? 0) + 1)
  return [...m]
    .map(([k, value]) => ({ label: badgeLabel(k as BadgeKind), value }))
    .sort((a, b) => b.value - a.value)
})
const ORG_LABEL = Object.fromEntries(ORG_TYPES.map((o) => [o.value, o.label]))
const PERIOD_LABEL = Object.fromEntries(PERIODS.map((p) => [p.value, p.label]))
const APP_STATUS: Record<string, string> = {
  approved: '已通過',
  rejected: '未通過',
  withdrawn: '已撤回',
}

const current = computed(() =>
  typeof editing.value === 'number' ? list.value?.find((p) => p.id === editing.value) : undefined,
)
const groupLabel = Object.fromEntries(PARTNER_KINDS.map((k) => [k.kind, k.label]))

function blank(): PartnerInput {
  return {
    name: '',
    group: 'support',
    description: '',
    url: '',
    logo: '',
    logo_round: false,
    listed: true,
    sort: 100,
  }
}

function message(e: unknown) {
  return e instanceof ApiError ? e.message : '發生錯誤，請稍後再試'
}

function host(url: string) {
  try {
    return new URL(url).host
  } catch {
    return url
  }
}

function day(iso: string) {
  return new Date(iso).toLocaleDateString('sv-SE', { timeZone: 'Asia/Taipei' })
}

async function load() {
  try {
    ;[list.value, apps.value] = await Promise.all([getAdminPartners(), getPartnerApplications()])
    for (const a of apps.value) {
      if (isOpen(a) && !reviews.value[a.id]) {
        reviews.value[a.id] = {
          partner_id: 0,
          group: 'support',
          description: a.intro.slice(0, 120),
          note: '',
        }
      }
    }
    loadError.value = ''
  } catch (e) {
    loadError.value = message(e)
  }
}
onMounted(load)

const reviewError = ref<Record<number, string>>({})

async function decide(a: PartnerApplication, fn: () => Promise<string>) {
  busy.value = true
  reviewError.value[a.id] = ''
  try {
    notice.value = { ok: true, text: await fn() }
    await load()
  } catch (e) {
    reviewError.value[a.id] = message(e)
  } finally {
    busy.value = false
  }
}

function approve(a: PartnerApplication) {
  const r = reviews.value[a.id]
  if (!r) return
  return decide(a, async () => {
    const res = await approveApplication(a.id, r)
    return res.existing
      ? `已通過。沿用現有的徽章代碼 ${res.code}，已寄信通知申請人`
      : `已通過，徽章代碼 ${res.code}，已寄信通知申請人`
  })
}

const fields = useFieldErrors()

async function reject(a: PartnerApplication) {
  const note = reviews.value[a.id]?.note.trim() ?? ''
  reviewError.value[a.id] = ''
  if (!fields.check([[`note-${a.id}`, !!note, '請填寫不通過的原因']])) return
  if (
    !(await ask({
      title: `「${a.name}」不通過？`,
      message: '申請人會收到通知信。',
      confirm: '不通過',
      danger: true,
    }))
  )
    return
  return decide(a, async () => {
    await rejectApplication(a.id, note)
    return '已退回，已寄信通知申請人'
  })
}

function askInfo(a: PartnerApplication) {
  const note = reviews.value[a.id]?.note.trim() ?? ''
  reviewError.value[a.id] = ''
  if (!fields.check([[`note-${a.id}`, !!note, '請填寫要補充什麼']])) return
  return decide(a, async () => {
    await requestApplicationInfo(a.id, note)
    return '已請申請人補資料，已寄信通知申請人'
  })
}

function startNew() {
  fields.clear()
  editing.value = 'new'
  form.value = blank()
  formError.value = ''
}

function startEdit(p: Partner) {
  fields.clear()
  editing.value = p.id
  form.value = {
    name: p.name,
    group: p.group,
    description: p.description,
    url: p.url,
    logo: p.logo,
    logo_round: p.logo_round,
    listed: p.listed,
    sort: p.sort,
  }
  formError.value = ''
  found.value = null
  email.value = ''
}

async function run(fn: () => Promise<unknown>, done: string) {
  busy.value = true
  formError.value = ''
  try {
    await fn()
    notice.value = { ok: true, text: done }
    await load()
  } catch (e) {
    formError.value = message(e)
  } finally {
    busy.value = false
  }
}

function save() {
  if (!fields.check([['partner-name', !!form.value.name.trim(), '請填寫名稱']])) return
  const id = editing.value
  return run(async () => {
    if (id === 'new') editing.value = await createPartner(form.value)
    else if (id !== null) await updatePartner(id, form.value)
  }, '已儲存')
}

async function remove(p: Partner) {
  if (
    !(await ask({
      title: `刪除「${p.name}」？`,
      typeText: p.name,
      typeLabel: '請輸入名稱',
      confirm: '刪除',
      danger: true,
    }))
  )
    return
  return run(async () => {
    await deletePartner(p.id)
    editing.value = null
  }, '已刪除')
}

function upload(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  const id = editing.value
  if (!file || typeof id !== 'number') return
  return run(async () => {
    form.value.logo = await uploadPartnerLogo(id, file)
    input.value = ''
  }, 'logo 已更新')
}

function issue() {
  const id = editing.value
  if (typeof id !== 'number') return
  return run(async () => {
    const code = await issueBadge(id, issueKind.value)
    notice.value = { ok: true, text: `已核發，代碼 ${code}` }
  }, '已核發')
}

async function revoke(code: string) {
  const reason = await askText({
    title: `收回徽章 ${code}`,
    message: '原因只有後台看得到。',
    input: { label: '原因', maxlength: 200 },
    confirm: '收回',
    danger: true,
  })
  if (reason === null) return
  return run(() => revokeBadge(code, reason), '已收回')
}

async function search() {
  formError.value = ''
  found.value = null
  if (!fields.check([['member-email', email.value.includes('@'), '請輸入完整的 Email']])) return
  try {
    found.value = await searchUsersByEmail(email.value)
  } catch (e) {
    formError.value = message(e)
  }
}

function addMember(u: AdminUser) {
  const id = editing.value
  if (typeof id !== 'number') return
  return run(async () => {
    await addPartnerMember(id, u.id)
    found.value = null
    email.value = ''
  }, '已連結帳號')
}

async function removeMember(userId: number, name: string) {
  const id = editing.value
  if (typeof id !== 'number') return
  if (
    !(await ask({
      title: `移除「${name}」？`,
      typeText: name,
      typeLabel: '請輸入名稱',
      confirm: '移除',
      danger: true,
    }))
  )
    return
  return run(() => removePartnerMember(id, userId), '已移除帳號')
}
</script>

<template>
  <div>
    <h1 class="page-title"><span class="mi" aria-hidden="true">handshake</span>合作夥伴</h1>
    <p v-if="loadError" class="notice bad" role="alert">{{ loadError }}</p>
    <p v-if="notice" :class="['notice', { bad: !notice.ok }]" role="status">{{ notice.text }}</p>

    <div class="grid">
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">handshake</span>合作夥伴</span
        >
        <span class="stat-value">{{ list ? list.length : '—' }}<small>個</small></span>
        <span class="stat-note">公開 {{ (list ?? []).filter((p) => p.listed).length }} 個</span>
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">workspace_premium</span>有效徽章</span
        >
        <span class="stat-value">{{ activeBadges.length }}<small>個</small></span>
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">pending_actions</span>待審核</span
        >
        <span class="stat-value">{{ waitingCount }}<small>件</small></span>
        <span class="stat-note">等待補資料 {{ pendingApps.length - waitingCount }} 件</span>
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">task_alt</span>已處理申請</span
        >
        <span class="stat-value">{{ apps.length - pendingApps.length }}<small>件</small></span>
      </div>
    </div>

    <div class="grid">
      <div class="main-col s8">
        <AdminFormDialog
          :open="editing !== null"
          :title="editing === 'new' ? '新增合作夥伴' : (current?.name ?? '')"
          wide
          @close="editing = null"
        >
          <div class="form">
            <div class="row">
              <label class="field">
                <span>名稱<span class="req-mark" aria-hidden="true">*</span></span>
                <input
                  v-model="form.name"
                  type="text"
                  maxlength="60"
                  data-field="partner-name"
                  :aria-invalid="!!fields.errors['partner-name']"
                  @input="fields.clear('partner-name')"
                />
                <FieldError :message="fields.errors['partner-name']" />
              </label>
              <label class="field">
                <span>分類<span class="req-mark" aria-hidden="true">*</span></span>
                <select v-model="form.group">
                  <option v-for="k in PARTNER_KINDS" :key="k.kind" :value="k.kind">
                    {{ k.label }}
                  </option>
                </select>
              </label>
            </div>
            <label class="field">
              <span>說明</span>
              <input v-model="form.description" type="text" maxlength="120" />
            </label>
            <div class="row">
              <label class="field">
                <span>網址</span>
                <input v-model="form.url" type="url" placeholder="https://" />
              </label>
              <label class="field">
                <span>排序</span>
                <input v-model.number="form.sort" type="number" min="0" max="100000" />
              </label>
            </div>
            <div v-if="typeof editing === 'number'" class="logo-row">
              <img v-if="current?.logo_url" :src="current.logo_url" alt="" width="40" height="40" />
              <label class="field">
                <span>logo</span>
                <input
                  type="file"
                  accept="image/png,image/jpeg,image/webp"
                  :disabled="busy"
                  @change="upload"
                />
              </label>
            </div>
            <p v-else class="sub">儲存後就能上傳 logo。</p>
            <div class="checks">
              <label class="check"
                ><input v-model="form.logo_round" type="checkbox" />logo 裁成圓形</label
              >
              <label class="check"
                ><input v-model="form.listed" type="checkbox" />顯示在合作夥伴頁</label
              >
            </div>

            <p v-if="formError" class="notice bad" role="alert">{{ formError }}</p>
            <div class="actions">
              <button
                v-if="current"
                type="button"
                class="btn danger"
                :disabled="busy"
                @click="remove(current)"
              >
                刪除合作夥伴
              </button>
              <button type="button" class="btn-highlight" :disabled="busy" @click="save">
                儲存基本資料
              </button>
            </div>

            <template v-if="current">
              <h3>徽章</h3>
              <table>
                <thead>
                  <tr>
                    <th>代碼</th>
                    <th>種類</th>
                    <th>核發</th>
                    <th>狀態</th>
                    <th><span class="visually-hidden">操作</span></th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="b in current.badges" :key="b.code">
                    <td>
                      <a
                        :href="`/partners/badge/${b.code}`"
                        target="_blank"
                        rel="noopener"
                        class="code"
                        >{{ b.code }}</a
                      >
                    </td>
                    <td>{{ badgeLabel(b.kind) }}</td>
                    <td>{{ day(b.issued_at) }}</td>
                    <td>
                      <span v-if="!b.revoked_at" class="ok">有效</span>
                      <template v-else>
                        <span class="muted">{{ day(b.revoked_at) }} 收回</span>
                        <span v-if="b.revoke_reason" class="sub">{{ b.revoke_reason }}</span>
                      </template>
                    </td>
                    <td>
                      <button
                        v-if="!b.revoked_at"
                        type="button"
                        class="btn danger"
                        :disabled="busy"
                        @click="revoke(b.code)"
                      >
                        收回
                      </button>
                    </td>
                  </tr>
                  <tr v-if="current.badges.length === 0">
                    <td colspan="5" class="muted">還沒有核發徽章</td>
                  </tr>
                </tbody>
              </table>
              <div class="inline">
                <label class="field">
                  <span>核發新徽章</span>
                  <select v-model="issueKind">
                    <option v-for="k in BADGE_KINDS" :key="k.kind" :value="k.kind">
                      {{ k.label }}
                    </option>
                  </select>
                </label>
                <button type="button" class="btn-highlight" :disabled="busy" @click="issue">
                  核發
                </button>
              </div>

              <h3>帳號</h3>
              <p class="sub">連結的帳號可以在「合作夥伴專區」取得徽章代碼。</p>
              <ul class="members">
                <li v-for="m in current.members ?? []" :key="m.user_id">
                  <RouterLink :to="`/admin/users?id=${m.user_id}`">{{ m.display_name }}</RouterLink>
                  <span class="muted">#{{ m.user_id }}</span>
                  <button
                    type="button"
                    class="btn danger"
                    :disabled="busy"
                    @click="removeMember(m.user_id, m.display_name)"
                  >
                    移除
                  </button>
                </li>
                <li v-if="(current.members ?? []).length === 0" class="muted">還沒有連結帳號</li>
              </ul>
              <form class="inline" novalidate @submit.prevent="search">
                <label class="field">
                  <span>用 Email 找帳號</span>
                  <input
                    v-model="email"
                    type="email"
                    autocomplete="off"
                    data-field="member-email"
                    :aria-invalid="!!fields.errors['member-email']"
                    @input="fields.clear('member-email')"
                  />
                </label>
                <button type="submit" class="btn">搜尋</button>
              </form>
              <FieldError :message="fields.errors['member-email']" />
              <ul v-if="found" class="members">
                <li v-for="u in found" :key="u.id">
                  {{ u.display_name }} <span class="muted">#{{ u.id }}</span>
                  <button type="button" class="btn ok" :disabled="busy" @click="addMember(u)">
                    連結
                  </button>
                </li>
                <li v-if="found.length === 0" class="muted">找不到這個 Email 的帳號</li>
              </ul>
            </template>
          </div>
          <template #actions>
            <button type="button" class="btn" @click="editing = null">關閉</button>
          </template>
        </AdminFormDialog>

        <section v-if="list" class="card block" aria-labelledby="partner-list">
          <div class="list-head">
            <h2 id="partner-list">名單</h2>
            <button type="button" class="btn-highlight" @click="startNew">
              <span class="mi" aria-hidden="true">add</span>新增合作夥伴
            </button>
          </div>
          <table>
            <thead>
              <tr>
                <th>名稱</th>
                <th>分類</th>
                <th>有效徽章</th>
                <th>帳號</th>
                <th><span class="visually-hidden">操作</span></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in list" :key="p.id">
                <td>
                  {{ p.name }}
                  <span v-if="!p.listed" class="badge muted">不公開</span>
                </td>
                <td>{{ groupLabel[p.group] }}</td>
                <td>
                  {{
                    p.badges
                      .filter((b) => !b.revoked_at)
                      .map((b) => badgeLabel(b.kind))
                      .join('、') || '沒有'
                  }}
                </td>
                <td>{{ p.members?.length ?? 0 }}</td>
                <td>
                  <button type="button" class="btn edit" @click="startEdit(p)">管理</button>
                </td>
              </tr>
              <tr v-if="list.length === 0">
                <td colspan="5" class="muted">還沒有合作夥伴</td>
              </tr>
            </tbody>
          </table>
        </section>
        <section
          v-if="list && pendingApps.length"
          class="apps-block"
          aria-labelledby="partner-apps"
        >
          <div class="apps-title">
            <h2 id="partner-apps">待審核</h2>
            <span v-if="waitingCount" class="count">{{ waitingCount }}</span>
          </div>
          <article v-for="a in pendingApps" :key="a.id" class="card app">
            <header class="app-head">
              <div>
                <h3>{{ a.name }}</h3>
                <p class="sub">
                  {{ ORG_LABEL[a.org_type] }}・<a :href="a.url" target="_blank" rel="noopener">{{
                    host(a.url)
                  }}</a>
                  ・帳號
                  <RouterLink :to="`/admin/users?id=${a.user_id}`">{{ a.applicant }}</RouterLink>
                  ・{{ day(a.created_at) }} 送出<template v-if="a.updated_at"
                    >・{{ day(a.updated_at) }} 修改</template
                  >
                </p>
              </div>
              <span class="kind-pill" :style="{ '--kind': badgeColor(a.kind) }">
                {{ badgeLabel(a.kind) }}
              </span>
            </header>
            <p v-if="a.status === 'needs_info'" class="asked">
              等申請人補資料：{{ a.review_note }}
            </p>
            <p class="intro">{{ a.intro }}</p>
            <dl class="facts">
              <dt>可以提供</dt>
              <dd class="desc">{{ a.description }}</dd>
              <template v-if="a.wants">
                <dt>希望得到</dt>
                <dd class="desc">{{ a.wants }}</dd>
              </template>
              <dt>期間</dt>
              <dd>
                {{ PERIOD_LABEL[a.period]
                }}<template v-if="a.start_month">，{{ a.start_month }} 開始</template>
              </dd>
              <dt>聯絡人</dt>
              <dd>
                {{ a.contact_name
                }}<template v-if="a.contact_title">・{{ a.contact_title }}</template
                ><template v-if="a.contact_phone">・{{ a.contact_phone }}</template>
              </dd>
              <dt>放徽章</dt>
              <dd>
                <a v-if="a.badge_url" :href="a.badge_url" target="_blank" rel="noopener">{{
                  a.badge_url
                }}</a>
                <span v-else class="muted">沒有填</span>
              </dd>
              <dt>合作夥伴頁</dt>
              <dd>{{ a.listed ? '要列出' : '不要列出' }}</dd>
            </dl>
            <div v-if="reviews[a.id]" class="review">
              <label class="field">
                <span>加到</span>
                <select v-model.number="reviews[a.id]!.partner_id">
                  <option :value="0">新增合作夥伴</option>
                  <option v-for="p in list" :key="p.id" :value="p.id">{{ p.name }}</option>
                </select>
              </label>
              <label v-if="reviews[a.id]!.partner_id === 0" class="field">
                <span>分類</span>
                <select v-model="reviews[a.id]!.group">
                  <option v-for="k in PARTNER_KINDS" :key="k.kind" :value="k.kind">
                    {{ k.label }}
                  </option>
                </select>
              </label>
              <label v-if="reviews[a.id]!.partner_id === 0" class="field wide">
                <span>公開的說明</span>
                <input v-model="reviews[a.id]!.description" type="text" maxlength="120" />
              </label>
              <label class="field wide">
                <span>給申請人的備註</span>
                <input
                  v-model="reviews[a.id]!.note"
                  type="text"
                  maxlength="500"
                  placeholder="通過時選填，補資料和不通過時必填"
                  :data-field="`note-${a.id}`"
                  :aria-invalid="!!fields.errors[`note-${a.id}`]"
                  @input="fields.clear(`note-${a.id}`)"
                />
                <FieldError :message="fields.errors[`note-${a.id}`]" />
              </label>
            </div>
            <p v-if="reviewError[a.id]" class="notice bad" role="alert">{{ reviewError[a.id] }}</p>
            <footer class="app-actions">
              <button type="button" class="btn danger" :disabled="busy" @click="reject(a)">
                不通過
              </button>
              <button
                v-if="a.status === 'pending'"
                type="button"
                class="btn warn"
                :disabled="busy"
                @click="askInfo(a)"
              >
                請對方補資料
              </button>
              <button type="button" class="btn-highlight" :disabled="busy" @click="approve(a)">
                通過並核發
              </button>
            </footer>
          </article>
        </section>
      </div>
      <div class="side s4">
        <section class="panel">
          <div class="panel-head"><h2>分類</h2></div>
          <DonutList :items="groupItems" total-label="合作夥伴" />
        </section>
        <section class="panel">
          <div class="panel-head"><h2>徽章種類</h2></div>
          <BarRank :items="badgeItems" unit="個" />
        </section>
        <section v-if="doneApps.length" class="panel done">
          <div class="panel-head"><h2>最近處理的申請</h2></div>
          <ul>
            <li v-for="a in doneApps" :key="a.id">
              <span
                class="dot"
                :style="{ background: badgeColor(a.kind) }"
                aria-hidden="true"
              ></span>
              <span class="done-name">{{ a.name }}</span>
              <span class="status" :class="a.status">{{ APP_STATUS[a.status] }}</span>
              <span v-if="a.review_note" class="muted done-note">{{ a.review_note }}</span>
            </li>
          </ul>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.main-col > :last-child {
  margin-bottom: 0;
}
.side {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
.side .panel {
  margin: 0;
}

.apps-title {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  margin-bottom: 0.75rem;
}
.apps-title h2 {
  margin: 0;
}
.count {
  padding: 0 0.5rem;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 0.8125rem;
}
.app {
  padding: 1.25rem 1.5rem;
}
.app + .app {
  margin-top: 1rem;
}
.app-head {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1rem;
  justify-content: space-between;
  align-items: flex-start;
}
.app-head h3 {
  margin: 0;
  font-size: var(--font-m);
}
.app-head .sub {
  margin: 0.25rem 0 0;
  color: var(--text-muted);
  font-size: 0.875rem;
}
.kind-pill {
  padding: 0.125rem 0.75rem;
  border-radius: 999px;
  border: 1px solid var(--kind);
  color: var(--text-primary);
  background: color-mix(in srgb, var(--kind) 12%, transparent);
  font-size: 0.8125rem;
}
.intro {
  margin: 0.75rem 0;
}
.asked {
  margin: 0.75rem 0 0;
  padding: 0.5rem 0.75rem;
  border-radius: var(--radius);
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 0.875rem;
  white-space: pre-wrap;
}
.facts {
  display: grid;
  grid-template-columns: max-content minmax(0, 1fr);
  gap: 0.5rem 1rem;
  margin: 0 0 1rem;
  font-size: 0.875rem;
}
.facts dt {
  color: var(--text-secondary);
}
.facts dd {
  margin: 0;
  overflow-wrap: anywhere;
}
.desc {
  padding: 0.5rem 0.75rem;
  border-radius: var(--radius);
  background: var(--surface-muted);
  white-space: pre-wrap;
}
.review {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 14em), 1fr));
  gap: 0.75rem 1rem;
}
.review .wide {
  grid-column: 1 / -1;
}
.review input,
.review select {
  width: 100%;
  box-sizing: border-box;
}
.app-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid var(--border);
}
.done ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
.done li {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 0.625rem;
  align-items: center;
  padding: 0.5rem 0;
}
.done li + li {
  border-top: 1px solid var(--border);
}
.dot {
  width: 0.625rem;
  height: 0.625rem;
  border-radius: 2px;
}
.done-note {
  flex-basis: 100%;
  padding-left: 1.25rem;
  font-size: 0.875rem;
}
.status {
  padding: 0 0.5rem;
  border-radius: 999px;
  font-size: 0.75rem;
  background: var(--surface-muted);
  color: var(--text-secondary);
}
.status.approved {
  background: color-mix(in srgb, var(--verb-get) 14%, transparent);
  color: var(--verb-get);
}
.status.rejected {
  background: color-mix(in srgb, var(--danger-text) 12%, transparent);
  color: var(--danger-text);
}
.list-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 0.75rem;
}
.list-head h2 {
  margin: 0;
}
.list-head .btn-highlight {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
}
.list-head .mi {
  font-size: 1.1rem;
}
.form {
  display: flex;
  flex-direction: column;
  gap: 0.875rem;
}
.form > h2 {
  margin: 0 0 0.25rem;
}
.row {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 14em), 1fr));
  gap: 0.875rem 1rem;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  font-size: 0.875rem;
}
.field > span {
  color: var(--text-secondary);
}
.field input:not([type='file']),
.field select,
.field textarea {
  padding: 0.45rem 0.5rem;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text-primary);
  font: inherit;
}
.field input[type='file'] {
  font-size: 0.8125rem;
}
.checks {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.5rem;
}
.check {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.875rem;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 0.5rem;
}
.actions .danger {
  margin-right: auto;
}
.form h3 {
  margin: 0.75rem 0 0;
  padding-top: 1.25rem;
  border-top: 1px solid var(--border);
  font-size: 1rem;
}
.form .sub {
  margin: 0;
}
.logo-row,
.inline {
  display: flex;
  gap: 0.75rem;
  align-items: flex-end;
  flex-wrap: wrap;
  margin: 0.5rem 0;
}
.logo-row img {
  object-fit: contain;
  padding: 0.375rem;
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.form .logo-row,
.form .inline {
  margin: 0;
}
.members {
  margin: 0;
  font-size: 0.875rem;
  padding: 0;
  list-style: none;
}
.members li {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  padding: 0.25rem 0;
}
.code {
  font-family: var(--font-mono, monospace);
}
</style>
