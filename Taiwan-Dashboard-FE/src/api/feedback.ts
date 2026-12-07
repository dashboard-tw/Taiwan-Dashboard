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
  forwarded_to: string[]
  forwarded_at: string | null
  created_at: string
  replied_at: string | null
}

export interface FeedbackDetail extends FeedbackItem {
  body: string
  reply: string
}

export interface FeedbackPage {
  items: FeedbackItem[]
  total: number
  counts: Record<FeedbackKind, number>
  perPage: number
}

export async function getFeedback(kind: FeedbackKind | '', q: string, page: number) {
  const params = new URLSearchParams()
  if (kind) params.set('kind', kind)
  if (q) params.set('q', q)
  if (page > 1) params.set('page', String(page))
  const qs = params.toString()
  const r = await getJson<FeedbackItem[]>(`/feedback${qs ? `?${qs}` : ''}`)
  const meta = r.meta as { total: number; counts: Record<FeedbackKind, number>; per_page: number }
  return { items: r.data, total: meta.total, counts: meta.counts, perPage: meta.per_page }
}

export async function getFeedbackDetail(id: number): Promise<FeedbackDetail> {
  return (await getJson<FeedbackDetail>(`/feedback/${id}`)).data
}

export interface FeedbackInput {
  kind: FeedbackKind
  title: string
  body: string
  component: string
  anonymous: boolean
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
