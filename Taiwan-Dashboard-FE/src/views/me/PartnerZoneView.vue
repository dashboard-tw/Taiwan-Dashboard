<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import './me.css'
import { ask } from '../../lib/ask'
import { computed, onMounted, ref } from 'vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { ApiError } from '../../api/client'
import WelcomeCard from '../../components/me/WelcomeCard.vue'
import PartnerApplyDialog from '../../components/PartnerApplyDialog.vue'
import {
  getMyApplications,
  getMyPartners,
  withdrawApplication,
  type ApplicationStatus,
  type Partner,
  type PartnerApplication,
} from '../../api/partners'
import { PERIODS, badgeColor, badgeFile, badgeLabel } from '../../lib/partners'
import { useRouter } from 'vue-router'
import { setMyPartners } from '../../composables/useMyBadges'
import { useAuth } from '../../stores/auth'

usePageTitle('合作夥伴專區')

const list = ref<Partner[] | null>(null)
const apps = ref<PartnerApplication[]>([])
const error = ref('')
const notice = ref('')
const formError = ref('')
const dialogOpen = ref(false)
const dialogApp = ref<PartnerApplication | null>(null)
const open = computed(() =>
  apps.value.find((a) => a.status === 'pending' || a.status === 'needs_info'),
)

function startApply(a?: PartnerApplication) {
  dialogApp.value = a ?? null
  notice.value = ''
  dialogOpen.value = true
}
async function saved(msg: string) {
  notice.value = msg
  await load()
}

const latest = computed(() => apps.value[0] ?? null)
const STAGES = ['送出', '審核', '核發']
function stageState(a: PartnerApplication, i: number) {
  if (a.status === 'rejected' && i === 1) return 'bad'
  const n = a.status === 'approved' ? 3 : 1
  if (i < n) return 'done'
  if (i === n && a.status !== 'withdrawn') return 'now'
  return ''
}
function periodLabel(v: string) {
  return PERIODS.find((p) => p.value === v)?.label ?? '—'
}

const isNew = computed(() => !!list.value && list.value.length === 0 && apps.value.length === 0)

const STATUS: Record<ApplicationStatus, string> = {
  pending: '審核中',
  needs_info: '需要補資料',
  approved: '已通過',
  rejected: '未通過',
  withdrawn: '已撤回',
}

async function load() {
  try {
    ;[list.value, apps.value] = await Promise.all([getMyPartners(), getMyApplications()])
    if (auth.me) setMyPartners(list.value, auth.me.id)
    error.value = ''
  } catch {
    error.value = '無法載入，請重新整理。'
  }
}
onMounted(load)

const copied = ref('')

async function copyCode(code: string) {
  try {
    await navigator.clipboard.writeText(code)
    copied.value = code
    setTimeout(() => {
      if (copied.value === code) copied.value = ''
    }, 2000)
  } catch {
    formError.value = '無法複製，請手動選取代碼。'
  }
}

const router = useRouter()
const auth = useAuth()
function showBadge(code: string) {
  void router.push({ name: 'partner-badges', query: { code } })
}

async function withdraw(a: PartnerApplication) {
  if (!(await ask({ title: '撤回這份申請？', confirm: '撤回' }))) return
  try {
    await withdrawApplication(a.id)
    notice.value = '已撤回申請。'
    await load()
  } catch (e) {
    formError.value = e instanceof ApiError ? e.message : '撤回失敗，請稍後再試。'
  }
}

const stats = computed(() => {
  const partners = list.value ?? []
  return [
    {
      icon: 'verified',
      label: '已核發徽章',
      value: partners.reduce((n, p) => n + p.badges.filter((b) => !b.revoked_at).length, 0),
    },
    { icon: 'groups', label: '所屬組織', value: partners.length },
    {
      icon: 'schedule',
      label: '審核中的申請',
      value: apps.value.filter((a) => a.status === 'pending' || a.status === 'needs_info').length,
    },
    {
      icon: 'public',
      label: '列在合作夥伴頁',
      value: partners.filter((p) => p.listed).length,
    },
  ]
})

function day(iso: string) {
  return new Date(iso).toLocaleDateString('sv-SE', { timeZone: 'Asia/Taipei' })
}
</script>

