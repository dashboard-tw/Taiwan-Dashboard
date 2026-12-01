// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// 送到 GTM 的 dataLayer，GTM 再轉給 GA。不要放名稱、Email 等個人資料
export type TrackEvent =
  | 'login'
  | 'share'
  | 'chart_download'
  | 'embed_copy'
  | 'county_select'
  | 'api_credential_create'
  | 'showcase_submit'
  | 'intro_video_play'

const MEASUREMENT_ID = 'G-YRND6B0FRQ'
const INTERNAL = /^\/(admin|test)(\/|$)/

// 後台與警報測試頁不送 GA
export function allowAnalytics(path: string) {
  if (typeof window === 'undefined') return
  ;(window as unknown as Record<string, unknown>)[`ga-disable-${MEASUREMENT_ID}`] =
    INTERNAL.test(path)
}

export function track(event: TrackEvent, params: Record<string, string> = {}) {
  if (typeof window === 'undefined') return
  const w = window as Window & { dataLayer?: unknown[] }
  w.dataLayer?.push({ event, ...params })
}
