<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ask } from '../../lib/ask'
import { computed, onMounted, ref, watch } from 'vue'
import { deleteMailSuppression, getMailSuppressions, type MailSuppression } from '../../api/admin'
import { ApiError } from '../../api/client'
import AdminPager from '../../components/admin/AdminPager.vue'
import DonutList from '../../components/dash/DonutList.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { MAIL_REASON_COLORS, MAIL_REASONS } from '../../lib/mailSuppression'

usePageTitle('停寄名單')

const PER_PAGE = 15
const list = ref<MailSuppression[] | null>(null)
const error = ref('')
const notice = ref('')
const busy = ref(0)
const reason = ref<MailSuppression['reason'] | ''>('')
const page = ref(1)

async function load() {
  try {
    list.value = await getMailSuppressions()
    error.value = ''
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '停寄名單暫時無法取得'
  }
}
onMounted(load)

const shown = computed(() =>
  (list.value ?? []).filter((s) => !reason.value || s.reason === reason.value),
)
const pages = computed(() => Math.max(1, Math.ceil(shown.value.length / PER_PAGE)))
const rows = computed(() => shown.value.slice((page.value - 1) * PER_PAGE, page.value * PER_PAGE))
watch(reason, () => (page.value = 1))
watch(pages, (p) => {
  if (page.value > p) page.value = p
})

const reasonItems = computed(() =>
  (Object.keys(MAIL_REASONS) as MailSuppression['reason'][]).map((k) => ({
    label: MAIL_REASONS[k],
    value: (list.value ?? []).filter((s) => s.reason === k).length,
    color: MAIL_REASON_COLORS[k],
  })),
)
const last30 = computed(
  () =>
    (list.value ?? []).filter((s) => Date.now() - new Date(s.created_at).getTime() < 30 * 864e5)
      .length,
)

async function remove(s: MailSuppression) {
  const who = s.user ?? '這個信箱'
  if (!(await ask({ title: `讓${who}恢復收信？`, confirm: '恢復收信' }))) return
  busy.value = s.id
  notice.value = ''
  try {
    await deleteMailSuppression(s.id)
    await load()
    notice.value = '已恢復收信'
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '操作失敗，請再試一次'
  } finally {
    busy.value = 0
  }
}

