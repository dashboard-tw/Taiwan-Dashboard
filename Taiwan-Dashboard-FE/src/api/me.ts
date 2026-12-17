// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { getJson, sendJson } from './client'

export interface Account {
  id: number
  display_name: string
  role: 'user' | 'admin'
  created_at: string
  rename_after: string | null
  providers: string[]
  has_email: boolean
}

export async function getAccount(): Promise<Account> {
  return (await getJson<Account>('/me/account')).data
}

export async function renameAccount(
  displayName: string,
): Promise<{ display_name: string; rename_after: string | null }> {
  const r = await sendJson<{ display_name: string; rename_after: string | null }>(
    'PUT',
    '/me/account',
    { display_name: displayName },
  )
  return r ?? { display_name: displayName, rename_after: null }
}

export async function startLinkProvider(provider: string): Promise<string> {
  const r = await sendJson<{ redirect_url: string }>(
    'POST',
    `/auth/${encodeURIComponent(provider)}/link`,
  )
  return r!.redirect_url
}

export async function unlinkProvider(provider: string): Promise<void> {
  await sendJson('DELETE', `/me/identities/${encodeURIComponent(provider)}`)
}

export async function deleteAccount(email?: string): Promise<void> {
  await sendJson('DELETE', '/me', email === undefined ? { confirm: true } : { email })
}

export interface Device {
  id: number
  created_at: string
  last_seen_at: string | null
  expires_at: string
  ip: string
  user_agent: string
  current: boolean
}

export async function getDevices(): Promise<Device[]> {
  return (await getJson<Device[]>('/me/devices')).data
}

export async function signOutDevice(id: number): Promise<void> {
  await sendJson('DELETE', `/me/devices/${id}`)
}

export async function signOutOtherDevices(): Promise<number> {
  return (await sendJson<{ signed_out: number }>('DELETE', '/me/devices'))?.signed_out ?? 0
}

export interface ApiClient {
  id: number
  name: string
  client_id: string
  secret_hint: string
  enabled: boolean
  created_at: string
  last_used_at: string | null
}

export interface DayUsage {
  day: string
  requests: number
  bytes: number
  rejected: number
}

export interface KeyDayUsage {
  key_id: number
  day: string
  requests: number
  bytes: number
  rejected: number
}

export interface ToolDayUsage {
  tool: string
  day: string
  calls: number
}

export interface ApiSurvey {
  identity: string
  purpose: string
  app_name: string
  app_url: string
  topics: string[]
  wants_push?: string | null
  terms_version?: string
  updated_at?: string
}

export interface ApiClientsState {
  clients: ApiClient[]
  max_clients: number
  used_today: { requests: number; bytes: number }
  mcp_calls_today: number
  usage: DayUsage[]
  usage_long: DayUsage[]
  usage_by_key: KeyDayUsage[]
  usage_prev_total: number
  mcp_usage: ToolDayUsage[]
  tier: 'free' | 'partner' | 'dev'
  limits: { PerDay: number; PerMinute: number; BytesPerDay: number; Unlimited?: boolean }
  partner_limits: { PerDay: number; PerMinute: number; BytesPerDay: number }
  token_ttl: number
  survey: ApiSurvey | null
  terms_version: string
  /** 開發帳號：不用填調查，沒有憑證數與額度限制 */
  dev?: boolean
}

export async function saveApiSurvey(s: ApiSurvey): Promise<void> {
  await sendJson('PUT', '/me/api-survey', {
    identity: s.identity,
    purpose: s.purpose,
    app_name: s.app_name,
    app_url: s.app_url,
    topics: s.topics,
    wants_push: s.wants_push,
    agree_terms: true,
  })
}

export async function getApiClients(): Promise<ApiClientsState> {
  return (await getJson<ApiClientsState>('/me/api-clients')).data
}

export async function createApiClient(
  name: string,
): Promise<{ client: ApiClient; client_secret: string }> {
  return (await sendJson<{ client: ApiClient; client_secret: string }>('POST', '/me/api-clients', {
    name,
  }))!
}

export async function rotateClientSecret(id: number): Promise<string> {
  return (await sendJson<{ client_secret: string }>('POST', `/me/api-clients/${id}/secret`))!
    .client_secret
}

export async function setClientEnabled(id: number, enabled: boolean): Promise<void> {
  await sendJson('PATCH', `/me/api-clients/${id}`, { enabled })
}

export async function deleteApiClient(id: number): Promise<void> {
  await sendJson('DELETE', `/me/api-clients/${id}`)
}

export interface OAuthApp {
  id: number
  name: string
  client_uri: string
  created_at: string
  last_used_at: string | null
  brand: '' | 'claude' | 'antigravity' | 'chatgpt' | 'vscode' | 'cursor'
}

export async function getOAuthApps(): Promise<OAuthApp[]> {
  return (await getJson<OAuthApp[]>('/me/oauth-apps')).data
}

export async function revokeOAuthApp(id: number): Promise<void> {
  await sendJson('DELETE', `/me/oauth-apps/${id}`)
}

export interface OAuthRequestInfo {
  error?: string
  message?: string
  redirect?: string
  client?: { name: string; uri: string; verified_host: string }
  redirect_host?: string
  authorized_before?: boolean
}

export async function getOAuthRequest(query: string): Promise<OAuthRequestInfo> {
  return (await getJson<OAuthRequestInfo>(`/oauth/authorize${query}`)).data
}

export async function decideOAuth(query: string, approve: boolean): Promise<string> {
  const r = await sendJson<{ redirect: string }>('POST', '/oauth/authorize', { query, approve })
  return r!.redirect
}

export interface Preferences {
  county_code: string | null
  hidden_topics: string[]
  updated_at: string
  updated_by: 'web' | 'ios' | 'android'
}

export interface PreferencesState {
  prefs: Preferences | null
  appLinked: boolean
  appStore: string
  playStore: string
}

export async function getPreferences(): Promise<PreferencesState> {
  const r = await getJson<Preferences | null>('/me/preferences')
  const s = (k: string) => (typeof r.meta?.[k] === 'string' ? (r.meta[k] as string) : '')
  return {
    prefs: r.data,
    appLinked: r.meta?.app_linked === true,
    appStore: s('app_store'),
    playStore: s('play_store'),
  }
}

export async function savePreferences(
  p: Pick<Preferences, 'county_code' | 'hidden_topics'>,
  ifUpdatedAt: string | null,
): Promise<Preferences> {
  return (await sendJson<Preferences>('PUT', '/me/preferences', {
    ...p,
    if_updated_at: ifUpdatedAt,
  })) as Preferences
}
