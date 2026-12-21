// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { API_BASE, ApiError, getJson, sendJson as send } from './client'
import { askReauth } from '../lib/reauth'
import type { DataShape, Scope, Topic } from './types'
import type { MyApp } from './apps'
import type { FeedbackDetail, FeedbackStatus } from './feedback'
import type { Partner, PartnerApplication } from './partners'
import type { BadgeKind, PartnerKind } from '../lib/partners'

async function sendJson<T>(method: string, path: string, body?: unknown): Promise<T | null> {
  try {
    return await send<T>(method, path, body)
  } catch (e) {
    askReauth(e, location.pathname + location.search)
    throw e
  }
}

export interface ReservoirRef {
  id: string
  name: string
  county_code: string | null
  effective_capacity: number | null
  capacity_locked: boolean
  capacity_updated_on: string | null
  is_major: boolean
  lon: number | null
  lat: number | null
  storage_pct: number | null
  observed_at: string | null
  has_storage: boolean
}

export type ReservoirInput = Pick<
  ReservoirRef,
  'name' | 'county_code' | 'effective_capacity' | 'capacity_locked' | 'is_major' | 'lon' | 'lat'
>

export interface PowerUnitRef {
  id: number
  unit_name: string
  plant_name: string | null
  fuel_type: string
  is_private: boolean
  county_code: string | null
  net_gen_mw: number | null
}

export interface RunResult {
  background?: boolean
  rows_fetched: number
  rows_inserted: number
  warnings: string[]
  last_observed_at: string
}

export async function getReservoirs(): Promise<ReservoirRef[]> {
  return (await getJson<ReservoirRef[]>('/admin/ref/reservoirs')).data
}

export async function updateReservoir(id: string, input: ReservoirInput): Promise<void> {
  await sendJson('PUT', `/admin/ref/reservoirs/${encodeURIComponent(id)}`, input)
}

export async function getPowerUnits(): Promise<PowerUnitRef[]> {
  return (await getJson<PowerUnitRef[]>('/admin/ref/power-units')).data
}

export async function updatePowerUnit(id: number, county: string | null): Promise<void> {
  await sendJson('PUT', `/admin/ref/power-units/${id}`, { county_code: county })
}

export async function runDataset(id: string): Promise<RunResult> {
  return (await sendJson<RunResult>('POST', `/admin/datasets/${encodeURIComponent(id)}/run`))!
}

export type RunAllStepStatus = 'pending' | 'running' | 'ok' | 'warning' | 'failed' | 'skipped'

export interface RunAllStep {
  id: string
  name: string
  status: RunAllStepStatus
  rows_fetched: number
  rows_inserted: number
  message?: string
  seconds?: number
}

export interface RunAllState {
  running: boolean
  started_at: string | null
  finished_at: string | null
  done: number
  total: number
  current?: string
  steps: RunAllStep[]
}

export async function getRunAll(): Promise<RunAllState> {
  return (await getJson<RunAllState>('/admin/datasets/run-all')).data
}

export async function startRunAll(): Promise<RunAllState> {
  return (await sendJson<RunAllState>('POST', '/admin/datasets/run-all'))!
}

export interface QuerySpec {
  scope: Scope
  data_shape: DataShape
  chart_sql: string
  history_sql?: string
}

export interface MapLayerSpec {
  title: string
  layer_type: 'circle' | 'symbol' | 'fill' | 'line' | 'heatmap' | 'raster' | 'wind'
  source_type: 'county_boundary' | 'query'
  geojson_sql?: string
  style?: unknown
  popup_fields?: unknown
}

export interface ComponentSpec {
  slug: string
  name: string
  topic: Topic
  short_desc: string
  long_desc: string
  use_case: string
  dataset_ids: string[]
  time_range: string
  chart_types: string[]
  colors: string[]
  unit: string
  decimals: number
  chart_map_link?: unknown
  links: string[]
  status: 'draft' | 'published'
  queries: QuerySpec[]
  map_layers: MapLayerSpec[]
}

export interface ComponentSummary {
  slug: string
  name: string
  topic: Topic
  status: 'draft' | 'published'
  updated_at: string
  versions: number
  dashboards: string[]
}

