<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import AdminFormDialog from '../../components/admin/AdminFormDialog.vue'
import { computed, onMounted, ref } from 'vue'
import {
  getPushStats,
  getPushTemplates,
  previewPushTemplate,
  savePushTemplate,
  sendPushTest,
  type PushPreview,
  type PushStats,
  type PushTemplate,
  type PushTrigger,
} from '../../api/admin'
import { ApiError } from '../../api/client'
import BarRank from '../../components/dash/BarRank.vue'
import { usePageTitle } from '../../composables/usePageTitle'
import { useFieldErrors } from '../../composables/useFieldErrors'
import FieldError from '../../components/FieldError.vue'

usePageTitle('App 推播')

const TRIGGERS: Record<PushTrigger, string> = {
  new_item: '多一筆資料',
  threshold: '跨過門檻',
  change: '數值變多',
  weather_change: '每天 20 點比天氣',
}

const triggerOptions = computed(() =>
  Object.entries(TRIGGERS).filter(
    ([k]) => k !== 'weather_change' || editing.value?.trigger === 'weather_change',
  ),
)

const templates = ref<PushTemplate[]>([])
const stats = ref<PushStats | null>(null)
const loadError = ref('')
const notice = ref<{ ok: boolean; text: string } | null>(null)
const editing = ref<PushTemplate | null>(null)
const formError = ref('')
const busy = ref(false)
const preview = ref<PushPreview[] | null>(null)
const previewError = ref('')
const fields = useFieldErrors()

const testForm = ref({ device: '', template: '', title: '測試通知', body: '這是一則測試通知' })
const testOpen = ref(false)

function blank(): PushTemplate {
  return {
    id: 0,
    key: '',
    name: '',
    description: '',
    component_slug: '',
    dataset_id: '',
    trigger: 'new_item',
    scope: 'county',
    direction: 'up',
    threshold: null,
    threshold_min: null,
    threshold_max: null,
    custom_threshold: false,
    cooldown_minutes: 180,
    title_template: '',
    body_template: '',
    enabled: false,
  }
}

const statOf = computed(
  () => new Map((stats.value?.templates ?? []).map((s) => [s.template_id, s])),
)
const sentToday = computed(() =>
  (stats.value?.templates ?? []).reduce((n, s) => n + s.sent_today, 0),
)
const failedToday = computed(() =>
  (stats.value?.templates ?? []).reduce((n, s) => n + s.failed_today, 0),
)
const subscribers = computed(() =>
  templates.value
    .map((t) => ({ label: t.name, value: statOf.value.get(t.id)?.subscribers ?? 0 }))
    .sort((a, b) => b.value - a.value)
    .slice(0, 8),
)
const days = computed(() => {
  const m = new Map<string, { sent: number; failed: number }>()
  for (const d of stats.value?.daily ?? []) {
    const cur = m.get(d.day) ?? { sent: 0, failed: 0 }
    cur.sent += d.sent
    cur.failed += d.failed
    m.set(d.day, cur)
  }
  return [...m].map(([day, v]) => ({ day, ...v })).slice(0, 14)
})

function message(e: unknown) {
  return e instanceof ApiError ? e.message : '操作失敗，請再試一次'
}

async function load() {
  try {
    ;[templates.value, stats.value] = await Promise.all([getPushTemplates(), getPushStats()])
    loadError.value = ''
  } catch (e) {
    loadError.value = message(e)
  }
}
onMounted(load)

function open(t?: PushTemplate) {
  editing.value = t ? { ...t, direction: t.direction || 'up' } : blank()
  formError.value = ''
  preview.value = null
  previewError.value = ''
  fields.clear()
}

function payload(): PushTemplate {
  const t = { ...editing.value! }
  if (t.trigger !== 'threshold') {
    t.direction = ''
    t.threshold = t.threshold_min = t.threshold_max = null
    t.custom_threshold = false
  }
  if (!t.custom_threshold) t.threshold_min = t.threshold_max = null
  return t
}

