<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  getMailQueue,
  getMailSuppressions,
  getMailTemplates,
  type MailQueue,
  type MailSuppression,
  type MailTemplate,
} from '../../api/admin'
import DonutList from '../../components/dash/DonutList.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import MailQueuePanel from './MailQueuePanel.vue'
import { MAIL_REASONS } from '../../lib/mailSuppression'

usePageTitle('信件系統')

const queue = ref<MailQueue | null>(null)
const sups = ref<MailSuppression[] | null>(null)
const suppressed = computed(() => sups.value?.length ?? null)
const templates = ref<MailTemplate[] | null>(null)
const sending = ref(true)

onMounted(async () => {
  const [q, sup, t] = await Promise.allSettled([
    getMailQueue(),
    getMailSuppressions(),
    getMailTemplates(),
  ])
  if (q.status === 'fulfilled') queue.value = q.value
  if (sup.status === 'fulfilled') sups.value = sup.value
  if (t.status === 'fulfilled') {
    templates.value = t.value.templates
    sending.value = t.value.sending
  }
})

const stats = computed(() => {
  const c = queue.value?.counts
  return [
    {
      icon: 'send',
      label: '近七天寄出',
      value: c?.sent,
      note: queue.value?.daily_limit
        ? `今天 ${queue.value.sent_today} / ${queue.value.daily_limit} 封`
        : '',
      tone: '',
    },
    {
      icon: 'error',
      label: '寄送失敗',
      value: c?.failed,
      note: c?.failed ? '請看寄送佇列' : '',
      tone: c?.failed ? 'hot' : 'tone-2',
    },
    {
      icon: 'schedule',
      label: '排隊中',
      value: c ? c.pending + c.sending : undefined,
      note: '',
      tone: 'tone-3',
    },
    {
      icon: 'block',
      label: '停寄信箱',
      value: suppressed.value ?? undefined,
      note: '',
      tone: 'tone-4',
    },
  ]
})

const statusItems = computed(() => {
  const c = queue.value?.counts
  if (!c) return []
  return [
    { label: '已寄出', value: c.sent, color: '#3fb27f' },
    { label: '排隊中', value: c.pending + c.sending, color: '#5a9cf8' },
    { label: '失敗', value: c.failed, color: '#ed5a5a' },
    { label: '略過', value: c.skipped, color: '#8a8f98' },
  ]
})

const supTop = computed(() => {
  const n: Partial<Record<MailSuppression['reason'], number>> = {}
  for (const s of sups.value ?? []) n[s.reason] = (n[s.reason] ?? 0) + 1
  return (Object.entries(n) as [MailSuppression['reason'], number][]).sort((a, b) => b[1] - a[1])
})
const supLatest = computed(() => sups.value?.[0])

const off = computed(() => (templates.value ?? []).filter((t) => t.enabled === false))
const lastEdited = computed(
  () => [...(templates.value ?? [])].sort((a, b) => b.updated_at.localeCompare(a.updated_at))[0],
)

function date(iso: string) {
  return new Date(iso).toLocaleDateString('zh-TW', { timeZone: 'Asia/Taipei' })
}
</script>

<template>
  <div>
    <h1 class="page-title"><span class="mi" aria-hidden="true">mail</span>信件系統</h1>
    <p v-if="!sending" class="notice warn">還沒設定寄信，信不會寄出。</p>

    <div class="grid">
      <div v-for="st in stats" :key="st.label" class="stat s3" :class="st.tone">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">{{ st.icon }}</span
          >{{ st.label }}</span
        >
        <span class="stat-value">{{ st.value ?? '—' }}</span>
        <span v-if="st.note" class="stat-note">{{ st.note }}</span>
      </div>

      <MailQueuePanel class="s8" />

      <div class="side s4">
        <section class="panel tpl" aria-labelledby="mail-tpl-title">
          <div class="panel-head"><h2 id="mail-tpl-title">信件模板</h2></div>
          <template v-if="templates">
            <dl class="tpl-facts">
              <div>
                <dt>模板</dt>
                <dd>{{ templates.length }}<small>封</small></dd>
              </div>
              <div>
                <dt>停用</dt>
                <dd>{{ off.length }}<small>封</small></dd>
              </div>
            </dl>
            <p v-if="lastEdited" class="muted small">
              最近修改：{{ lastEdited.name }}，{{ date(lastEdited.updated_at) }}
            </p>
            <p v-if="off.length" class="muted small">
              停用的信：{{ off.map((t) => t.name).join('、') }}
            </p>
          </template>
          <span v-else class="skeleton" style="display: block; height: 5rem"></span>
          <RouterLink class="btn edit tpl-go" :to="{ name: 'admin-mail-templates' }">
            <span class="mi" aria-hidden="true">edit_note</span>管理信件模板
          </RouterLink>
        </section>
        <section class="panel tpl" aria-labelledby="mail-sup-title">
          <div class="panel-head"><h2 id="mail-sup-title">停寄名單</h2></div>
          <template v-if="sups">
            <dl class="tpl-facts">
              <div>
                <dt>停寄信箱</dt>
                <dd>{{ sups.length }}<small>個</small></dd>
              </div>
              <div>
                <dt>最常見</dt>
                <dd class="text">{{ supTop[0] ? MAIL_REASONS[supTop[0][0]] : '—' }}</dd>
              </div>
            </dl>
            <p v-if="supLatest" class="muted small">
              最近加入：{{ date(supLatest.created_at) }}，{{ MAIL_REASONS[supLatest.reason] }}
            </p>
          </template>
          <span v-else class="skeleton" style="display: block; height: 5rem"></span>
          <RouterLink class="btn edit tpl-go" :to="{ name: 'admin-mail-suppressions' }">
            <span class="mi" aria-hidden="true">block</span>管理停寄名單
          </RouterLink>
        </section>
        <section class="panel" aria-labelledby="mail-status-title">
          <div class="panel-head"><h2 id="mail-status-title">近七天寄送狀態</h2></div>
          <DonutList v-if="statusItems.length" :items="statusItems" total-label="封" />
          <span v-else class="skeleton" style="display: block; height: 10rem"></span>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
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
.tpl {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.tpl p {
  margin: 0;
}
.tpl-facts {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.75rem;
  margin: 0;
}
.tpl-facts div {
  padding: 0.75rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
}
.tpl-facts dt {
  color: var(--text-muted);
  font-size: 0.8125rem;
}
.tpl-facts dd {
  margin: 0.25rem 0 0;
  font-size: 1.5rem;
  font-weight: 700;
}
.tpl-facts dd.text {
  font-size: 1rem;
  line-height: 2.25rem;
}
.tpl-facts small {
  margin-left: 0.25rem;
  color: var(--text-muted);
  font-size: 0.8125rem;
  font-weight: 400;
}
.tpl-go {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.375rem;
  text-decoration: none;
}
@media (max-width: 75em) {
  .grid > .s8 {
    grid-column: 1 / -1;
    order: 1;
  }
}
</style>
