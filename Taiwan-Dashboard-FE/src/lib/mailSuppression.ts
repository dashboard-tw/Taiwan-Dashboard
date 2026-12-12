/*
 * 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
 * Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
 * SPDX-License-Identifier: AGPL-3.0-only
 */

import type { MailSuppression } from '../api/admin'

export const MAIL_REASONS: Record<MailSuppression['reason'], string> = {
  hard_bounce: '退信',
  spam: '被檢舉為垃圾信',
  invalid_email: '無效信箱',
  blocked: '被 Brevo 封鎖',
}

export const MAIL_REASON_COLORS: Record<MailSuppression['reason'], string> = {
  hard_bounce: '#f0a43a',
  spam: '#ed5a5a',
  invalid_email: '#9b7cf0',
  blocked: '#8a8f98',
}
