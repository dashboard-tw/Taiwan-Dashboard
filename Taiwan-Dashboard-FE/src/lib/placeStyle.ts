// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export const PLACE_STYLE: Record<string, { icon: string; color: string }> = {
  toilet: { icon: 'wc', color: '#0284c7' },
  convenience: { icon: 'local_convenience_store', color: '#ea580c' },
  supermarket: { icon: 'local_grocery_store', color: '#b45309' },
  cafe: { icon: 'local_cafe', color: '#7c4a1e' },
  park: { icon: 'park', color: '#16a34a' },
  library: { icon: 'local_library', color: '#7c3aed' },
  sports: { icon: 'sports_basketball', color: '#0d9488' },
  aed: { icon: 'monitor_heart', color: '#dc2626' },
  shelter: { icon: 'night_shelter', color: '#9333ea' },
  fuel: { icon: 'local_gas_station', color: '#475569' },
  ev: { icon: 'ev_station', color: '#2563eb' },
  bike: { icon: 'pedal_bike', color: '#ca8a04' },
  parking: { icon: 'local_parking', color: '#64748b' },
  ltc: { icon: 'elderly', color: '#db2777' },
  childcare: { icon: 'child_care', color: '#e11d48' },
  attraction: { icon: 'photo_camera', color: '#059669' },
  hotel: { icon: 'hotel', color: '#4f46e5' },
}

export const PLACE_GROUPS = ['生活', '安全', '交通', '照顧', '旅遊']

export const DEFAULT_PLACES = ['toilet', 'convenience']

export function placeStyle(id: string) {
  return PLACE_STYLE[id] ?? { icon: 'place', color: '#64748b' }
}
