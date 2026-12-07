// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { onBeforeUnmount, onMounted, ref, type Ref } from 'vue'

export function useSeen(el: Ref<Element | null>, threshold = 0.25) {
  const seen = ref(false)
  let observer: IntersectionObserver | null = null
  onMounted(() => {
    if (!el.value || typeof IntersectionObserver === 'undefined') {
      requestAnimationFrame(() => (seen.value = true))
      return
    }
    observer = new IntersectionObserver(
      (entries) => {
        const hit = entries.some(
          (e) =>
            e.isIntersecting &&
            (e.intersectionRatio >= threshold || e.intersectionRect.height >= 120),
        )
        if (!hit) return
        observer?.disconnect()
        observer = null
        requestAnimationFrame(() => (seen.value = true))
      },
      { threshold: [0, 0.05, 0.1, 0.15, threshold, 0.5, 1] },
    )
    observer.observe(el.value)
  })
  onBeforeUnmount(() => observer?.disconnect())
  return seen
}
