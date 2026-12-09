// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { getJson, sendJson } from './client'

export type FeedbackKind = 'want' | 'issue'
export type FeedbackStatus = 'open' | 'forwarded' | 'replied' | 'done' | 'declined'

export const FEEDBACK_KINDS: { value: FeedbackKind; label: string }[] = [
  { value: 'want', label: '想要的資料' },
  { value: 'issue', label: '資料有問題' },
]

export function kindLabel(kind: FeedbackKind) {
  return FEEDBACK_KINDS.find((k) => k.value === kind)?.label ?? kind
}

export function statusLabel(status: FeedbackStatus, kind: FeedbackKind) {
  switch (status) {
    case 'forwarded':
      return '已轉交機關'
    case 'replied':
      return '已回覆'
    case 'done':
      return kind === 'want' ? '已上線' : '已修正'
    case 'declined':
      return '暫不處理'
    default:
      return '未回覆'
  }
}

export interface FeedbackItem {
  id: number
  kind: FeedbackKind
  title: string
  component: string
  component_name: string
  author: string | null
  status: FeedbackStatus
  votes: number
  views: number
  forwarded_to: string[]
  forwarded_at: string | null
  created_at: string
  replied_at: string | null
}

export interface FeedbackReply {
  id: number
  signature: string
  body: string
  created_at: string
  edited_at: string | null
  hidden?: boolean
}

export interface FeedbackDetail extends FeedbackItem {
  body: string
  replies: FeedbackReply[]
  dataset_name: string
  data_fields: string
  suggested_agency: string
  identity: string
  industry: string
}

export interface FeedbackOptions {
  identities: string[]
  agencies: string[]
  industries: string[]
}

export async function getFeedbackOptions(): Promise<FeedbackOptions> {
  return (await getJson<FeedbackOptions>('/feedback/options')).data
}

export type FeedbackSort =
  'id_desc' | 'id_asc' | 'votes_desc' | 'votes_asc' | 'views_desc' | 'views_asc'

export interface FeedbackQuery {
  kind: FeedbackKind
  q: string
  status: FeedbackStatus | ''
  agency: string
  sort: FeedbackSort
  page: number
}

export interface FeedbackPage {
  items: FeedbackItem[]
  total: number
  counts: Record<FeedbackKind, number>
  agencies: string[]
  perPage: number
}

export async function getFeedback(f: FeedbackQuery): Promise<FeedbackPage> {
  const params = new URLSearchParams({ kind: f.kind })
  if (f.q) params.set('q', f.q)
  if (f.status) params.set('status', f.status)
  if (f.agency) params.set('agency', f.agency)
  if (f.sort !== 'id_desc') params.set('sort', f.sort)
  if (f.page > 1) params.set('page', String(f.page))
  const r = await getJson<FeedbackItem[]>(`/feedback?${params}`)
  const meta = r.meta as {
    total: number
    counts: Record<FeedbackKind, number>
    agencies?: string[]
    per_page: number
  }
  return {
    items: r.data,
    total: meta.total,
    counts: meta.counts,
    agencies: meta.agencies ?? [],
    perPage: meta.per_page,
  }
}

export async function getFeedbackDetail(id: number): Promise<FeedbackDetail> {
  return (await getJson<FeedbackDetail>(`/feedback/${id}`)).data
}

export async function recordFeedbackView(id: number) {
  await sendJson('POST', `/feedback/${id}/view`)
}

export interface FeedbackInput {
  kind: FeedbackKind
  title: string
  body: string
  component: string
  anonymous: boolean
  dataset_name: string
  data_fields: string
  suggested_agency: string
  identity: string
  industry: string
}

export async function createFeedback(input: FeedbackInput): Promise<number> {
  const r = await sendJson<{ id: number }>('POST', '/me/feedback', input)
  return r!.id
}

export async function getMyVotes(): Promise<number[]> {
  return (await getJson<number[]>('/me/feedback-votes')).data
}

export async function setVote(id: number, on: boolean): Promise<number> {
  const r = await sendJson<{ votes: number }>(on ? 'PUT' : 'DELETE', `/me/feedback/${id}/vote`)
  return r!.votes
}
