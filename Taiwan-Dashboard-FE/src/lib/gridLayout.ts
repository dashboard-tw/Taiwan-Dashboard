// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { onBeforeUnmount, onMounted, ref, type Ref } from 'vue'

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

export interface Layout<T> {
  order: T[]
  span: Map<T, number>
  cols: number
}

export function layout<T>(
  items: T[],
  cols: number,
  isWide: (item: T) => boolean,
  isMap: (item: T) => boolean,
): Layout<T> {
  const best = place(items, cols, isWide, isMap)
  if (!best.mapsLeft) return best
  for (let c = cols - 1; c >= 2; c--) {
    const next = place(items, c, isWide, isMap)
    if (!next.mapsLeft) return next
  }
  return best
}

function place<T>(
  items: T[],
  cols: number,
  isWide: (item: T) => boolean,
  isMap: (item: T) => boolean,
): Layout<T> & { mapsLeft: boolean } {
  const span = new Map<T, number>()
  if (cols <= 1) return { order: items, span, cols, mapsLeft: false }
  let mapsLeft = false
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
    if (!stretch.length) {
      mapsLeft = true
      continue
    }
    const extra = cols - row.length
    const each = Math.floor(extra / stretch.length)
    let left = extra - each * stretch.length
    for (const item of stretch) {
      const add = each + (left > 0 ? 1 : 0)
      if (left > 0) left--
      if (add) span.set(item, 1 + add)
    }
  }
  return { order, span, cols, mapsLeft }
}

const breakpoints = ['(min-width: 45em)', '(min-width: 75em)', '(min-width: 100em)']

export function useGridColumns(): Ref<number> {
  const cols = ref(1)
  const lists = breakpoints.map((q) => window.matchMedia(q))
  function measure() {
    cols.value = 1 + lists.filter((m) => m.matches).length
  }
  onMounted(() => {
    measure()
    for (const m of lists) m.addEventListener('change', measure)
  })
  onBeforeUnmount(() => {
    for (const m of lists) m.removeEventListener('change', measure)
  })
  return cols
}
