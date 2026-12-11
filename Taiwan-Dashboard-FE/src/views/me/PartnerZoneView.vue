<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { usePageTitle } from '../../composables/usePageTitle'
import CodeBlock from '../../components/developers/CodeBlock.vue'
import { ApiError } from '../../api/client'
import {
  applyPartner,
  getMyApplications,
  getMyPartners,
  updateApplication,
  withdrawApplication,
  type ApplicationInput,
  type ApplicationStatus,
  type Partner,
  type PartnerApplication,
} from '../../api/partners'
import {
  BADGE_KINDS,
  BADGE_STYLES,
  ORG_TYPES,
  PERIODS,
  badgeColor,
  badgeFile,
  badgeLabel,
  badgeSnippet,
} from '../../lib/partners'

usePageTitle('合作夥伴專區')

const list = ref<Partner[] | null>(null)
const apps = ref<PartnerApplication[]>([])
const error = ref('')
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

const form = ref<ApplicationInput>(blank())
const agreed = ref(false)
const editing = ref<number | null>(null)
const formError = ref('')
const notice = ref('')
const busy = ref(false)
const open = computed(() =>
  apps.value.find((a) => a.status === 'pending' || a.status === 'needs_info'),
)
const showForm = computed(() => !open.value || editing.value !== null)

const STATUS: Record<ApplicationStatus, string> = {
  pending: '審核中',
  needs_info: '需要補資料',
  approved: '已通過',
  rejected: '未通過',
  withdrawn: '已撤回',
}

function edit(a: PartnerApplication) {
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
  editing.value = a.id
  formError.value = ''
  notice.value = ''
}

function cancelEdit() {
  editing.value = null
  form.value = blank()
  agreed.value = false
}

async function load() {
  try {
    ;[list.value, apps.value] = await Promise.all([getMyPartners(), getMyApplications()])
    error.value = ''
  } catch {
    error.value = '無法載入，請重新整理。'
  }
}
onMounted(load)

async function submit() {
  busy.value = true
  formError.value = ''
  try {
    const input = { ...form.value, agreed: agreed.value }
    if (editing.value !== null) {
      await updateApplication(editing.value, input)
      notice.value = '已重新送出申請。'
    } else {
      await applyPartner(input)
      notice.value = '已送出申請。'
    }
    editing.value = null
    form.value = blank()
    agreed.value = false
    await load()
  } catch (e) {
    formError.value = e instanceof ApiError ? e.message : '送出失敗，請稍後再試。'
  } finally {
    busy.value = false
  }
}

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

function showPartner(id: number) {
  const el = document.getElementById(`p-${id}`)
  el?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  el?.querySelector<HTMLElement>('h2')?.focus()
}

async function withdraw(a: PartnerApplication) {
  if (!window.confirm('確定要撤回這份申請嗎？')) return
  try {
    await withdrawApplication(a.id)
    notice.value = '已撤回申請。'
    await load()
  } catch (e) {
    formError.value = e instanceof ApiError ? e.message : '撤回失敗，請稍後再試。'
  }
}

const style = ref<Record<string, string>>({})
const popup = ref<Record<string, boolean>>({})
function styleOf(code: string) {
  return style.value[code] ?? 'light'
}
function isDark(code: string) {
  return BADGE_STYLES.find((s) => s.style === styleOf(code))?.dark ?? false
}

