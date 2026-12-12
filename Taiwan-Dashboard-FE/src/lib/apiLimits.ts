// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// 必須和 backend/internal/auth/apikey.go 的 Tiers、MaxClients、TokenTTL 一致，後端測試會比對。
export const API_LIMITS = {
  free: { perDay: 600, perMinute: 30, mbPerDay: 300 },
  partner: { perDay: 3000, perMinute: 60, mbPerDay: 1536 },
  maxClients: 3,
  tokenHours: 24,
} as const