export interface ComponentVersion {
  id: number
  note: string
  status: string
  created_at: string
  created_by: string | null
}

export interface PreviewCheck {
  label: string
  scope?: Scope
  kind: 'chart' | 'history' | 'layer'
  columns: string[]
  rows: unknown[][]
  row_count: number
  elapsed_ms: number
  data?: unknown
  error?: string
}

export interface Preview {
  county: string
  checks: PreviewCheck[]
}

const base = (slug: string) => `/admin/components/${encodeURIComponent(slug)}`

export async function listComponents(): Promise<ComponentSummary[]> {
  return (await getJson<ComponentSummary[]>('/admin/components')).data
}

export async function getComponentSpec(slug: string) {
  return (await getJson<{ spec: ComponentSpec; version: number }>(base(slug))).data
}

export async function previewComponent(spec: ComponentSpec, county?: string): Promise<Preview> {
  return (await sendJson<Preview>('POST', '/admin/components/preview', { spec, county }))!
}

export async function createComponent(spec: ComponentSpec, note: string): Promise<number> {
  return (await sendJson<{ version: number }>('POST', '/admin/components', { spec, note }))!.version
}

export async function saveComponent(
  spec: ComponentSpec,
  note: string,
  baseVersion: number,
): Promise<number> {
  const r = await sendJson<{ version: number }>('PUT', base(spec.slug), {
    spec,
    note,
    base_version: baseVersion,
  })
  return r!.version
}

export async function setComponentStatus(
  slug: string,
  status: 'draft' | 'published',
  baseVersion: number,
): Promise<number> {
  const r = await sendJson<{ version: number }>('POST', `${base(slug)}/status`, {
    status,
    base_version: baseVersion,
  })
  return r!.version
}

export async function getVersions(slug: string): Promise<ComponentVersion[]> {
  return (await getJson<ComponentVersion[]>(`${base(slug)}/versions`)).data
}

export async function getVersion(slug: string, id: number) {
  return (await getJson<{ spec: ComponentSpec; version: number }>(`${base(slug)}/versions/${id}`))
    .data
}

export async function restoreVersion(slug: string, id: number): Promise<number> {
  return (await sendJson<{ version: number }>('POST', `${base(slug)}/versions/${id}/restore`))!
    .version
}

export interface CountRow {
  value: string
  count: number
  active: number
}

export interface SurveyNote {
  updated_at: string
  identity: string
  purpose: string
  topics: string[]
  app_name: string
  app_url: string
  suggestion: string
  active: boolean
}

export interface SurveySummary {
  respondents: number
  active_respondents: number
  active_keys: number
  identity: CountRow[]
  purpose: CountRow[]
  topics: CountRow[]
  wants_push: CountRow[]
  with_app: number
  with_suggestion: number
}

export async function getSurveySummary(): Promise<SurveySummary> {
  return (await getJson<SurveySummary>('/admin/api-survey')).data
}

export interface SurveyNoteFilter {
  has: '' | 'suggestion' | 'app'
  identity: string
  purpose: string
  topic: string
  order: 'new' | 'old'
  page: number
}

export interface SurveyNotePage {
  notes: SurveyNote[]
  total: number
  page: number
  pages: number
  per_page: number
}

export async function getSurveyNotes(f: SurveyNoteFilter): Promise<SurveyNotePage> {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(f)) {
    if (v !== '' && !(k === 'order' && v === 'new') && !(k === 'page' && v === 1))
      q.set(k, String(v))
  }
  const qs = q.toString()
  return (await getJson<SurveyNotePage>(`/admin/api-survey/notes${qs ? `?${qs}` : ''}`)).data
}

export type AccountStatus = 'active' | 'idle' | 'revoked'

export interface UsageDay {
  day: string
  requests: number
  rejected: number
  accounts: number
}

export interface UsageAccount {
  user_id: number
  display_name: string
  prefix: string | null
  status: AccountStatus
  requests: number
  rejected: number
  days_used: number
  last_used_at: string | null
}