<template>
  <div class="page">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">handshake</span>合作夥伴專區</h1>
      <div class="tools">
        <RouterLink to="/partners/badge">徽章使用規範</RouterLink>
      </div>
    </div>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
    <p v-else-if="!list" class="muted wait">載入中…</p>
    <p v-if="notice" class="notice" role="status">{{ notice }}</p>
    <p v-if="formError" class="notice bad" role="alert">{{ formError }}</p>

    <WelcomeCard
      v-if="isNew"
      title="還沒成為合作夥伴"
      :steps="['填寫申請', '等待審核', '拿到徽章']"
    >
      <template #art>
        <div class="ill-page">
          <span class="ill-org mi">handshake</span>
          <span class="ill-line w60"></span>
          <span class="ill-line w90"></span>
          <span class="ill-line w75"></span>
        </div>
        <div class="ill-badges">
          <img :src="badgeFile('data', 'dark')" alt="" width="180" height="28" />
          <img :src="badgeFile('tech', 'dark')" alt="" width="180" height="28" />
          <img :src="badgeFile('ops', 'dark')" alt="" width="180" height="28" />
        </div>
      </template>
      <span>送出申請，審核通過後會拿到合作夥伴徽章。</span>
      <span>我們會寄信跟你聯絡。</span>
      <template #actions>
        <button type="button" class="btn-highlight glow" @click="startApply()">
          開始申請<span class="mi" aria-hidden="true">arrow_forward</span>
        </button>
        <RouterLink to="/about/partners" class="welcome-doc">看看現在的合作夥伴</RouterLink>
      </template>
    </WelcomeCard>

    <ul v-if="list && !isNew" class="me stats">
      <li v-for="(s, i) in stats" :key="s.label" class="stat" :class="`tone-${i + 1}`">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">{{ s.icon }}</span
          >{{ s.label }}</span
        >
        <span class="stat-value">{{ s.value }}</span>
      </li>
    </ul>

    <div v-if="list && !isNew" class="layout">
      <div class="side" :class="{ solo: !apps.length }">
        <section class="card panel" aria-labelledby="apply-title">
          <header class="panel-head">
            <h2 id="apply-title">申請成為合作夥伴</h2>
            <small>送出後我們會寄信跟你聯絡</small>
          </header>

          <div v-if="open" class="panel-body">
            <div class="waiting" :class="open.status">
              <template v-if="open.status === 'needs_info'">
                <strong>「{{ open.name }}」的申請需要補充資料</strong>
                <p class="ask">{{ open.review_note }}</p>
                <div class="actions">
                  <button type="button" class="btn primary" @click="startApply(open)">
                    修改申請
                  </button>
                  <button type="button" class="btn warn" @click="withdraw(open)">撤回申請</button>
                </div>
              </template>
              <template v-else>
                <strong>「{{ open.name }}」的申請正在審核</strong>
                <p>{{ day(open.updated_at ?? open.created_at) }} 送出</p>
                <div class="actions">
                  <button type="button" class="btn edit" @click="startApply(open)">修改申請</button>
                  <button type="button" class="btn warn" @click="withdraw(open)">撤回申請</button>
                </div>
              </template>
            </div>
          </div>

          <div v-else class="panel-body start">
            <p>填寫合作方式和聯絡人。</p>
            <button type="button" class="btn primary glow" @click="startApply()">
              <span class="mi" aria-hidden="true">handshake</span>開始申請
            </button>
          </div>
        </section>
        <section v-if="latest" class="card panel" aria-labelledby="progress-title">
          <header class="panel-head">
            <h2 id="progress-title">最近一筆申請</h2>
            <span class="status" :class="latest.status">{{ STATUS[latest.status] }}</span>
          </header>
          <div class="panel-body">
            <strong class="latest-name">{{ latest.name }}</strong>
            <ol class="track" :aria-label="`${latest.name}的進度`">
              <li v-for="(t, i) in STAGES" :key="t" :class="stageState(latest, i)">
                <span class="pip" aria-hidden="true"
                  ><span v-if="stageState(latest, i) === 'done'" class="mi">check</span
                  ><span v-else-if="stageState(latest, i) === 'bad'" class="mi">priority_high</span
                  ><template v-else>{{ i + 1 }}</template></span
                >{{ t
                }}<span v-if="stageState(latest, i) === 'now'" class="visually-hidden"
                  >，目前在這一步</span
                >
              </li>
            </ol>
            <p class="muted-line">
              {{ day(latest.created_at) }} 送出<template v-if="latest.reviewed_at"
                >・{{ day(latest.reviewed_at) }} 審核</template
              >
            </p>
          </div>
        </section>
      </div>
      <section v-if="apps.length" class="card panel main" aria-labelledby="history-title">
        <header class="panel-head">
          <h2 id="history-title">申請紀錄</h2>
        </header>
        <table class="history">
          <thead>
            <tr>
              <th scope="col">名稱</th>
              <th scope="col">類別</th>
              <th scope="col">期間</th>
              <th scope="col">送出</th>
              <th scope="col">狀態</th>
              <th scope="col">審核意見</th>
              <th scope="col"><span class="visually-hidden">操作</span></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="a in apps" :key="a.id">
              <th scope="row">
                <span
                  class="dot"
                  :style="{ background: badgeColor(a.kind) }"
                  aria-hidden="true"
                ></span
                >{{ a.name }}
              </th>
              <td data-label="類別">{{ badgeLabel(a.kind) }}</td>
              <td data-label="期間">{{ periodLabel(a.period) }}</td>
              <td data-label="送出">{{ day(a.created_at) }}</td>
              <td data-label="狀態">
                <span class="status" :class="a.status">{{ STATUS[a.status] }}</span>
              </td>
              <td data-label="審核意見" class="note-cell">{{ a.review_note || '—' }}</td>
              <td class="row-actions">
                <template v-if="a.status === 'approved' && a.badge_code">
                  <button type="button" class="btn" @click="copyCode(a.badge_code)">
                    {{ copied === a.badge_code ? '已複製' : '複製代碼' }}
                  </button>
                  <button type="button" class="btn" @click="showBadge(a.badge_code)">
                    查看徽章
                  </button>
                </template>
              </td>
            </tr>
          </tbody>
        </table>
      </section>
    </div>

    <PartnerApplyDialog
      :open="dialogOpen"
      :application="dialogApp"
      @close="dialogOpen = false"
      @saved="saved"
    />
  </div>
