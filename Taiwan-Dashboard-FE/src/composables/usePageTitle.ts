// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { toValue, watchEffect, type MaybeRefOrGetter } from 'vue'

export function usePageTitle(title: MaybeRefOrGetter<string>) {
  if (typeof document === 'undefined') return
  watchEffect(() => {
    const t = toValue(title)
    document.title = t ? `${t}｜臺灣儀表板` : '臺灣儀表板｜dashboard.tw'
  })
}