export interface ApiUsage {
  days: number
  idle_days: number
  daily_limit: number
  accounts: Record<AccountStatus | 'never_used', number>
  totals: {
    requests: number
    rejected: number
    accounts: number
    quota_hits: number
    avg_per_day: number
    avg_per_account: number
  }
  daily: UsageDay[]
  datasets: { dataset: string; requests: number }[]
  top: UsageAccount[]
}

export async function getApiUsage(days: number): Promise<ApiUsage> {
  return (await getJson<ApiUsage>(`/admin/api-usage?days=${days}`)).data
}

export async function revokeUserKey(userId: number): Promise<void> {
  await sendJson('DELETE', `/admin/users/${userId}/api-key`)
}

export interface AdminUser {
  id: number
  display_name: string
  role: 'user' | 'admin'
  status: 'active' | 'disabled'
  created_at: string
  last_login_at: string | null
}

export interface AdminUserDetail {
  user: AdminUser
  is_me: boolean
  has_email: boolean
  active_sessions: number
  last_seen_at: string | null
  providers: { provider: string; created_at: string }[]
  clients: {
    name: string
    client_id: string
    enabled: boolean
    created_at: string
    last_used_at: string | null
  }[]
  usage_today: { requests: number; bytes: number }
  usage_30d: { requests: number; bytes: number }
  survey: {
    identity: string
    purpose: string
    wants_push: string | null
    updated_at: string
  } | null
  events: { action: string; target: string; created_at: string }[]
}

export async function emailDigest(email: string): Promise<string> {
  const bytes = new TextEncoder().encode(email.trim().toLowerCase())
  const hash = await crypto.subtle.digest('SHA-256', bytes)
  return [...new Uint8Array(hash)].map((b) => b.toString(16).padStart(2, '0')).join('')
}

export async function searchUsersByEmail(email: string): Promise<AdminUser[]> {
  const found = await sendJson<AdminUser[]>('POST', '/admin/users/search', {
    email_sha256: await emailDigest(email),
  })
  return found ?? []
}

export async function getAdminUser(id: number): Promise<AdminUserDetail> {
  return (await getJson<AdminUserDetail>(`/admin/users/${id}`)).data
}

export async function updateAdminUser(
  id: number,
  change: Partial<Pick<AdminUser, 'role' | 'status'>>,
): Promise<void> {
  await sendJson('PATCH', `/admin/users/${id}`, change)
}

export interface DatasetHealth {
  id: string
  name: string
  agency: string
  url: string
  status: 'pending' | 'ok' | 'stale' | 'error' | 'processing'
  update_freq_seconds: number
  stale_after_seconds: number
  last_observed_at: string | null
  last_ingested_at: string | null
  last_error: string | null
  runs_today: number
  failures_today: number
}

export interface PipelineRun {
  id: number
  dataset: string
  started_at: string
  finished_at: string | null
  status: 'running' | 'success' | 'partial' | 'failed'
  rows_fetched: number
  rows_inserted: number
  warnings: string[]
  error: string | null
}

export async function getDatasetHealth(): Promise<DatasetHealth[]> {
  return (await getJson<DatasetHealth[]>('/admin/datasets')).data
}

export async function getPipelineRuns(dataset?: string): Promise<PipelineRun[]> {
  const qs = dataset ? `?dataset=${encodeURIComponent(dataset)}` : ''
  return (await getJson<PipelineRun[]>(`/admin/pipeline-runs${qs}`)).data
}

export interface AdminOverview {
  users: {
    total: number
    admins: number
    disabled: number
    new_7d: number
    active_7d: number
    sessions: number
  }
  api: {
    clients: number
    accounts: number
    requests_today: number
    bytes_today: number
    rejected_today: number
    requests_7d: number
  }
  datasets: Record<'ok' | 'stale' | 'error' | 'pending' | 'processing', number>
  problems: {
    id: string
    name: string
    status: 'stale' | 'error'
    last_ingested_at: string | null
    last_error: string | null
  }[]
  runs_24h: { total: number; failed: number }
  failures: { dataset: string; started_at: string; error: string | null }[]
  components: { published: number; draft: number; dashboards: number }
  days: { day: string; new_users: number; api_requests: number; pipeline_failures: number }[]
}