function checkForm() {
  const t = editing.value!
  const weather = t.trigger === 'weather_change'
  return fields.check([
    ['pt-key', /^[a-z0-9][a-z0-9-]{1,39}$/.test(t.key), '用 2 到 40 個小寫英文、數字或連字號'],
    ['pt-name', !!t.name.trim(), '請填寫名稱'],
    ['pt-component', weather || !!t.component_slug.trim(), '請填寫元件代碼'],
    ['pt-dataset', weather || !!t.dataset_id.trim(), '請填寫資料集代碼'],
    ['pt-threshold', t.trigger !== 'threshold' || t.threshold !== null, '請填寫預設門檻'],
    ['pt-title', !!t.title_template.trim(), '請填寫標題'],
    ['pt-body', !!t.body_template.trim(), '請填寫內文'],
  ])
}

async function save() {
  if (!checkForm()) return
  busy.value = true
  formError.value = ''
  try {
    await savePushTemplate(payload())
    notice.value = { ok: true, text: '已儲存' }
    editing.value = null
    await load()
  } catch (e) {
    if (e instanceof ApiError && e.code === 'invalid_component_slug')
      fields.errors['pt-component'] = e.message
    else formError.value = message(e)
  } finally {
    busy.value = false
  }
}

async function runPreview() {
  if (!checkForm()) return
  previewError.value = ''
  preview.value = null
  try {
    preview.value = await previewPushTemplate(payload())
  } catch (e) {
    previewError.value = message(e)
  }
}