const stats = computed(() => {
  const partners = list.value ?? []
  return [
    {
      icon: 'verified',
      tone: 'violet',
      label: '已核發徽章',
      value: partners.reduce((n, p) => n + p.badges.filter((b) => !b.revoked_at).length, 0),
    },
    { icon: 'groups', tone: 'blue', label: '所屬組織', value: partners.length },
    {
      icon: 'schedule',
      tone: 'amber',
      label: '審核中的申請',
      value: apps.value.filter((a) => a.status === 'pending' || a.status === 'needs_info').length,
    },
    {
      icon: 'public',
      tone: 'green',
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

    <ul v-if="list" class="stats">
      <li v-for="s in stats" :key="s.label" class="card stat">
        <span class="chip mi" :class="s.tone" aria-hidden="true">{{ s.icon }}</span>
        <span>
          <span class="stat-label">{{ s.label }}</span>
          <span class="stat-value">{{ s.value }}</span>
        </span>
      </li>
    </ul>

    <section
      v-for="p in list ?? []"
      :id="`p-${p.id}`"
      :key="p.id"
      class="card panel"
      :aria-labelledby="`partner-${p.id}`"
    >
      <header class="panel-head">
        <h2 :id="`partner-${p.id}`" tabindex="-1">{{ p.name }}</h2>
        <span
          v-for="b in p.badges"
          :key="b.code"
          class="tag"
          :style="{ '--tag': badgeColor(b.kind) }"
          >{{ badgeLabel(b.kind) }}</span
        >
      </header>
      <div class="panel-body">
        <p v-if="p.badges.length === 0" class="empty">
          <span class="mi" aria-hidden="true">info</span>還沒有核發徽章。
        </p>

        <article v-for="b in p.badges" :key="b.code" class="badge-item">
          <h3 class="visually-hidden">{{ badgeLabel(b.kind) }}徽章</h3>
          <div class="badge-grid">
            <div v-if="!b.revoked_at">
              <div class="canvas" :class="isDark(b.code) ? 'dark' : 'light'">
                <img
                  :src="badgeFile(b.kind, styleOf(b.code))"
                  :alt="`${badgeLabel(b.kind)}｜臺灣儀表板`"
                  width="180"
                  height="28"
                />
              </div>
              <div class="styles" role="group" aria-label="徽章樣式">
                <button
                  v-for="s in BADGE_STYLES"
                  :key="s.style"
                  type="button"
                  :class="{ on: styleOf(b.code) === s.style }"
                  :aria-pressed="styleOf(b.code) === s.style"
                  @click="style[b.code] = s.style"
                >
                  {{ s.label.replace('版', '') }}
                </button>
              </div>
            </div>
            <div>
              <dl>
                <dt>代碼</dt>
                <dd>
                  <span class="code">{{ b.code }}</span>
                  <button type="button" class="link" @click="copyCode(b.code)">
                    {{ copied === b.code ? '已複製' : '複製' }}
                  </button>
                </dd>
                <dt>類別</dt>
                <dd>{{ badgeLabel(b.kind) }}</dd>
                <dt>核發日期</dt>
                <dd>{{ day(b.issued_at) }}</dd>
                <template v-if="b.revoked_at">
                  <dt>收回日期</dt>
                  <dd>{{ day(b.revoked_at) }}</dd>
                </template>
                <dt>狀態</dt>
                <dd>
                  <span class="state" :class="b.revoked_at ? 'off' : 'ok'">{{
                    b.revoked_at ? '已收回' : '有效'
                  }}</span>
                </dd>
              </dl>
              <div class="actions">
                <a
                  v-if="!b.revoked_at"
                  class="btn primary"
                  :href="badgeFile(b.kind, styleOf(b.code))"
                  download
                  ><span class="mi" aria-hidden="true">download</span>下載 SVG</a
                >
                <a class="btn" :href="`/partners/badge/${b.code}`" target="_blank" rel="noopener"
                  ><span class="mi" aria-hidden="true">open_in_new</span>認證頁</a
                >
              </div>
            </div>
          </div>

          <div v-if="!b.revoked_at" class="embed">
            <div class="embed-head">
              <h4>嵌入程式碼</h4>
              <div class="seg" role="group" aria-label="點徽章時">
                <button
                  type="button"
                  :class="{ on: popup[b.code] !== false }"
                  :aria-pressed="popup[b.code] !== false"
                  @click="popup[b.code] = true"
                >
                  開小視窗
                </button>
                <button
                  type="button"
                  :class="{ on: popup[b.code] === false }"
                  :aria-pressed="popup[b.code] === false"
                  @click="popup[b.code] = false"
                >
                  開新分頁
                </button>
              </div>
            </div>
            <CodeBlock
              :code="badgeSnippet(b.code, b.kind, popup[b.code] !== false, p.name)"
              label="HTML"
            />
            <p class="hint">把 src 換成你放徽章檔案的位置。寬 180、高 28 像素，不要更改。</p>
          </div>
          <p v-else class="empty">
            <span class="mi" aria-hidden="true">info</span>這個徽章已經收回，請從網站上移除。
          </p>
        </article>
      </div>
    </section>

    <section v-if="list" class="card panel" aria-labelledby="apply-title">
      <header class="panel-head">
        <h2 id="apply-title">{{ editing !== null ? '修改申請' : '申請成為合作夥伴' }}</h2>
        <small>送出後我們會寄信跟你聯絡</small>
      </header>

      <div v-if="open && editing === null" class="panel-body">
        <div class="waiting" :class="open.status">
          <template v-if="open.status === 'needs_info'">
            <strong>「{{ open.name }}」的申請需要補充資料</strong>
            <p class="ask">{{ open.review_note }}</p>
            <div class="actions">
              <button type="button" class="btn primary" @click="edit(open)">修改申請</button>
              <button type="button" class="btn" @click="withdraw(open)">撤回申請</button>
            </div>
          </template>
          <template v-else>
            <strong>「{{ open.name }}」的申請正在審核</strong>
            <p>{{ day(open.updated_at ?? open.created_at) }} 送出</p>
            <div class="actions">
              <button type="button" class="btn" @click="edit(open)">修改申請</button>
              <button type="button" class="btn" @click="withdraw(open)">撤回申請</button>
            </div>
          </template>
        </div>
      </div>

      <form v-if="showForm" @submit.prevent="submit">
        <div class="panel-body form">
          <h3 class="sec">關於你們</h3>
          <label class="field">
            <span>身分</span>
            <select v-model="form.org_type">
              <option v-for="o in ORG_TYPES" :key="o.value" :value="o.value">{{ o.label }}</option>
            </select>
          </label>
          <label class="field">
            <span>名稱</span>
            <input v-model="form.name" type="text" maxlength="60" required />
          </label>
          <label class="field">
            <span>網站</span>
            <input v-model="form.url" type="url" maxlength="200" required />
          </label>
          <label class="field">
            <span
              >介紹<small aria-hidden="true">{{ form.intro.length }} / 300</small></span
            >
            <input
              v-model="form.intro"
              type="text"
              maxlength="300"
              placeholder="一兩句話就好"
              required
            />
          </label>

          <h3 class="sec">聯絡人</h3>
          <label class="field">
            <span>姓名</span>
            <input
              v-model="form.contact_name"
              type="text"
              maxlength="60"
              autocomplete="name"
              required
            />
          </label>
          <label class="field">
            <span>職稱<em>選填</em></span>
            <input
              v-model="form.contact_title"
              type="text"
              maxlength="60"
              autocomplete="organization-title"
            />
          </label>
          <label class="field">
            <span>電話<em>選填</em></span>
            <input v-model="form.contact_phone" type="tel" maxlength="30" autocomplete="tel" />
          </label>
          <label class="field">
            <span>會放徽章的網址<em>選填</em></span>
            <input v-model="form.badge_url" type="url" maxlength="200" placeholder="https://" />
          </label>
          <p class="hint full">通知會寄到你登入帳號的 Email。</p>

          <h3 class="sec">想怎麼合作</h3>
          <fieldset class="kinds full">
            <legend class="visually-hidden">合作類別</legend>
            <label
              v-for="k in BADGE_KINDS"
              :key="k.kind"
              class="kind"
              :class="{ on: form.kind === k.kind }"
            >
              <input v-model="form.kind" type="radio" name="kind" :value="k.kind" />
              <span>
                <strong>{{ k.label }}</strong>
                <small>{{ k.short }}</small>
              </span>
            </label>
          </fieldset>
          <label class="field full">
            <span
              >可以提供的內容<small aria-hidden="true"
                >{{ form.description.length }} / 1000</small
              ></span
            >
            <textarea
              v-model="form.description"
              rows="4"
              maxlength="1000"
              placeholder="例如哪些資料、多少雲端額度"
              required
            ></textarea>
          </label>
          <label class="field full">
            <span
              ><span>想要的回饋<em>選填</em></span
              ><small aria-hidden="true">{{ form.wants.length }} / 1000</small></span
            >
            <textarea v-model="form.wants" rows="2" maxlength="1000"></textarea>
          </label>
          <label class="field">
            <span>合作期間</span>
            <select v-model="form.period">
              <option v-for="pe in PERIODS" :key="pe.value" :value="pe.value">
                {{ pe.label }}
              </option>
            </select>
          </label>
          <label class="field">
            <span>預計開始<em>選填</em></span>
            <input v-model="form.start_month" type="month" />
          </label>
          <p v-if="formError" class="notice bad full" role="alert">{{ formError }}</p>
        </div>
        <div class="panel-foot">
          <div class="checks">
            <label class="check">
              <input v-model="form.listed" type="checkbox" />通過後列在本站的合作夥伴頁
            </label>
            <label class="check">
              <input v-model="agreed" type="checkbox" required />我已閱讀<RouterLink
                to="/partners/badge"
                target="_blank"
                >徽章使用規範</RouterLink
              >
            </label>
          </div>
          <div class="actions">
            <button v-if="editing !== null" type="button" class="btn" @click="cancelEdit">
              取消
            </button>
            <button type="submit" class="btn primary" :disabled="busy">
              {{ editing !== null ? '重新送出' : '送出申請' }}
            </button>
          </div>
        </div>
      </form>
    </section>

    <section v-if="apps.length" class="card panel" aria-labelledby="history-title">
      <header class="panel-head">
        <h2 id="history-title">申請紀錄</h2>
      </header>
      <ul class="history">
        <li v-for="a in apps" :key="a.id">
          <span class="dot" :style="{ background: badgeColor(a.kind) }" aria-hidden="true"></span>
          <div class="item">
            <div class="item-top">
              <strong>{{ a.name }}</strong>
              <span class="status" :class="a.status">{{ STATUS[a.status] }}</span>
            </div>
            <small>
              {{ badgeLabel(a.kind) }}・{{ day(a.created_at) }} 送出<template
                v-if="a.status === 'approved' && a.reviewed_at"
                >・{{ day(a.reviewed_at) }} 核發</template
              >
            </small>
            <div v-if="a.status === 'approved' && a.badge_code" class="issued">
              <span class="code">{{ a.badge_code }}</span>
              <div class="actions">
                <button type="button" class="btn" @click="copyCode(a.badge_code)">
                  {{ copied === a.badge_code ? '已複製' : '複製代碼' }}
                </button>
                <button
                  v-if="a.partner_id"
                  type="button"
                  class="btn"
                  @click="showPartner(a.partner_id)"
                >
                  查看徽章
                </button>
              </div>
            </div>
            <p v-if="a.review_note" class="note">{{ a.review_note }}</p>
            <button
              v-if="a.status === 'pending' || a.status === 'needs_info'"
              type="button"
              class="btn withdraw"
              @click="withdraw(a)"
            >
              撤回申請
            </button>
          </div>
        </li>
      </ul>
    </section>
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
.card {
  box-shadow: var(--shadow);
  border-radius: 0.625rem;
}
.stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(9.5em, 1fr));
  gap: 0.875rem;
  margin: 0 0 1.5rem;
  padding: 0;
  list-style: none;
}
.stat {
  display: flex;
  gap: 0.875rem;
  align-items: center;
  padding: 1.125rem 1.25rem;
}
.chip {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 2.625rem;
  height: 2.625rem;
  border-radius: 0.5rem;
  font-size: 1.375rem;
}
.chip.violet {
  color: var(--violet);
  background: color-mix(in srgb, var(--violet) 14%, transparent);
}
.chip.blue {
  color: var(--blue);
  background: color-mix(in srgb, var(--blue) 14%, transparent);
}
.chip.amber {
  color: var(--amber);
  background: color-mix(in srgb, var(--amber) 14%, transparent);
}
.chip.green {
  color: var(--green);
  background: color-mix(in srgb, var(--green) 14%, transparent);
}
.stat-label {
  display: block;
  font-size: 0.8125rem;
  color: var(--text-secondary);
}
.stat-value {
  display: block;
  margin-top: 0.125rem;
  font-size: 1.25rem;
  font-weight: 700;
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
.panel-foot {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  align-items: center;
  justify-content: space-between;
  padding: 1.125rem 1.5rem;
  border-top: 1px solid var(--border);
}
.tag {
  padding: 0.125rem 0.625rem;
  border-radius: 0.25rem;
  font-size: 0.8125rem;
  color: color-mix(in srgb, var(--tag) 65%, var(--text-primary));
  background: color-mix(in srgb, var(--tag) 18%, transparent);
}
.empty {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  margin: 0;
  padding: 0.75rem 1rem;
  border-radius: 0.5rem;
  color: var(--amber);
  background: color-mix(in srgb, var(--amber) 12%, transparent);
}
.badge-item + .badge-item {
  margin-top: 1.5rem;
  padding-top: 1.5rem;
  border-top: 1px solid var(--border);
}
.badge-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1.75rem;
}
@media (min-width: 50em) {
  .badge-grid {
    grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr);
  }
}
.canvas {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 12.5rem;
  border: 1px solid var(--border);
  border-radius: 0.5rem;
}
.canvas.light {
  background: #ffffff;
}
.canvas.dark {
  background: #0d0f12;
}
.canvas img {
  width: 17.5rem;
  height: auto;
  max-width: 80%;
}
.styles {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.5rem;
  margin-top: 0.75rem;
}
.styles button,
.seg button {
  padding: 0.5rem 0;
  border: 1px solid var(--border);
  border-radius: 0.375rem;
  background: var(--surface);
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.875rem;
  cursor: pointer;
}
.styles button.on {
  border-color: var(--accent);
  color: var(--accent);
  background: var(--accent-soft);
}
dl {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 0.875rem 1.5rem;
  margin: 0;
  font-size: 0.9375rem;
}
dt {
  color: var(--text-secondary);
}
dd {
  margin: 0;
  overflow-wrap: anywhere;
}
.code {
  font-family: var(--font-mono, monospace);
  letter-spacing: 0.04em;
}
.link {
  margin-left: 0.5rem;
  padding: 0;
  border: 0;
  background: none;
  color: var(--accent);
  font: inherit;
  font-size: 0.8125rem;
  cursor: pointer;
}
.state {
  padding: 0.125rem 0.625rem;
  border-radius: 0.25rem;
  font-size: 0.8125rem;
}
.state.ok {
  color: var(--green);
  background: color-mix(in srgb, var(--green) 14%, transparent);
}
.state.off {
  color: var(--danger-text);
  background: color-mix(in srgb, var(--danger-text) 12%, transparent);
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.625rem;
}
dl + .actions {
  margin-top: 1.5rem;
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
.btn:disabled {
  opacity: 0.6;
  cursor: default;
}
.embed {
  margin-top: 1.5rem;
  padding-top: 1.25rem;
  border-top: 1px dashed var(--border);
}
.embed-head {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 0.75rem;
}
.embed-head h4 {
  margin: 0;
  font-size: 0.9375rem;
}
.seg {
  display: inline-flex;
  gap: 0.25rem;
  padding: 0.1875rem;
  border-radius: 0.375rem;
  background: var(--surface-muted);
}
.seg button {
  padding: 0.3rem 0.875rem;
  border: 0;
  background: transparent;
  font-size: 0.8125rem;
}
.seg button.on {
  background: var(--surface);
  color: var(--accent);
  box-shadow: var(--shadow);
}
.hint {
  margin: 0.5rem 0 0;
  color: var(--text-muted);
  font-size: 0.8125rem;
}
.form {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1.125rem 1.5rem;
}
@media (min-width: 45em) {
  .form {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
.form .sec,
.form .full {
  grid-column: 1 / -1;
}
.form .hint {
  margin-top: -0.5rem;
}
.sec {
  margin: 0.5rem 0 0;
  padding-bottom: 0.5rem;
  border-bottom: 1px solid var(--border);
  color: var(--text-muted);
  font-size: 0.8125rem;
  font-weight: 400;
  letter-spacing: 0.08em;
}
.sec:first-child {
  margin-top: 0;
}
.field {
  display: grid;
  gap: 0.375rem;
  font-size: 0.8125rem;
  color: var(--text-secondary);
}
.field > span {
  display: flex;
  justify-content: space-between;
}
.field small,
.field em {
  color: var(--text-muted);
  font-style: normal;
}
.field em {
  margin-left: 0.5rem;
}
.field input,
.field textarea,
.field select {
  width: 100%;
  box-sizing: border-box;
  padding: 0.5625rem 0.75rem;
  border: 1px solid var(--border-strong);
  border-radius: 0.375rem;
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
  font-size: 0.9375rem;
}
.field input:focus,
.field textarea:focus,
.field select:focus {
  border-color: var(--accent);
  outline: none;
  box-shadow: 0 0 0 0.1875rem var(--accent-soft);
}
.kinds {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(12em, 1fr));
  gap: 0.875rem;
  margin: 0;
  padding: 0;
  border: 0;
}
.kind {
  display: flex;
  gap: 0.75rem;
  align-items: flex-start;
  padding: 1rem;
  border: 1px solid var(--border-strong);
  border-radius: 0.5rem;
  cursor: pointer;
}
.kind.on {
  border-color: var(--accent);
  box-shadow: 0 0 0 1px var(--accent);
}
.kind input {
  margin: 0.2rem 0 0;
  accent-color: var(--accent);
}
.kind strong {
  display: block;
  font-size: 0.9375rem;
}
.kind small {
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.checks {
  display: grid;
  gap: 0.5rem;
}
.check {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  font-size: 0.875rem;
  color: var(--text-secondary);
}
.check input {
  accent-color: var(--accent);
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
.history {
  margin: 0;
  padding: 0;
  list-style: none;
}
.history li {
  display: flex;
  gap: 0.75rem;
  align-items: flex-start;
  padding: 1rem 1.5rem;
}
.history li + li {
  border-top: 1px solid var(--border);
}
.dot {
  flex: none;
  width: 0.625rem;
  height: 0.625rem;
  margin-top: 0.45rem;
  border-radius: 50%;
}
.item {
  flex: 1;
  min-width: 0;
}
.item-top {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  justify-content: space-between;
}
.item small {
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.issued {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: center;
  justify-content: space-between;
  margin-top: 0.75rem;
  padding: 0.625rem 0.875rem;
  border-radius: 0.375rem;
  background: var(--surface-muted);
}
.issued .btn {
  padding: 0.3rem 0.75rem;
  font-size: 0.8125rem;
}
.withdraw {
  margin-top: 0.5rem;
  padding: 0.3rem 0.75rem;
  font-size: 0.8125rem;
}
.note {
  margin: 0.375rem 0 0;
  padding-left: 0.5rem;
  border-left: 2px solid var(--border-strong);
  color: var(--text-secondary);
  font-size: 0.875rem;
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
</style>
