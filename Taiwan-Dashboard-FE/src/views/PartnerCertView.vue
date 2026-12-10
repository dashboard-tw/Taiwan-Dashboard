<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, ref } from 'vue'
import { usePageTitle } from '../composables/usePageTitle'
import { badgeFile, badgeLabel } from '../lib/partners'
import { ApiError } from '../api/client'
import { getBadge, type PublicBadge } from '../api/partners'

const props = defineProps<{ code: string }>()

const badge = ref<PublicBadge | null>(null)
const state = ref<'loading' | 'ok' | 'missing' | 'error'>('loading')
const partner = computed(() => badge.value?.partner)
const host = computed(() => (partner.value?.url ? hostOf(partner.value.url) : ''))

usePageTitle(() =>
  partner.value
    ? `合作夥伴認證｜${partner.value.name}`
    : state.value === 'missing'
      ? '查無此徽章'
      : '合作夥伴認證',
)

getBadge(props.code)
  .then((b) => {
    badge.value = b
    state.value = 'ok'
  })
  .catch((e) => {
    state.value = e instanceof ApiError && e.status === 404 ? 'missing' : 'error'
  })

function day(iso: string) {
  return new Date(iso).toLocaleDateString('sv-SE', { timeZone: 'Asia/Taipei' })
}

