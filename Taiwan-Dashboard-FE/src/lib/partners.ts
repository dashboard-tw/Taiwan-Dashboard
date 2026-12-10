// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export type PartnerKind = 'founder' | 'data' | 'hosting' | 'tech' | 'support' | 'referral' | 'other'

export interface Partner {
  name: string
  kind: PartnerKind
  desc: string
  url?: string
  logo?: string
  logoWidth?: number
  logoHeight?: number
  round?: boolean
}

export const PARTNER_KINDS: { kind: PartnerKind; label: string }[] = [
  { kind: 'founder', label: '發起與維護' },
  { kind: 'data', label: '提供資料' },
  { kind: 'hosting', label: '贊助主機' },
  { kind: 'tech', label: '技術合作' },
  { kind: 'support', label: '支持本站' },
  { kind: 'referral', label: '互相推薦' },
  { kind: 'other', label: '其他' },
]

export const PARTNERS: Partner[] = [
  {
    name: '雲際科技工作室',
    kind: 'founder',
    desc: '發起臺灣儀表板，負責網站的開發、資料整理與日常維護。',
    url: 'https://cloudxact.com/',
    logo: '/partners/cloudxact.svg',
    logoWidth: 40,
    logoHeight: 40,
  },
  {
    name: 'Kevin',
    kind: 'founder',
    desc: '雲際科技工作室創辦人，學生開發者。',
    url: 'https://kevin.com.tw/',
    logo: '/partners/kevin.webp',
    logoWidth: 56,
    logoHeight: 56,
    round: true,
  },
  {
    name: 'NothingHost',
    kind: 'support',
    desc: '支持臺灣儀表板的營運，協助網站持續提供免費的資料與服務。',
    url: 'https://nothinghost.net/',
    logo: '/partners/nothinghost.png',
    logoWidth: 40,
    logoHeight: 40,
  },
]

export function partnerGroups(list: Partner[] = PARTNERS) {
  return PARTNER_KINDS.map((k) => ({ ...k, items: list.filter((p) => p.kind === k.kind) })).filter(
    (g) => g.items.length > 0,
  )
}