export async function getAdminOverview(): Promise<AdminOverview> {
  return (await getJson<AdminOverview>('/admin/overview')).data
}

export interface AdminApp extends MyApp {
  user_id: number
  display_name: string
}

export async function getShowcaseApps(status = ''): Promise<AdminApp[]> {
  const q = status ? `?status=${encodeURIComponent(status)}` : ''
  return (await getJson<AdminApp[]>(`/admin/apps${q}`, { credentials: 'same-origin' })).data
}

export async function reviewApp(
  id: number,
  action: 'approve' | 'reject' | 'remove',
  note = '',
  updatedAt = '',
): Promise<void> {
  await sendJson('POST', `/admin/apps/${id}/review`, { action, note, updated_at: updatedAt })
}

export async function checkApp(
  id: number,
  result: 'testing' | 'ok' | 'issue',
  note = '',
): Promise<void> {
  await sendJson('POST', `/admin/apps/${id}/check`, { result, note })
}

export interface MailVar {
  key: string
  label: string
  sample: string
}

export interface MailTemplate {
  key: string
  name: string
  subject: string
  body: string
  enabled: boolean
  updated_at: string
  updated_by: string | null
  vars: MailVar[]
}

export interface MailTemplateInput {
  subject: string
  body: string
  enabled?: boolean
}

export async function getMailTemplates(): Promise<{ sending: boolean; templates: MailTemplate[] }> {
  return (await getJson<{ sending: boolean; templates: MailTemplate[] }>('/admin/mail-templates'))
    .data
}

export async function saveMailTemplate(key: string, input: MailTemplateInput): Promise<void> {
  await sendJson('PUT', `/admin/mail-templates/${key}`, input)
}

export async function previewMailTemplate(
  key: string,
  input: MailTemplateInput,
): Promise<{ subject: string; body: string; html: string }> {
  return (await sendJson<{ subject: string; body: string; html: string }>(
    'POST',
    `/admin/mail-templates/${key}/preview`,
    input,
  ))!
}

export async function testMailTemplate(key: string): Promise<string> {
  return (await sendJson<{ to: string }>('POST', `/admin/mail-templates/${key}/test`))!.to
}

export interface QueuedMail {
  id: number
  template: string
  name: string
  status: 'pending' | 'sending' | 'sent' | 'failed' | 'skipped'
  attempts: number
  last_error: string
  created_at: string
  next_attempt_at: string
  sent_at: string | null
}

export interface MailQueue {
  sending: boolean
  sandbox: boolean
  counts: Record<QueuedMail['status'], number>
  recent: QueuedMail[]
  daily_limit: number
  sent_today: number
  total: number
  page: number
  pages: number
  per_page: number
}

export interface MailQueueFilter {
  status?: QueuedMail['status'] | ''
  template?: string
  page?: number
}

export async function getMailQueue(f: MailQueueFilter = {}): Promise<MailQueue> {
  const q = new URLSearchParams()
  if (f.status) q.set('status', f.status)
  if (f.template) q.set('template', f.template)
  if (f.page && f.page > 1) q.set('page', String(f.page))
  const qs = q.toString()
  return (await getJson<MailQueue>(`/admin/mail-queue${qs ? `?${qs}` : ''}`)).data
}

export async function retryMail(id: number): Promise<void> {
  await sendJson('POST', `/admin/mail-queue/${id}/retry`)
}

export interface MailSuppression {
  id: number
  reason: 'hard_bounce' | 'spam' | 'invalid_email' | 'blocked'
  detail: string
  user: string | null
  created_at: string
}

export async function getMailSuppressions(): Promise<MailSuppression[]> {
  return (await getJson<MailSuppression[]>('/admin/mail-suppressions')).data
}

export async function deleteMailSuppression(id: number): Promise<void> {
  await sendJson('DELETE', `/admin/mail-suppressions/${id}`)
}

export type ChannelKind = 'discord' | 'slack' | 'telegram' | 'json'

export interface NotifyChannel {
  id: number
  name: string
  kind: ChannelKind
  hint: string
  events: string[]
  enabled: boolean
  updated_at: string
  last_at: string | null
  last_ok: boolean | null
  last_error: string
}