</template>

<style scoped>
.page {
  --shadow: 0 0.2rem 0.75rem rgb(34 48 62 / 8%);
  --violet: #6b4fc8;
  --blue: var(--accent);
  --amber: #b86e00;
  --green: var(--verb-get);
}
@media (prefers-color-scheme: dark) {
  :root:not([data-theme='light']) .page {
    --shadow: 0 0 0 1px var(--border);
    --violet: #b4a3f5;
    --amber: #f0a43c;
  }
}
:root[data-theme='dark'] .page {
  --shadow: 0 0 0 1px var(--border);
  --violet: #b4a3f5;
  --amber: #f0a43c;
}
.ill-page,
.ill-badges {
  position: absolute;
  display: flex;
  flex-direction: column;
  border-radius: 14px;
}
.ill-page {
  top: 0;
  left: 0;
  gap: 0.55rem;
  width: 14rem;
  padding: 1rem 1.1rem 1.2rem;
  border: 1px solid var(--border);
  background: var(--bg);
}
.ill-org {
  display: grid;
  place-items: center;
  width: 2.2rem;
  height: 2.2rem;
  margin-bottom: 0.2rem;
  border-radius: 10px;
  background: color-mix(in srgb, #5a9cf8 22%, transparent);
  color: #8db8fa;
  font-size: 1.2rem !important;
}
.ill-line {
  height: 0.45rem;
  border-radius: 4px;
  background: var(--surface-muted);
}
.w60 {
  width: 60%;
}
.w75 {
  width: 75%;
}
.w90 {
  width: 90%;
}
.ill-badges {
  right: 0;
  bottom: 0;
  gap: 0.6rem;
  padding: 1rem 1.1rem;
  border: 1px solid color-mix(in srgb, #5a9cf8 55%, transparent);
  background: linear-gradient(
    150deg,
    color-mix(in srgb, #5a9cf8 18%, var(--surface)),
    var(--surface) 70%
  );
  box-shadow: 0 20px 40px -18px rgb(0 0 0 / 70%);
}
.ill-badges img {
  display: block;
  width: 10rem;
  height: auto;
}
@media (max-width: 30em) {
  .ill-page {
    width: 12rem;
  }
  .ill-badges img {
    width: 8.5rem;
  }
}
.card {
  box-shadow: var(--shadow);
  border-radius: 0.625rem;
}
.stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 1.5rem;
  margin: 0 0 1.5rem;
  padding: 0;
  list-style: none;
}
@media (max-width: 47.4375em) {
  .stats {
    grid-template-columns: 1fr 1fr;
  }
}
.panel {
  margin-bottom: 1.5rem;
}
.panel-head {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1rem;
  align-items: center;
  justify-content: space-between;
  padding: 1.125rem 1.5rem;
  border-bottom: 1px solid var(--border);
}
.panel-head h2 {
  margin: 0;
  font-size: 1.0625rem;
}
.panel-head small {
  color: var(--text-muted);
}
.panel-body {
  padding: 1.5rem;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.625rem;
}
.btn {
  display: inline-flex;
  gap: 0.375rem;
  align-items: center;
  padding: 0.5rem 1.125rem;
  border: 1px solid var(--border-strong);
  border-radius: 0.375rem;
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.9375rem;
  text-decoration: none;
  cursor: pointer;
}
.btn .mi {
  font-size: 1.125rem;
}
.btn.primary {
  border-color: var(--accent-strong);
  background: var(--accent-strong);
  color: #ffffff;
  box-shadow: 0 0.125rem 0.375rem color-mix(in srgb, var(--accent-strong) 35%, transparent);
}
.btn:hover:not(:disabled) {
  opacity: 0.85;
}
.btn.edit {
  --btn-tone: var(--accent);
}
.btn.warn {
  --btn-tone: #c98a1e;
}
.btn:is(.edit, .warn) {
  border-color: color-mix(in srgb, var(--btn-tone) 45%, transparent);
  color: var(--btn-tone);
}
.btn:is(.edit, .warn):hover:not(:disabled) {
  border-color: var(--btn-tone);
  background: color-mix(in srgb, var(--btn-tone) 12%, transparent);
  opacity: 1;
}
.btn:disabled {
  opacity: 0.6;
  cursor: default;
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
  color: var(--text-secondary);
}
.waiting {
  padding: 1rem 1.125rem;
  border-radius: 0.5rem;
  background: var(--accent-soft);
}
.waiting.needs_info {
  border: 1px solid var(--accent);
}
.waiting p {
  margin: 0.375rem 0 0.75rem;
  color: var(--text-secondary);
}
.waiting .ask {
  color: var(--text-primary);
  white-space: pre-wrap;
}
.layout {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: 1.5rem;
  margin-bottom: 1.5rem;
}
.layout .panel {
  margin: 0;
}
.side {
  display: flex;
  grid-column: span 4;
  flex-direction: column;
  gap: 1.5rem;
}
.side > :last-child {
  flex: 1;
}
.side.solo,
.main {
  grid-column: 1 / -1;
}
.side:not(.solo) + .main {
  grid-column: span 8;
}
@media (max-width: 75em) {
  .side,
  .side:not(.solo) + .main {
    grid-column: 1 / -1;
  }
}
@media (max-width: 47.4375em) {
  .layout {
    grid-template-columns: minmax(0, 1fr);
  }
  .layout > *,
  .side:not(.solo) + .main {
    grid-column: 1 / -1;
  }
}
.latest-name {
  display: block;
  font-size: 1rem;
}
.muted-line {
  margin: 0;
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.track {
  display: flex;
  margin: 1rem 0 0.75rem;
  padding: 0;
  list-style: none;
}
.track li {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 0.45rem;
  align-items: center;
  color: var(--text-secondary);
  font-size: 0.8rem;
}
.track li:not(:last-child)::after {
  position: absolute;
  top: calc(0.8rem - 1.5px);
  left: calc(50% + 1.05rem);
  right: calc(-50% + 1.05rem);
  height: 3px;
  border-radius: 2px;
  background: var(--border);
  content: '';
}
.track li.done:not(:last-child)::after {
  background: var(--accent);
}
.track .pip {
  display: grid;
  place-items: center;
  width: 1.6rem;
  height: 1.6rem;
  border: 2px solid var(--border);
  border-radius: 50%;
  background: var(--surface);
  font-size: 0.78rem;
  font-weight: 600;
}
.track .pip .mi {
  font-size: 1rem;
}
.track .done .pip {
  border-color: var(--accent);
  background: var(--accent);
  color: #fff;
}
.track .now {
  color: var(--text-primary);
  font-weight: 600;
}
.track .now .pip {
  border-color: var(--accent);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--accent) 25%, transparent);
  color: var(--accent);
}
.track .bad {
  color: var(--danger-text);
  font-weight: 600;
}
.track .bad .pip {
  border-color: var(--danger-text);
  background: var(--danger-text);
  color: #fff;
}
.history {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.875rem;
}
.history th,
.history td {
  padding: 0.75rem 1rem;
  border-bottom: 1px solid var(--border);
  text-align: left;
  vertical-align: middle;
}
.history th:first-child,
.history td:first-child {
  padding-left: 1.5rem;
}
.history th:last-child,
.history td:last-child {
  padding-right: 1.5rem;
}
.history thead th {
  color: var(--text-secondary);
  font-size: 0.8125rem;
  font-weight: 400;
  white-space: nowrap;
}
.history tbody tr:last-child > * {
  border-bottom: 0;
}
.history tbody th {
  font-weight: 600;
  white-space: nowrap;
}
.history td {
  white-space: nowrap;
}
.history .note-cell {
  max-width: 16rem;
  overflow: hidden;
  color: var(--text-secondary);
  text-overflow: ellipsis;
}
.row-actions {
  text-align: right !important;
}
.row-actions .btn {
  margin-left: 0.5rem;
  padding: 0.3rem 0.75rem;
  font-size: 0.8125rem;
}
.dot {
  display: inline-block;
  width: 0.625rem;
  height: 0.625rem;
  margin-right: 0.5rem;
  border-radius: 50%;
}
@media (max-width: 47.4375em) {
  .history thead {
    display: none;
  }
  .history,
  .history tbody,
  .history tr {
    display: block;
  }
  .history tr {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.5rem 1rem;
    padding: 1rem 1.25rem;
    border-bottom: 1px solid var(--border);
  }
  .history tbody tr:last-child {
    border-bottom: 0;
  }
  .history tr > * {
    padding: 0 !important;
    border: 0 !important;
  }
  .history tbody th {
    grid-column: 1 / -1;
  }
  .history td[data-label]::before {
    display: block;
    margin-bottom: 0.125rem;
    color: var(--text-secondary);
    font-size: 0.75rem;
    content: attr(data-label);
  }
  .history .note-cell {
    grid-column: 1 / -1;
    max-width: none;
    white-space: normal;
  }
  .row-actions {
    grid-column: 1 / -1;
  }
  .row-actions:not(:has(button)) {
    display: none;
  }
}
.status {
  flex: none;
  padding: 0.125rem 0.625rem;
  border-radius: 0.25rem;
  font-size: 0.8125rem;
  background: var(--surface-muted);
  color: var(--text-secondary);
}
.status.pending,
.status.needs_info {
  background: var(--accent-soft);
  color: var(--accent);
}
.status.approved {
  background: color-mix(in srgb, var(--green) 14%, transparent);
  color: var(--green);
}
.status.rejected {
  background: color-mix(in srgb, var(--danger-text) 12%, transparent);
  color: var(--danger-text);
}
.wait {
  min-height: 10rem;
}
.glow {
  position: relative;
  overflow: hidden;
  isolation: isolate;
  animation: glow-pulse 3s ease-in-out infinite;
}
.glow::after {
  content: '';
  position: absolute;
  inset: 0;
  z-index: -1;
  background: linear-gradient(105deg, transparent 30%, rgb(255 255 255 / 35%) 50%, transparent 70%);
  transform: translateX(-120%);
  animation: glow-sweep 3s ease-in-out infinite;
  pointer-events: none;
}
@keyframes glow-pulse {
  0%,
  60%,
  100% {
    box-shadow: 0 0 0 0 color-mix(in srgb, var(--accent) 0%, transparent);
  }
  30% {
    box-shadow: 0 0 1.1rem 0.15rem color-mix(in srgb, var(--accent) 55%, transparent);
  }
}
@keyframes glow-sweep {
  0% {
    transform: translateX(-120%);
  }
  40%,
  100% {
    transform: translateX(120%);
  }
}
@media (prefers-reduced-motion: reduce) {
  .glow,
  .glow::after {
    animation: none;
  }
}
</style>
