// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue'

export function arrange<T>(items: T[], cols: number, isWide: (item: T) => boolean): T[] {
  if (cols <= 1) return items
  const out: T[] = []
  const pending: T[] = []
  let n = 0
  for (const item of items) {
    if (isWide(item)) {
      if (n % cols === 0) out.push(item)
      else pending.push(item)
      continue
    }
    out.push(item)
    n++
    if (n % cols === 0 && pending.length) out.push(...pending.splice(0))
  }
  if (pending.length) {
    const rest = n % cols
    const tail = rest ? out.splice(out.length - rest, rest) : []
    out.push(...pending, ...tail)
  }
  return out
}

export function useGridColumns(el: Ref<HTMLElement | null>): Ref<number> {
  const cols = ref(1)
  let observer: ResizeObserver | null = null
  function measure() {
    const node = el.value
    if (!node) return
    const n = getComputedStyle(node).gridTemplateColumns.split(' ').filter(Boolean).length
    if (n && n !== cols.value) cols.value = n
  }
  onMounted(() => {
    observer = new ResizeObserver(measure)
    watch(
      el,
      (node, old) => {
        if (old) observer?.unobserve(old)
        if (node) {
          observer?.observe(node)
          measure()
        }
      },
      { immediate: true },
    )
  })
  onBeforeUnmount(() => observer?.disconnect())
  return cols
}