export interface OutboxRow {
  id: number
  channel: string
  event: string
  title: string
  status: 'pending' | 'sending' | 'sent' | 'failed'
  attempts: number
  last_error: string
  created_at: string
  sent_at: string | null
}

export interface ChannelList {
  channels: NotifyChannel[]
  recent: OutboxRow[]
  events: { key: string; label: string }[]
  kinds: ChannelKind[]
  can_save: boolean
}

export interface ChannelInput {
  name: string
  kind: ChannelKind
  url: string
  token: string
  chat: string
  secret: string
  events: string[]
  enabled: boolean
}

export async function getChannels(): Promise<ChannelList> {
  return (await getJson<ChannelList>('/admin/channels')).data
}

export async function createChannel(input: ChannelInput): Promise<void> {
  await sendJson('POST', '/admin/channels', input)
}

export async function updateChannel(id: number, input: ChannelInput): Promise<void> {
  await sendJson('PUT', `/admin/channels/${id}`, input)
}

export async function deleteChannel(id: number): Promise<void> {
  await sendJson('DELETE', `/admin/channels/${id}`)
}

export async function testChannel(id: number): Promise<void> {
  await sendJson('POST', `/admin/channels/${id}/test`)
}

export interface AdminFeedback extends FeedbackDetail {
  user_id: number
  user_name: string
  anonymous: boolean
  hidden_at: string | null
  hidden_note: string
  agencies: string[]
}

export async function getAdminFeedback(): Promise<AdminFeedback[]> {
  return (await getJson<AdminFeedback[]>('/admin/feedback')).data
}

export async function updateFeedback(
  id: number,
  body: {
    status: FeedbackStatus
    forwarded_to: string[]
    hidden: boolean
    hidden_note: string
    dataset_name: string
    data_fields: string
  },
): Promise<void> {
  await sendJson('PUT', `/admin/feedback/${id}`, body)
}

export async function getAdminFeedbackDetail(id: number): Promise<AdminFeedback> {
  return (await getJson<AdminFeedback>(`/admin/feedback/${id}`)).data
}

export async function createFeedbackReply(id: number, body: string): Promise<void> {
  await sendJson('POST', `/admin/feedback/${id}/replies`, { body })
}

export async function updateFeedbackReply(
  id: number,
  reply: number,
  change: { body?: string; hidden?: boolean },
): Promise<void> {
  await sendJson('PATCH', `/admin/feedback/${id}/replies/${reply}`, change)
}

export interface ReplySignature {
  signature: string
  default: string
}

export async function getReplySignature(): Promise<ReplySignature> {
  return (await getJson<ReplySignature>('/admin/reply-signature')).data
}

export async function setReplySignature(signature: string): Promise<ReplySignature> {
  return (await sendJson<ReplySignature>('PUT', '/admin/reply-signature', { signature }))!
}

export interface PartnerInput {
  name: string
  group: PartnerKind
  description: string
  url: string
  logo: string
  logo_round: boolean
  listed: boolean
  sort: number
}

export async function getAdminPartners(): Promise<Partner[]> {
  return (await getJson<Partner[]>('/admin/partners')).data
}

export async function createPartner(input: PartnerInput): Promise<number> {
  return (await sendJson<{ id: number }>('POST', '/admin/partners', input))!.id
}

export async function updatePartner(id: number, input: PartnerInput): Promise<void> {
  await sendJson('PUT', `/admin/partners/${id}`, input)
}

export async function deletePartner(id: number): Promise<void> {
  await sendJson('DELETE', `/admin/partners/${id}`)
}

export async function uploadPartnerLogo(id: number, file: File): Promise<string> {
  const res = await fetch(`${API_BASE}/admin/partners/${id}/logo`, {
    method: 'PUT',
    credentials: 'same-origin',
    headers: { 'Content-Type': file.type || 'application/octet-stream' },
    body: file,
  })
  if (!res.ok) {
    const body = await res.json().catch(() => null)
    const err = new ApiError(
      res.status,
      body?.error?.code ?? 'error',
      body?.error?.message ?? '上傳失敗',
    )
    askReauth(err, location.pathname + location.search)
    throw err
  }
  return ((await res.json()) as { data: { logo: string } }).data.logo
}