function pad(n: number) {
  return String(n).padStart(2, '0')
}
const d = new Date()
const checked = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`

function hostOf(url: string) {
  try {
    return new URL(url).host
  } catch {
    return ''
  }
}
const from = hostOf(document.referrer)
const bare = (h: string) => h.replace(/^www\./, '')
const mismatch = computed(
  () =>
    !!from &&
    !!host.value &&
    from !== location.host &&
    bare(from) !== bare(host.value) &&
    !bare(from).endsWith('.' + bare(host.value)),
)
</script>

<template>
  <main id="main" class="cert">
    <header class="head">
      <RouterLink to="/" class="brand">
        <img src="/logo.svg" alt="" width="28" height="28" />
        <span>臺灣儀表板<small>Taiwan Dashboard</small></span>
      </RouterLink>
      <h1>合作夥伴認證<small>Partner Verification</small></h1>
    </header>

    <p v-if="state === 'loading'" class="lead wait">查詢中…</p>
    <p v-else-if="state === 'error'" class="warn" role="alert">查詢失敗，請稍後再試。</p>
    <template v-else-if="partner && badge">
      <p class="lead">
        <span class="when">查詢時間 {{ checked }}</span>
        <strong>{{ host || partner.name }}</strong>
        {{ badge.revoked_at ? '曾經是臺灣儀表板的合作夥伴。' : '是臺灣儀表板確認過的合作夥伴。' }}
      </p>
      <p v-if="mismatch" class="warn" role="alert">
        你是從 {{ from }} 點進來的，和下方認證的網址不同。這個徽章可能被冒用。
      </p>

      <h2>認證內容</h2>
      <table>
        <tbody>
          <tr v-if="partner.url">
            <th scope="row">網址</th>
            <td>{{ host }}</td>
          </tr>
          <tr>
            <th scope="row">名稱</th>
            <td>{{ partner.name }}</td>
          </tr>
          <tr>
            <th scope="row">認證狀態</th>
            <td :class="badge.revoked_at ? 'off' : 'ok'">
              {{ badge.revoked_at ? '已失效' : '有效' }}
            </td>
          </tr>
          <tr>
            <th scope="row">有效期間</th>
            <td>
              {{ day(badge.issued_at) }} 起<template v-if="badge.revoked_at"
                >，{{ day(badge.revoked_at) }} 止</template
              >
            </td>
          </tr>
          <tr>
            <th scope="row">合作類別</th>
            <td>{{ badgeLabel(badge.kind) }}</td>
          </tr>
          <tr>
            <th scope="row">合作內容</th>
            <td>{{ partner.description }}</td>
          </tr>
          <tr v-if="partner.url">
            <th scope="row">官方網站</th>
            <td>
              <a :href="partner.url" rel="noopener" target="_blank">{{ partner.url }}</a>
            </td>
          </tr>
          <tr>
            <th scope="row">徽章代碼</th>
            <td class="code">{{ badge.code }}</td>
          </tr>
        </tbody>
      </table>
      <p class="badge">
        <img
          :src="badgeFile(badge.kind, 'light')"
          :alt="`${badgeLabel(badge.kind)}｜臺灣儀表板`"
          width="180"
          height="28"
        />
      </p>
      <p class="tip">請確認徽章所在網站的網址，和上方的網址相同。</p>
    </template>
    <template v-else>
      <p class="lead">
        查不到代碼 <span class="code">{{ code.slice(0, 40) }}</span> 的徽章。
      </p>
      <p class="warn">這個徽章不是臺灣儀表板核發的。</p>
    </template>

    <footer class="foot">
      <p>
        對徽章有疑問，或發現有網站冒用，請寄信到
        <a href="mailto:support@dashboard.tw">support@dashboard.tw</a>。
      </p>
      <p>
        <RouterLink to="/partners/badge">徽章使用規範</RouterLink>
        <RouterLink to="/about/partners">所有合作夥伴</RouterLink>
      </p>
    </footer>
  </main>
</template>

<style scoped>
.wait {
  min-height: 20rem;
  color: var(--text-muted);
}
@media (prefers-color-scheme: dark) {
  :root:not([data-theme='light']) .ok {
    color: #4fd8c4;
  }
}
:root[data-theme='dark'] .ok {
  color: #4fd8c4;
}
.cert {
  max-width: 32rem;
  margin: 0 auto;
  padding: 1.5rem 1.5rem 2rem;
  color: var(--text-primary);
}
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding-bottom: 0.6rem;
  border-bottom: 2px solid var(--text-primary);
}
.brand {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: inherit;
  font-weight: 700;
  text-decoration: none;
}
.brand small {
  display: block;
  margin-top: -0.2rem;
  color: var(--text-muted);
  font-size: 0.7rem;
  font-weight: 400;
}
h1 {
  margin: 0;
  padding-left: 0.75rem;
  border-left: 1px solid var(--border);
  color: var(--text-secondary);
  font-size: 0.875rem;
  font-weight: 400;
}
.lead {
  margin: 1rem 0 0.75rem;
}
h1 small {
  display: block;
  color: var(--text-muted);
  font-size: 0.7rem;
}
h2 {
  margin: 1rem 0 0;
  padding: 0.35rem 0.65rem;
  background: var(--text-primary);
  color: var(--bg);
  font-size: 0.875rem;
  font-weight: 500;
}
.warn {
  margin: 0 0 0.75rem;
  padding: 0.5rem 0.75rem;
  border-radius: var(--radius);
  background: var(--warning-bg);
  color: var(--warning-text);
  font-size: 0.875rem;
}
.tip {
  margin: 0.5rem 0 0;
  color: var(--text-secondary);
  font-size: 0.85rem;
}
.when {
  float: right;
  margin-left: 0.75rem;
  color: var(--text-muted);
  font-size: 0.75rem;
  line-height: 2;
}
table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.925rem;
}
th,
td {
  padding: 0.45rem 0.65rem;
  border: 1px solid var(--border);
  text-align: left;
}
th {
  width: 6.5rem;
  background: var(--surface-muted);
  color: var(--text-secondary);
  font-weight: 500;
}
td a {
  color: var(--accent);
  word-break: break-all;
}
.ok {
  color: #0e7c70;
  font-weight: 700;
}
.off {
  color: var(--danger-text);
  font-weight: 700;
}
.code {
  font-family: ui-monospace, Consolas, monospace;
  letter-spacing: 0.04em;
}
.badge {
  margin: 1rem 0 0;
}
.badge img {
  display: block;
  width: 11.25rem;
  height: 1.75rem;
}
.foot {
  margin-top: 1.25rem;
  padding-top: 0.75rem;
  border-top: 1px solid var(--border);
  color: var(--text-muted);
  font-size: 0.8rem;
}
.foot p {
  margin: 0 0 0.4rem;
}
.foot a {
  color: var(--accent);
}
.foot p:last-child a {
  margin-right: 1rem;
}
</style>
