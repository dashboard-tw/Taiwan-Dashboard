// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { computed } from 'vue'
import { useRoute } from 'vue-router'

export function useViewMode() {
  const route = useRoute()
  const topic = computed(() => (typeof route.params.topic === 'string' ? route.params.topic : null))
  const county = computed(() =>
    typeof route.params.county === 'string' ? route.params.county : null,
  )
  const base = computed(
    () => `/${topic.value ?? 'weather'}${county.value ? `/${county.value}` : ''}`,
  )
  const isMap = computed(() => route.path.endsWith('/map'))
  const onDashboard = computed(
    () =>
      route.path === '/' ||
      !!topic.value ||
      String(route.name ?? '').startsWith('typhoon-event') ||
      route.path.startsWith('/county/'),
  )
  const overviewTo = computed(() => (route.path === '/' ? '/' : base.value))
  const mapTo = computed(() => `${base.value}/map`)
  return { base, isMap, onDashboard, overviewTo, mapTo }
}
