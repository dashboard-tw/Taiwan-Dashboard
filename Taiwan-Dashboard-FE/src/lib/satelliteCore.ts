// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export const OBSERVER = { lat: 23.7, lon: 120.96, heightKm: 0.1 }
export const ISS = 25544
export const MIN_ELEVATION = 10

export const ORBITS = [
  { id: 0, label: '低軌道', color: '#67e8f9' },
  { id: 1, label: '中軌道', color: '#4ade80' },
  { id: 2, label: '同步軌道', color: '#fb923c' },
  { id: 3, label: '高橢圓軌道', color: '#f472b6' },
] as const

export const GROUPS = [
  { id: 0, label: '星鏈', color: '#67e8f9', match: /^STARLINK/ },
  { id: 1, label: 'OneWeb', color: '#fbbf24', match: /^ONEWEB/ },
  { id: 2, label: '千帆', color: '#c084fc', match: /^QIANFAN|^QIANFENG/ },
  { id: 3, label: '柯伊伯', color: '#2dd4bf', match: /^KUIPER/ },
  { id: 4, label: 'GPS', color: '#4ade80', match: /^(NAVSTAR|GPS )/ },
  { id: 5, label: '北斗', color: '#f87171', match: /^BEIDOU/ },
  { id: 6, label: '伽利略', color: '#818cf8', match: /^GALILEO|^GSAT0/ },
  { id: 7, label: '格洛納斯', color: '#fb923c', match: /^COSMOS 2[45]\d\d \(GLONASS/ },
  { id: 8, label: '銥星', color: '#f472b6', match: /^IRIDIUM/ },
  { id: 9, label: '太空站', color: '#ffffff', match: /^ISS \(|^CSS \(/ },
  { id: 10, label: '其他', color: '#64748b', match: /.*/ },
] as const

const EUROPE = new Set(
  'UK FR ESA GER IT EUME EUTE LUXE SPN NETH SWED NOR FIN DEN BEL AUT POL CZE SWTZ GREC POR EST LTU IRL HUN SVK SVN BGR ROM LVA CRO'.split(
    ' ',
  ),
)

export const COUNTRIES = [
  { id: 0, label: '美國', color: '#60a5fa', test: (o: string) => o === 'US' },
  { id: 1, label: '中國', color: '#f87171', test: (o: string) => o === 'PRC' },
  { id: 2, label: '俄羅斯', color: '#fb923c', test: (o: string) => o === 'CIS' },
  { id: 3, label: '歐洲', color: '#a78bfa', test: (o: string) => EUROPE.has(o) },
  { id: 4, label: '日本', color: '#f472b6', test: (o: string) => o === 'JPN' },
  { id: 5, label: '印度', color: '#34d399', test: (o: string) => o === 'IND' },
  { id: 6, label: '臺灣', color: '#fde047', test: (o: string) => o === 'ROC' },
  { id: 7, label: '其他', color: '#94a3b8', test: () => true },
] as const

export function countryOf(owner: string): number {
  return COUNTRIES.find((c) => c.test(owner))!.id
}

export const TAIWAN_OWNER = 'ROC'

export function orbitClass(meanMotion: number, eccentricity: number): number {
  if (eccentricity >= 0.25) return 3
  const period = 1440 / meanMotion
  if (period < 128) return 0
  if (period >= 1400 && period <= 1500) return 2
  return 1
}

export function groupOf(name: string): number {
  return GROUPS.find((g) => g.match.test(name))!.id
}