async function sendTest() {
  busy.value = true
  try {
    const f = testForm.value
    await sendPushTest(f.device.trim(), f.template, f.title, f.body)
    notice.value = { ok: true, text: '測試通知已排入佇列' }
    testOpen.value = false
    await load()
  } catch (e) {
    notice.value = { ok: false, text: message(e) }
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div>
    <h1 class="page-title"><span class="mi" aria-hidden="true">notifications</span>App 推播</h1>
    <p v-if="loadError" class="notice bad" role="alert">{{ loadError }}</p>
    <p v-if="notice" :class="['notice', { bad: !notice.ok }]" role="status">{{ notice.text }}</p>

    <div v-if="stats" class="grid">
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">smartphone</span>裝置</span
        >
        <span class="stat-value">{{ stats.devices }}<small>台</small></span>
      </div>
      <div class="stat s3">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">notifications</span>範本</span
        >
        <span class="stat-value"
          >{{ templates.length
          }}<small>啟用 {{ templates.filter((t) => t.enabled).length }}</small></span
        >
      </div>
      <div class="stat s3">
        <span class="stat-label"><span class="chip mi" aria-hidden="true">send</span>今天送出</span>
        <span class="stat-value">{{ sentToday }}<small>則</small></span>
      </div>
      <div class="stat s3" :class="{ hot: failedToday > 0 }">
        <span class="stat-label"
          ><span class="chip mi" aria-hidden="true">error</span>今天失敗</span
        >
        <span class="stat-value">{{ failedToday }}<small>則</small></span>
      </div>
    </div>

    <AdminFormDialog
      :open="!!editing"
      :title="editing?.id ? `編輯：${editing.name}` : '新增範本'"
      @close="editing = null"
    >
      <div v-if="editing" class="form">
        <div class="row">
          <label class="field">
            <span>代碼<span class="req-mark" aria-hidden="true">*</span></span>
            <input
              v-model="editing.key"
              type="text"
              maxlength="40"
              placeholder="weather-warning"
              data-field="pt-key"
              :aria-invalid="!!fields.errors['pt-key']"
              @input="fields.clear('pt-key')"
            />
            <FieldError :message="fields.errors['pt-key']" />
          </label>
          <label class="field">
            <span>名稱<span class="req-mark" aria-hidden="true">*</span></span>
            <input
              v-model="editing.name"
              type="text"
              maxlength="30"
              placeholder="天氣警特報"
              data-field="pt-name"
              :aria-invalid="!!fields.errors['pt-name']"
              @input="fields.clear('pt-name')"
            />
            <FieldError :message="fields.errors['pt-name']" />
          </label>
        </div>
        <label class="field">
          <span>給 App 顯示的說明</span>
          <input
            v-model="editing.description"
            type="text"
            maxlength="80"
            placeholder="你選的縣市發布警特報時通知你"
          />
        </label>
        <div v-if="editing.trigger !== 'weather_change'" class="row">
          <label class="field">
            <span>元件代碼<span class="req-mark" aria-hidden="true">*</span></span>
            <input
              v-model="editing.component_slug"
              type="text"
              data-field="pt-component"
              :aria-invalid="!!fields.errors['pt-component']"
              @input="fields.clear('pt-component')"
            />
            <FieldError :message="fields.errors['pt-component']" />
          </label>
          <label class="field">
            <span>觸發的資料集<span class="req-mark" aria-hidden="true">*</span></span>
            <input
              v-model="editing.dataset_id"
              type="text"
              data-field="pt-dataset"
              :aria-invalid="!!fields.errors['pt-dataset']"
              @input="fields.clear('pt-dataset')"
            />
            <FieldError :message="fields.errors['pt-dataset']" />
          </label>
        </div>
        <div class="row">
          <label class="field">
            <span>觸發方式</span>
            <select v-model="editing.trigger">
              <option v-for="[k, label] in triggerOptions" :key="k" :value="k">{{ label }}</option>
            </select>
          </label>
          <label class="field">
            <span>範圍</span>
            <select v-model="editing.scope">
              <option value="county">依縣市</option>
              <option value="national">全國</option>
            </select>
          </label>
        </div>
        <template v-if="editing.trigger === 'threshold'">
          <div class="row">
            <label class="field">
              <span>方向</span>
              <select v-model="editing.direction">
                <option value="up">往上跨過</option>
                <option value="down">往下跨過</option>
              </select>
            </label>
            <label class="field">
              <span>預設門檻<span class="req-mark" aria-hidden="true">*</span></span>
              <input
                v-model.number="editing.threshold"
                type="number"
                step="any"
                data-field="pt-threshold"
                :aria-invalid="!!fields.errors['pt-threshold']"
                @input="fields.clear('pt-threshold')"
              />
              <FieldError :message="fields.errors['pt-threshold']" />
            </label>
          </div>
          <label class="check"
            ><input v-model="editing.custom_threshold" type="checkbox" />使用者可以自訂門檻</label
          >
          <div v-if="editing.custom_threshold" class="row">
            <label class="field">
              <span>自訂最小值</span>
              <input v-model.number="editing.threshold_min" type="number" step="any" />
            </label>
            <label class="field">
              <span>自訂最大值</span>
              <input v-model.number="editing.threshold_max" type="number" step="any" />
            </label>
          </div>
        </template>
        <label class="field">
          <span>冷卻分鐘數</span>
          <input
            v-model.number="editing.cooldown_minutes"
            type="number"
            min="0"
            max="10080"
            step="1"
          />
        </label>
        <label class="field">
          <span>標題<span class="req-mark" aria-hidden="true">*</span></span>
          <input
            v-model="editing.title_template"
            type="text"
            maxlength="60"
            placeholder="{county}發布{title}"
            data-field="pt-title"
            :aria-invalid="!!fields.errors['pt-title']"
            @input="fields.clear('pt-title')"
          />
          <FieldError :message="fields.errors['pt-title']" />
        </label>
        <label class="field">
          <span>內文<span class="req-mark" aria-hidden="true">*</span></span>
          <textarea
            v-model="editing.body_template"
            rows="2"
            maxlength="180"
            data-field="pt-body"
            :aria-invalid="!!fields.errors['pt-body']"
            @input="fields.clear('pt-body')"
          ></textarea>
          <FieldError :message="fields.errors['pt-body']" />
        </label>
        <p class="sub">可以用 {county} {value} {unit} {title}</p>
        <label class="check"><input v-model="editing.enabled" type="checkbox" />啟用</label>

        <div class="preview">
          <button type="button" class="btn" @click="runPreview">用目前的資料預覽</button>
          <p v-if="previewError" class="notice bad" role="alert">{{ previewError }}</p>
          <ul v-if="preview" class="samples">
            <li v-for="(p, i) in preview" :key="i">
              <strong>{{ p.title }}</strong>
              <span>{{ p.body }}</span>
            </li>
            <li v-if="preview.length === 0" class="muted">目前的資料沒有東西可以預覽</li>
          </ul>
        </div>

        <p v-if="formError" class="notice bad" role="alert">{{ formError }}</p>
      </div>
      <template #actions>
        <button type="button" class="btn" @click="editing = null">取消</button>
        <button type="button" class="btn-highlight" :disabled="busy" @click="save">儲存</button>
      </template>
    </AdminFormDialog>

    <AdminFormDialog :open="testOpen" title="送測試通知" @close="testOpen = false">
      <div class="form">
        <label class="field">
          <span>裝置代碼<span class="req-mark" aria-hidden="true">*</span></span>
          <input v-model="testForm.device" type="text" placeholder="App 設定頁的裝置代碼" />
        </label>
        <label class="field">
          <span>通知種類</span>
          <select v-model="testForm.template">
            <option value="">一般測試</option>
            <option value="weather-change">天氣變化</option>
          </select>
        </label>
        <label class="field">
          <span>標題</span>
          <input v-model="testForm.title" type="text" maxlength="60" />
        </label>
        <label class="field">
          <span>內文</span>
          <input v-model="testForm.body" type="text" maxlength="180" />
        </label>
      </div>
      <template #actions>
        <button type="button" class="btn" @click="testOpen = false">取消</button>
        <button type="button" class="btn-highlight" :disabled="busy" @click="sendTest">送出</button>
      </template>
    </AdminFormDialog>

    <div class="grid">
      <section class="card block s8" aria-labelledby="push-list">
        <div class="list-head">
          <h2 id="push-list">通知範本</h2>
          <div class="ops">
            <button type="button" class="btn" @click="testOpen = true">送測試通知</button>
            <button type="button" class="btn-highlight" @click="open()">
              <span class="mi" aria-hidden="true">add</span>新增範本
            </button>
          </div>
        </div>
        <table class="wide-table">
          <thead>
            <tr>
              <th>名稱</th>
              <th>觸發</th>
              <th>訂閱</th>
              <th>今天</th>
              <th><span class="visually-hidden">操作</span></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t in templates" :key="t.id">
              <td>
                {{ t.name }}
                <span v-if="!t.enabled" class="badge muted">停用</span>
                <span v-if="t.component_active === false" class="badge warn">元件未上架</span>
                <span class="sub">{{ t.key }}・{{ t.component_slug }}</span>
              </td>
              <td>{{ TRIGGERS[t.trigger] }}・{{ t.scope === 'county' ? '依縣市' : '全國' }}</td>
              <td>{{ statOf.get(t.id)?.subscribers ?? 0 }}</td>
              <td>
                {{ statOf.get(t.id)?.sent_today ?? 0 }}
                <span v-if="statOf.get(t.id)?.failed_today" class="bad"
                  >失敗 {{ statOf.get(t.id)?.failed_today }}</span
                >
              </td>
              <td>
                <div class="ops">
                  <button type="button" class="btn edit" @click="open(t)">編輯</button>
                </div>
              </td>
            </tr>
            <tr v-if="templates.length === 0">
              <td colspan="5" class="muted">還沒有範本</td>
            </tr>
          </tbody>
        </table>
      </section>
      <div class="side s4">
        <section class="panel">
          <div class="panel-head"><h2>訂閱數</h2></div>
          <BarRank :items="subscribers" unit="台" />
        </section>
      </div>
    </div>

    <section class="card block" aria-labelledby="push-days">
      <h2 id="push-days">每天送出</h2>
      <table class="wide-table always">
        <thead>
          <tr>
            <th>日期</th>
            <th>送出</th>
            <th>失敗</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="d in days" :key="d.day">
            <td>{{ d.day }}</td>
            <td>{{ d.sent }}</td>
            <td :class="{ bad: d.failed > 0 }">{{ d.failed }}</td>
          </tr>
          <tr v-if="days.length === 0">
            <td colspan="3" class="muted">還沒有送過通知</td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
</template>

<style scoped>
.grid > .block {
  margin-bottom: 0;
}
.hot {
  --tone: #ed5a5a;
}
.side {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
.side .panel {
  margin: 0;
}
.list-head {
  display: flex;
  flex-wrap: wrap;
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
  gap: 0.75rem;
}
.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.75rem;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 0.875rem;
}
.field input,
.field select,
.field textarea {
  padding: 0.45rem 0.5rem;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text-primary);
  font: inherit;
}
.check {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.875rem;
}
.ops {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  white-space: nowrap;
}
.preview {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.5rem;
}
.samples {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  width: 100%;
  margin: 0;
  padding: 0;
  list-style: none;
}
.samples li {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 0.5rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  font-size: 0.875rem;
}
.notice:not(.bad) {
  color: var(--text-primary);
}
@media (max-width: 47.4375em) {
  .row {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 75em) {
  .grid > .s8 {
    grid-column: 1 / -1;
    order: 1;
  }
}
</style>
