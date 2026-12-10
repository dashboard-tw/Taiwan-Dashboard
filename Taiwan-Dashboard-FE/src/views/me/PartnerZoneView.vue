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
  withdrawApplication,
  type ApplicationInput,
  type ApplicationStatus,
  type Partner,
  type PartnerApplication,
} from '../../api/partners'
import {
  BADGE_KINDS,
  BADGE_STYLES,
  badgeColor,
  badgeFile,
  badgeLabel,
  badgeSnippet,
} from '../../lib/partners'

usePageTitle('合作夥伴專區')

const list = ref<Partner[] | null>(null)
const apps = ref<PartnerApplication[]>([])
const error = ref('')
const form = ref<ApplicationInput>({ name: '', url: 'https://', kind: 'ops', description: '' })
const formError = ref('')
const notice = ref('')
const busy = ref(false)
const pending = computed(() => apps.value.some((a) => a.status === 'pending'))

const STATUS: Record<ApplicationStatus, string> = {
  pending: '審核中',
  approved: '已通過',
  rejected: '未通過',
  withdrawn: '已撤回',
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
    await applyPartner(form.value)
    notice.value = '已送出申請。審核結果會顯示在這裡。'
    form.value = { name: '', url: 'https://', kind: 'ops', description: '' }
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

function day(iso: string) {
  return new Date(iso).toLocaleDateString('sv-SE', { timeZone: 'Asia/Taipei' })
}
</script>

<template>
  <div class="page">
    <h1 class="page-title"><span class="mi" aria-hidden="true">handshake</span>合作夥伴專區</h1>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
    <p v-else-if="!list" class="muted wait">載入中…</p>
    <p v-if="notice" class="notice" role="status">{{ notice }}</p>

    <section
      v-for="p in list ?? []"
      :id="`p-${p.id}`"
      :key="p.id"
      class="card block"
      :aria-labelledby="`partner-${p.id}`"
    >
      <h2 :id="`partner-${p.id}`" tabindex="-1">{{ p.name }}</h2>
      <p v-if="p.badges.length === 0" class="muted">還沒有核發徽章。</p>

      <article v-for="b in p.badges" :key="b.code" class="badge-item">
        <h3>
          {{ badgeLabel(b.kind) }}
          <span v-if="b.revoked_at" class="badge muted">已收回</span>
        </h3>
        <dl>
          <dt>徽章代碼</dt>
          <dd class="code">{{ b.code }}</dd>
          <dt>核發日期</dt>
          <dd>{{ day(b.issued_at) }}</dd>
          <template v-if="b.revoked_at">
            <dt>收回日期</dt>
            <dd>{{ day(b.revoked_at) }}</dd>
          </template>
          <dt>認證頁</dt>
          <dd>
            <a :href="`/partners/badge/${b.code}`" target="_blank" rel="noopener"
              >dashboard.tw/partners/badge/{{ b.code }}</a
            >
          </dd>
        </dl>

        <template v-if="!b.revoked_at">
          <h4>下載</h4>
          <ul class="files">
            <li v-for="s in BADGE_STYLES" :key="s.style">
              <span class="swatch" :class="s.dark ? 'dark' : 'light'">
                <img
                  :src="badgeFile(b.kind, s.style)"
                  :alt="`${badgeLabel(b.kind)}徽章${s.label}`"
                  width="180"
                  height="28"
                />
              </span>
              <a :href="badgeFile(b.kind, s.style)" download>{{ s.label }} SVG</a>
            </li>
          </ul>
          <h4>點徽章開小視窗</h4>
          <CodeBlock :code="badgeSnippet(b.code, b.kind, true, p.name)" label="HTML" />
          <h4>點徽章開新分頁</h4>
          <CodeBlock :code="badgeSnippet(b.code, b.kind, false, p.name)" label="HTML" />
          <p class="muted">把 src 換成你放徽章檔案的位置。寬 180、高 28 像素，不要更改。</p>
        </template>
        <p v-else class="muted">這個徽章已經收回，請從網站上移除。</p>
      </article>
    </section>
    <p v-if="list && list.length" class="muted">
      使用前請先看<RouterLink to="/partners/badge">徽章使用規範</RouterLink>。
    </p>

    <section v-if="list" class="card block apply-card" aria-labelledby="apply-title">
      <div class="apply-head">
        <h2 id="apply-title">申請合作夥伴徽章</h2>
        <p>送出前請先看<RouterLink to="/partners/badge">徽章使用規範</RouterLink>。</p>
      </div>
      <ol class="steps">
        <li><span>1</span>填寫申請</li>
        <li><span>2</span>本站審核</li>
        <li><span>3</span>徽章出現在這一頁</li>
      </ol>

      <p v-if="pending" class="waiting">你有一份申請正在審核。結果會顯示在下方的申請紀錄。</p>
      <form v-else class="apply" @submit.prevent="submit">
        <div class="two">
          <label class="field">
            <span>單位或個人名稱</span>
            <input v-model="form.name" type="text" maxlength="60" required />
          </label>
          <label class="field">
            <span>網站網址</span>
            <input v-model="form.url" type="url" maxlength="200" required />
          </label>
        </div>
        <fieldset class="kinds">
          <legend>合作類別</legend>
          <label
            v-for="k in BADGE_KINDS"
            :key="k.kind"
            class="kind"
            :class="{ on: form.kind === k.kind }"
          >
            <input v-model="form.kind" type="radio" name="kind" :value="k.kind" />
            <span class="swatch" :style="{ background: k.color }" aria-hidden="true"></span>
            <span>
              <strong>{{ k.label }}</strong>
              <small>{{ k.short }}</small>
            </span>
          </label>
        </fieldset>
        <label class="field">
          <span class="field-top">
            合作內容
            <small aria-hidden="true">{{ form.description.length }} / 1000</small>
          </span>
          <textarea
            v-model="form.description"
            rows="5"
            maxlength="1000"
            placeholder="你提供了什麼，或打算怎麼合作"
            required
          ></textarea>
        </label>
        <p v-if="formError" class="notice bad" role="alert">{{ formError }}</p>
        <div class="submit">
          <button type="submit" class="btn-highlight" :disabled="busy">送出申請</button>
        </div>
      </form>
    </section>

    <section v-if="apps.length" class="history" aria-labelledby="history-title">
      <h2 id="history-title">申請紀錄</h2>
      <ul class="card">
        <li v-for="a in apps" :key="a.id">
          <span
            class="swatch"
            :style="{ background: badgeColor(a.kind) }"
            aria-hidden="true"
          ></span>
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
              <div>
                <small>徽章代碼</small>
                <code>{{ a.badge_code }}</code>
              </div>
              <div class="issued-actions">
                <button type="button" class="plain" @click="copyCode(a.badge_code)">
                  {{ copied === a.badge_code ? '已複製' : '複製代碼' }}
                </button>
                <RouterLink class="plain-link" :to="`/partners/badge/${a.badge_code}`"
                  >認證頁</RouterLink
                >
                <button
                  v-if="a.partner_id"
                  type="button"
                  class="btn-highlight"
                  @click="showPartner(a.partner_id)"
                >
                  下載徽章
                </button>
              </div>
            </div>
            <p v-if="a.review_note" class="note">{{ a.review_note }}</p>
            <button
              v-if="a.status === 'pending'"
              type="button"
              class="plain withdraw"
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
.block {
  margin-bottom: 1rem;
  padding: 1.25rem 1.5rem;
}
.apply-head {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 1rem;
  align-items: baseline;
  justify-content: space-between;
}
.apply-head h2 {
  margin: 0;
}
.apply-head p {
  margin: 0;
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.steps {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.5rem;
  margin: 1rem 0 1.5rem;
  padding: 0 0 1rem;
  list-style: none;
  border-bottom: 1px solid var(--border);
  color: var(--text-secondary);
  font-size: 0.875rem;
}
.steps li {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}
.steps span {
  display: inline-grid;
  place-items: center;
  width: 1.5rem;
  height: 1.5rem;
  border-radius: 50%;
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 700;
  font-size: 0.75rem;
}
.waiting {
  margin: 0;
  padding: 0.75rem 1rem;
  border-radius: var(--radius);
  background: var(--accent-soft);
  color: var(--text-primary);
}
.apply-card {
  margin-top: 1rem;
}
.apply {
  display: grid;
  gap: 1.25rem;
}
.two {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(15em, 1fr));
  gap: 1rem;
}
.field {
  display: grid;
  gap: 0.375rem;
  font-size: 0.875rem;
  color: var(--text-secondary);
}
.field input,
.field textarea {
  width: 100%;
  box-sizing: border-box;
  padding: 0.5rem 0.625rem;
  font-size: 1rem;
}
.field-top {
  display: flex;
  justify-content: space-between;
}
.field-top small {
  color: var(--text-muted);
}
.kinds {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(11em, 1fr));
  gap: 0.75rem;
  margin: 0;
  padding: 0;
  border: 0;
}
.kinds legend {
  margin-bottom: 0.375rem;
  padding: 0;
  font-size: 0.875rem;
  color: var(--text-secondary);
}
.kind {
  position: relative;
  display: flex;
  gap: 0.625rem;
  align-items: flex-start;
  padding: 0.75rem 0.875rem;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius);
  cursor: pointer;
}
.kind.on {
  border-color: var(--accent);
  box-shadow: inset 0 0 0 1px var(--accent);
  background: var(--accent-soft);
}
.kind input {
  position: absolute;
  opacity: 0;
  inset: 0;
  margin: 0;
  cursor: pointer;
}
.kind:has(input:focus-visible) {
  outline: 2px solid var(--focus);
  outline-offset: 2px;
}
.kind strong,
.item strong {
  display: block;
}
.kind small,
.item small {
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.swatch {
  flex: none;
  width: 0.75rem;
  height: 0.75rem;
  margin-top: 0.35rem;
  border-radius: 3px;
}
.submit {
  display: flex;
  justify-content: flex-end;
}
.submit button {
  padding: 0.5rem 1.5rem;
}
.history h2 {
  margin: 1.5rem 0 0.5rem;
  font-size: var(--font-m);
}
.history ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
.history li {
  display: flex;
  gap: 0.75rem;
  align-items: flex-start;
  padding: 0.875rem 1rem;
}
.history li + li {
  border-top: 1px solid var(--border);
}
.item {
  flex: 1;
  min-width: 0;
}
.item-top {
  display: flex;
  gap: 0.5rem;
  justify-content: space-between;
  align-items: center;
}
.issued {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: center;
  justify-content: space-between;
  margin-top: 0.75rem;
  padding: 0.75rem 1rem;
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.issued small {
  display: block;
}
.issued code {
  font-size: 1rem;
  letter-spacing: 0.06em;
}
.issued-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
}
.plain-link {
  padding: 0.25rem 0.5rem;
}
.withdraw {
  margin-top: 0.5rem;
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
  border-radius: 999px;
  font-size: 0.8125rem;
  background: var(--surface-muted);
  color: var(--text-secondary);
}
.status.pending {
  background: var(--accent-soft);
  color: var(--accent);
}
.status.approved {
  background: color-mix(in srgb, var(--verb-get) 14%, transparent);
  color: var(--verb-get);
}
.status.rejected {
  background: color-mix(in srgb, var(--danger-text) 12%, transparent);
  color: var(--danger-text);
}
.wait {
  min-height: 10rem;
}
.badge-item + .badge-item {
  margin-top: 1.5rem;
  padding-top: 1.5rem;
  border-top: 1px solid var(--border);
}
h3 {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  margin: 0 0 0.5rem;
  font-size: 1rem;
}
h4 {
  margin: 1rem 0 0.5rem;
  font-size: 0.9rem;
}
dl {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 0.25rem 1rem;
  margin: 0;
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
}
.files {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem 1.5rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.files li {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  font-size: 0.875rem;
}
.swatch {
  display: inline-block;
  padding: 0.5rem;
  border: 1px solid var(--border);
  border-radius: 0.25rem;
}
.swatch.light {
  background: #ffffff;
}
.swatch.dark {
  background: #161b22;
}
.swatch img {
  display: block;
  width: 11.25rem;
  height: 1.75rem;
}
</style>