export async function issueBadge(partnerId: number, kind: BadgeKind): Promise<string> {
  return (await sendJson<{ code: string }>('POST', `/admin/partners/${partnerId}/badges`, {
    kind,
  }))!.code
}

export async function revokeBadge(code: string, reason: string): Promise<void> {
  await sendJson('POST', `/admin/partner-badges/${code}/revoke`, { reason })
}

export async function addPartnerMember(partnerId: number, userId: number): Promise<void> {
  await sendJson('POST', `/admin/partners/${partnerId}/members`, { user_id: userId })
}

export async function removePartnerMember(partnerId: number, userId: number): Promise<void> {
  await sendJson('DELETE', `/admin/partners/${partnerId}/members/${userId}`)
}

export async function getPartnerApplications(): Promise<PartnerApplication[]> {
  return (await getJson<PartnerApplication[]>('/admin/partner-applications')).data
}

export async function approveApplication(
  id: number,
  input: { partner_id: number; group: PartnerKind; description: string; note: string },
): Promise<{ partner_id: number; code: string; existing: boolean }> {
  return (await sendJson<{ partner_id: number; code: string; existing: boolean }>(
    'POST',
    `/admin/partner-applications/${id}/approve`,
    input,
  ))!
}

export async function requestApplicationInfo(id: number, note: string): Promise<void> {
  await sendJson('POST', `/admin/partner-applications/${id}/request-info`, { note })
}

export async function rejectApplication(id: number, note: string): Promise<void> {
  await sendJson('POST', `/admin/partner-applications/${id}/reject`, { note })
}

export type PushTrigger = 'new_item' | 'threshold' | 'change' | 'weather_change'

export interface PushTemplate {
  id: number
  key: string
  name: string
  description: string
  component_slug: string
  dataset_id: string
  trigger: PushTrigger
  scope: 'national' | 'county'
  direction?: 'up' | 'down' | ''
  threshold: number | null
  threshold_min: number | null
  threshold_max: number | null
  custom_threshold: boolean
  cooldown_minutes: number
  title_template: string
  body_template: string
  enabled: boolean
  component_active?: boolean
}

export interface PushStats {
  devices: number
  templates: {
    template_id: number
    subscribers: number
    sent_today: number
    failed_today: number
  }[]
  daily: { day: string; template_key: string; sent: number; failed: number }[]
}

export interface PushPreview {
  county: string
  title: string
  body: string
}

export async function getPushTemplates(): Promise<PushTemplate[]> {
  return (await getJson<PushTemplate[]>('/admin/push/templates')).data
}

export async function savePushTemplate(t: PushTemplate): Promise<void> {
  if (t.id) await sendJson('PUT', `/admin/push/templates/${t.id}`, t)
  else await sendJson('POST', '/admin/push/templates', t)
}

export async function previewPushTemplate(t: PushTemplate): Promise<PushPreview[]> {
  return (await sendJson<PushPreview[]>('POST', '/admin/push/preview', t)) ?? []
}

export async function sendPushTest(
  deviceId: string,
  template: string,
  title: string,
  body: string,
): Promise<void> {
  await sendJson('POST', '/admin/push/test', { device_id: deviceId, template, title, body })
}

export async function getPushStats(): Promise<PushStats> {
  return (await getJson<PushStats>('/admin/push/stats')).data
}

export interface DiagnosticRow {
  id: number
  kind: 'diagnostic' | 'metric'
  app_version: string
  os_version: string
  device_model: string
  crashes: number
  hangs: number
  size: number
  created_at: string
}

export interface DiagnosticGroup {
  app_version: string
  device_model: string
  reports: number
  crashes: number
  hangs: number
}

export async function getDiagnostics(): Promise<{
  recent: DiagnosticRow[]
  groups: DiagnosticGroup[]
}> {
  return (
    await getJson<{ recent: DiagnosticRow[]; groups: DiagnosticGroup[] }>('/admin/diagnostics')
  ).data
}

export function diagnosticRawUrl(id: number) {
  return `${API_BASE}/admin/diagnostics/${id}/raw`
}
