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

function fill<T>(segment: T[], cols: number, isMap: (item: T) => boolean, out: Map<T, number>) {
  const rest = segment.length % cols
  if (!rest) return segment
  const seg = [...segment]
  const start = seg.length - rest
  for (let i = seg.length - 1; i >= start; i--) {
    if (!isMap(seg[i]!)) continue
    for (let j = start - 1; j >= 0; j--) {
      if (isMap(seg[j]!)) continue
      ;[seg[i], seg[j]] = [seg[j]!, seg[i]!]
      break
    }
  }
  const stretch = seg.slice(start).filter((item) => !isMap(item))
  if (!stretch.length) return seg
  let extra = cols - rest
  const each = Math.floor(extra / stretch.length)
  let left = extra - each * stretch.length
  for (const item of stretch) {
    const add = each + (left > 0 ? 1 : 0)
    if (left > 0) left--
    if (add) out.set(item, 1 + add)
    extra -= add
  }
  return seg
}

export function layout<T>(
  items: T[],
  cols: number,
  isWide: (item: T) => boolean,
  isMap: (item: T) => boolean,
): { order: T[]; span: Map<T, number> } {
  const span = new Map<T, number>()
  if (cols <= 1) return { order: items, span }
  const order: T[] = []
  let segment: T[] = []
  for (const item of arrange(items, cols, isWide)) {
    if (isWide(item)) {
      order.push(...fill(segment, cols, isMap, span), item)
      segment = []
    } else segment.push(item)
  }
  order.push(...fill(segment, cols, isMap, span))
  return { order, span }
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