function date(iso: string) {
  return new Date(iso).toLocaleString('zh-TW', {
    timeZone: 'Asia/Taipei',
    hour12: false,
    year: 'numeric',
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}
</script>

<template>
  <div>
    <div class="page-title">
      <h1>
        <RouterLink class="back" :to="{ name: 'admin-mail' }" aria-label="回到信件系統">
          <span class="mi" aria-hidden="true">arrow_back</span>
        </RouterLink>
        停寄名單
      </h1>
    </div>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
    <p v-if="notice" class="notice" role="status">{{ notice }}</p>

    <div class="grid">
      <section class="card block s8" aria-labelledby="sup-title">
        <h2 id="sup-title">
          停寄的信箱<span v-if="list" class="muted small">共 {{ shown.length }} 個</span>
        </h2>
        <p class="sub">退信或被檢舉的信箱，不會再收到信。</p>
        <div class="sup-filters">
          <label>
            <span>原因</span>
            <select v-model="reason" class="select">
              <option value="">全部</option>
              <option v-for="(label, k) in MAIL_REASONS" :key="k" :value="k">{{ label }}</option>
            </select>
          </label>
        </div>

        <template v-if="list">
          <table class="sup-table">
            <thead>
              <tr>
                <th>帳號</th>
                <th>原因</th>
                <th>說明</th>
                <th>時間</th>
                <th><span class="visually-hidden">操作</span></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="s in rows" :key="s.id">
                <td>{{ s.user ?? '找不到帳號' }}</td>
                <td class="nowrap">{{ MAIL_REASONS[s.reason] }}</td>
                <td class="error-cell">{{ s.detail }}</td>
                <td class="nowrap">{{ date(s.created_at) }}</td>
                <td class="nowrap">
                  <button type="button" class="btn ok" :disabled="busy === s.id" @click="remove(s)">
                    恢復收信
                  </button>
                </td>
              </tr>
              <tr v-if="rows.length === 0">
                <td colspan="5" class="muted">
                  {{ reason ? '沒有符合的信箱' : '目前沒有停寄的信箱' }}
                </td>
              </tr>
            </tbody>
          </table>

          <ul class="sup-cards">
            <li v-for="s in rows" :key="s.id">
              <div class="sc-head">
                <strong>{{ s.user ?? '找不到帳號' }}</strong>
                <span class="sc-reason" :style="{ '--c': MAIL_REASON_COLORS[s.reason] }">{{
                  MAIL_REASONS[s.reason]
                }}</span>
                <span class="muted small sc-date">{{ date(s.created_at) }}</span>
              </div>
              <p v-if="s.detail" class="sc-detail">{{ s.detail }}</p>
              <div class="sc-foot">
                <button type="button" class="btn ok" :disabled="busy === s.id" @click="remove(s)">
                  恢復收信
                </button>
              </div>
            </li>
            <li v-if="rows.length === 0" class="muted">
              {{ reason ? '沒有符合的信箱' : '目前沒有停寄的信箱' }}
            </li>
          </ul>

          <AdminPager :page="page" :pages="pages" label="停寄名單分頁" @go="page = $event" />
        </template>
        <span v-else class="skeleton" style="display: block; height: 12rem"></span>
      </section>

      <div class="side s4">
        <section class="panel">
          <div class="panel-head"><h2>停寄原因</h2></div>
          <DonutList v-if="list" :items="reasonItems" total-label="個" />
          <span v-else class="skeleton" style="display: block; height: 10rem"></span>
        </section>
        <section class="panel facts">
          <div class="panel-head"><h2>近 30 天</h2></div>
          <p>
            <strong>{{ list ? last30 : '—' }}</strong
            ><small>個信箱加入停寄</small>
          </p>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.back {
  display: inline-grid;
  place-items: center;
  margin-right: 0.25rem;
  color: var(--text-secondary);
  text-decoration: none;
}
.back:hover {
  color: var(--accent);
}
.grid > .block {
  margin-bottom: 0;
}
.side {
  display: flex;
  flex-direction: column;
  gap: var(--font-m);
  align-self: start;
}
.side .panel {
  margin: 0;
}
.facts p {
  margin: 0;
}
.facts strong {
  font-size: 1.75rem;
}
.facts small {
  margin-left: 0.375rem;
  color: var(--text-muted);
}
.sup-filters {
  display: flex;
  gap: 1rem;
  margin: 0.5rem 0 0.75rem;
}
.sup-filters label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.sup-filters .select {
  min-width: 10rem;
}
.sup-cards {
  display: none;
  margin: 0;
  padding: 0;
  list-style: none;
}
.sup-cards > li {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.875rem 0;
  border-bottom: 1px solid var(--border);
}
.sup-cards > li:first-child {
  border-top: 1px solid var(--border);
}
.sc-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.25rem 0.75rem;
}
.sc-reason {
  padding: 0.0625rem 0.5rem;
  border: 1px solid var(--c);
  border-radius: 999px;
  color: var(--c);
  font-size: 0.75rem;
}
.sc-date {
  margin-left: auto;
}
.sc-detail {
  margin: 0;
  color: var(--text-secondary);
  font-size: 0.875rem;
  overflow-wrap: anywhere;
}
.sc-foot {
  display: flex;
  justify-content: flex-end;
}
@media (max-width: 75em) {
  .grid > .s8 {
    grid-column: 1 / -1;
  }
  .sup-table {
    display: none;
  }
  .sup-cards {
    display: block;
  }
}
@media (min-width: 47.5em) and (max-width: 75em) {
  .sup-cards > li {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    column-gap: 1.5rem;
  }
  .sup-cards > li > :not(.sc-foot) {
    grid-column: 1;
  }
  .sc-foot {
    grid-column: 2;
    grid-row: 1 / span 2;
    align-items: center;
  }
}
@media (max-width: 47.4375em) {
  .sup-filters label,
  .sup-filters .select {
    width: 100%;
  }
}
</style>
