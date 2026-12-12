// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export type PartnerKind = 'founder' | 'data' | 'hosting' | 'tech' | 'support' | 'referral' | 'other'

export type BadgeKind = 'ops' | 'data' | 'tech'

export type OrgType = 'company' | 'nonprofit' | 'school' | 'community' | 'individual'

export type PartnerPeriod = 'long' | 'term' | 'once'

export const BADGE_KINDS: {
  kind: BadgeKind
  label: string
  desc: string
  short: string
  color: string
}[] = [
  {
    kind: 'ops',
    label: '營運協力',
    desc: '支持本站營運的單位',
    short: '經費、雲端額度、網域、推廣',
    color: '#6a3fb0',
  },
  {
    kind: 'data',
    label: '資料協力',
    desc: '提供或協助整理資料的單位',
    short: '提供資料、回報錯誤、說明欄位',
    color: '#1f5fb8',
  },
  {
    kind: 'tech',
    label: '技術協力',
    desc: '提供主機、工具或技術的單位',
    short: '主機、軟體授權、開發、資安檢測',
    color: '#8a5a00',
  },
]

export function badgeColor(kind: BadgeKind) {
  return BADGE_KINDS.find((k) => k.kind === kind)?.color ?? 'var(--border-strong)'
}

export const BADGE_STYLES = [
  { style: 'light', label: '淺色版', use: '白色或淺色背景', dark: false },
  { style: 'dark', label: '深色版', use: '黑色或深色背景', dark: true },
  { style: 'black', label: '黑色單色版', use: '淺色背景、黑白印刷', dark: false },
  { style: 'white', label: '白色單色版', use: '深色背景', dark: true },
] as const

export const PARTNER_KINDS: { kind: PartnerKind; label: string }[] = [
  { kind: 'founder', label: '發起與維護' },
  { kind: 'data', label: '提供資料' },
  { kind: 'hosting', label: '贊助主機' },
  { kind: 'tech', label: '技術合作' },
  { kind: 'support', label: '支持本站' },
  { kind: 'referral', label: '互相推薦' },
  { kind: 'other', label: '其他' },
]

export function partnerGroups<T extends { group: PartnerKind }>(list: T[]) {
  return PARTNER_KINDS.map((k) => ({ ...k, items: list.filter((p) => p.group === k.kind) })).filter(
    (g) => g.items.length > 0,
  )
}

export function badgeLabel(kind: BadgeKind) {
  return BADGE_KINDS.find((k) => k.kind === kind)?.label ?? ''
}

export function badgeFile(kind: BadgeKind | 'supporter', style: string) {
  return `/badges/partners/dashboard-tw-${kind}-${style}.svg`
}

export function badgeSnippet(code: string, kind: BadgeKind, popup: boolean, name = '') {
  const href = `https://dashboard.tw/partners/badge/${code}`
  const title = `這是臺灣儀表板的合作夥伴${name ? `：${name}` : ''}&#10;合作類別：${badgeLabel(kind)}&#10;點徽章查看認證內容`
  const open = popup
    ? `onclick="window.open(this.href,'dtw-badge','width=480,height=640');return false;"`
    : 'target="_blank"'
  return (
    `<a href="${href}"\n   title="${title}"\n   ${open}>\n` +
    `  <img src="(你下載的徽章位置)" width="180" height="28" alt="${badgeLabel(kind)}｜臺灣儀表板" />\n` +
    `</a>`
  )
}

export const SUPPORTER_SIZE = { width: 141, height: 28 }

export const SUPPORTER_ZIP = '/badges/partners/dashboard-tw-supporter.zip'

export function supporterSnippet(markdown: boolean) {
  if (markdown) return '[![我支持臺灣儀表板](你下載的徽章位置)](https://dashboard.tw/)'
  return (
    `<a href="https://dashboard.tw/" title="我支持臺灣儀表板" target="_blank">\n` +
    `  <img src="(你下載的徽章位置)" width="${SUPPORTER_SIZE.width}" height="${SUPPORTER_SIZE.height}" alt="我支持臺灣儀表板" />\n` +
    `</a>`
  )
}

export const ORG_TYPES: { value: OrgType; label: string }[] = [
  { value: 'company', label: '公司' },
  { value: 'nonprofit', label: '非營利組織' },
  { value: 'school', label: '學校或研究單位' },
  { value: 'community', label: '社群' },
  { value: 'individual', label: '個人' },
]

export const PERIODS: { value: PartnerPeriod; label: string }[] = [
  { value: 'long', label: '長期' },
  { value: 'term', label: '一段時間' },
  { value: 'once', label: '單次' },
]
