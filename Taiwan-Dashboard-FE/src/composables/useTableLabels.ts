/*
 * 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
 * Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
 * SPDX-License-Identifier: AGPL-3.0-only
 */

import { onBeforeUnmount, watch, type Ref } from 'vue'

function headText(th: Element) {
  const copy = th.cloneNode(true) as Element
  copy.querySelectorAll('.mi').forEach((n) => n.remove())
  return copy.textContent?.trim() ?? ''
}

export function labelTableCells(root: Element) {
  root.querySelectorAll('table').forEach((table) => {
    const heads = [...table.querySelectorAll('thead th')].map(headText)
    if (!heads.length) return
    table.querySelectorAll('tbody tr').forEach((tr) => {
      let i = 0
      for (const td of tr.children) {
        const span = (td as HTMLTableCellElement).colSpan || 1
        const label = span === 1 ? heads[i] : ''
        if (label) {
          if (td.getAttribute('data-label') !== label) td.setAttribute('data-label', label)
        } else if (td.hasAttribute('data-label')) {
          td.removeAttribute('data-label')
        }
        i += span
      }
    })
  })
}

export function useTableLabels(root: Ref<HTMLElement | null | undefined>) {
  let observer: MutationObserver | null = null
  watch(
    root,
    (el) => {
      observer?.disconnect()
      observer = null
      if (!el) return
      labelTableCells(el)
      observer = new MutationObserver(() => labelTableCells(el))
      observer.observe(el, { childList: true, subtree: true, characterData: true })
    },
    { immediate: true, flush: 'post' },
  )
  onBeforeUnmount(() => observer?.disconnect())
}
