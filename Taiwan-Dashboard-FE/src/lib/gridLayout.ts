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
  const lastWide = out.map(isWide).lastIndexOf(true)
  if (lastWide > 0 && out.length - lastWide - 1 === 1 && cols >= 3 && !isWide(out[lastWide - 1]!)) {
    const [moved] = out.splice(lastWide - 1, 1)
    out.splice(lastWide, 0, moved!)
  }
  return out
}

function fill<T>(segment: T[], cols: number, out: Map<T, number>) {
  const rest = segment.length % cols
  if (!rest) return
  const last = segment.slice(segment.length - rest)
  if (rest === 1 && segment.length > cols && cols >= 3) {
    const prev = segment.slice(segment.length - 1 - cols, segment.length - 1)
    out.set(prev[0]!, 2)
    out.set(prev[prev.length - 1]!, Math.ceil(cols / 2))
    out.set(last[0]!, Math.floor(cols / 2))
    return
  }
  if (rest === 1) return
  const base = Math.floor(cols / rest)
  let extra = cols % rest
  for (const item of last) {
    out.set(item, base + (extra > 0 ? 1 : 0))
    if (extra > 0) extra--
  }
}

export function spans<T>(items: T[], cols: number, isWide: (item: T) => boolean): Map<T, number> {
  const out = new Map<T, number>()
  if (cols <= 1) return out
  let segment: T[] = []
  for (const item of items) {
    if (isWide(item)) {
      fill(segment, cols, out)
      segment = []
    } else segment.push(item)
  }
  fill(segment, cols, out)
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
