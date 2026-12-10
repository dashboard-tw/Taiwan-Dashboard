// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { getJson, sendJson } from './client'
import type { BadgeKind, PartnerKind } from '../lib/partners'

export interface PartnerBadge {
  code: string
  kind: BadgeKind
  issued_at: string
  revoked_at: string | null
  revoke_reason?: string
}

export interface PartnerMember {
  user_id: number
  display_name: string
  added_at: string
}

export interface Partner {
  id: number
  name: string
  group: PartnerKind
  description: string
  url: string
  logo: string
  logo_url: string
  logo_round: boolean
  listed: boolean
  sort: number
  badges: PartnerBadge[]
  members?: PartnerMember[]
}

export interface PublicBadge extends PartnerBadge {
  partner: { name: string; description: string; url: string }
}

export async function getPartners(): Promise<Partner[]> {
  return (await getJson<Partner[]>('/partners')).data
}

export async function getBadge(code: string): Promise<PublicBadge> {
  return (await getJson<PublicBadge>(`/partners/badges/${encodeURIComponent(code)}`)).data
}

export async function getMyPartners(): Promise<Partner[]> {
  return (await getJson<Partner[]>('/me/partners')).data
}

export type ApplicationStatus = 'pending' | 'approved' | 'rejected' | 'withdrawn'

export interface PartnerApplication {
  id: number
  user_id?: number
  applicant?: string
  name: string
  url: string
  kind: BadgeKind
  description: string
  status: ApplicationStatus
  review_note: string
  partner_id: number | null
  badge_code: string
  created_at: string
  reviewed_at: string | null
}

export type ApplicationInput = Pick<PartnerApplication, 'name' | 'url' | 'kind' | 'description'>

export async function getMyApplications(): Promise<PartnerApplication[]> {
  return (await getJson<PartnerApplication[]>('/me/partner-applications')).data
}

export async function applyPartner(input: ApplicationInput): Promise<void> {
  await sendJson('POST', '/me/partner-applications', input)
}

export async function withdrawApplication(id: number): Promise<void> {
  await sendJson('POST', `/me/partner-applications/${id}/withdraw`)
}
