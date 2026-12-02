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

export function layout<T>(
  items: T[],
  cols: number,
  isWide: (item: T) => boolean,
  isMap: (item: T) => boolean,
): { order: T[]; span: Map<T, number> } {
  const span = new Map<T, number>()
  if (cols <= 1) return { order: items, span }
  const order = arrange(items, cols, isWide)
  const rows: number[][] = []
  let seg: number[] = []
  const close = () => {
    const rest = seg.length % cols
    if (rest) rows.push(seg.slice(seg.length - rest))
    seg = []
  }
  order.forEach((item, i) => {
    if (isWide(item)) close()
    else seg.push(i)
  })
  close()
  const partial = new Set(rows.flat())
  const movable = (i: number) => !partial.has(i) && !isWide(order[i]!) && !isMap(order[i]!)
  for (const row of rows) {
    for (const i of [...row].reverse()) {
      if (!isMap(order[i]!)) continue
      for (let j = row[0]! - 1; j >= 0; j--) {
        if (!movable(j)) continue
        ;[order[i], order[j]] = [order[j]!, order[i]!]
        break
      }
    }
    const stretch = row.map((i) => order[i]!).filter((item) => !isMap(item))
    if (!stretch.length) continue
    const extra = cols - row.length
    const each = Math.floor(extra / stretch.length)
    let left = extra - each * stretch.length
    for (const item of stretch) {
      const add = each + (left > 0 ? 1 : 0)
      if (left > 0) left--
      if (add) span.set(item, 1 + add)
    }
  }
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
