// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { createI18n } from 'vue-i18n'
import zhTW from './zh-TW'

export type MessageSchema = typeof zhTW

export const i18n = createI18n<[MessageSchema], 'zh-TW'>({
  legacy: false,
  locale: 'zh-TW',
  fallbackLocale: 'zh-TW',
  messages: { 'zh-TW': zhTW },
})
