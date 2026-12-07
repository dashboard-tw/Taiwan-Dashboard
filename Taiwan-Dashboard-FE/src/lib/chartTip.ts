// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import type { Directive } from 'vue'

type TipEl = (HTMLElement | SVGElement) & {
  _tip?: string
  _tipOn?: (e: Event) => void
  _tipOff?: () => void
}

let box: HTMLDivElement | null = null
let owner: TipEl | null = null

function ensureBox(): HTMLDivElement {
  if (box) return box
  box = document.createElement('div')
  box.className = 'chart-tip'
  box.setAttribute('aria-hidden', 'true')
  document.body.appendChild(box)
  return box
}

function render(text: string) {
  const b = ensureBox()
  const i = text.indexOf('：')
  const name = i >= 0 ? text.slice(0, i) : ''
  const value = i >= 0 ? text.slice(i + 1) : text
  b.replaceChildren()
  if (name) {
    const n = document.createElement('span')
    n.className = 'chart-tip-name'
    n.textContent = name
    b.appendChild(n)
  }
  const v = document.createElement('strong')
  v.className = 'chart-tip-value'
  v.textContent = value
  b.appendChild(v)
}

function place(x: number, y: number) {
  const b = ensureBox()
  const w = b.offsetWidth
  const h = b.offsetHeight
  const left = x + 14 + w > window.innerWidth - 8 ? x - w - 14 : x + 14
  const top = y + 14 + h > window.innerHeight - 8 ? y - h - 14 : y + 14
  b.style.left = `${Math.max(8, left)}px`
  b.style.top = `${Math.max(8, top)}px`
}

function show(x: number, y: number) {
  const b = ensureBox()
  if (!b.classList.contains('on')) {
    b.removeAttribute('data-positioned')
    place(x, y)
    b.classList.add('on')
    requestAnimationFrame(() => {
      if (b.classList.contains('on')) b.setAttribute('data-positioned', 'true')
    })
    return
  }
  place(x, y)
}

function hide() {
  box?.classList.remove('on')
  owner = null
}

export const vTip: Directive<TipEl, string | undefined> = {
  mounted(el, binding) {
    el._tip = binding.value
    el.setAttribute('data-tip', binding.value ?? '')
    el._tipOn = (e: Event) => {
      const m = e as MouseEvent
      if (!el._tip) return
      if (owner !== el) {
        owner = el
        render(el._tip)
      }
      show(m.clientX, m.clientY)
    }
    el._tipOff = () => {
      if (owner === el) hide()
    }
    el.addEventListener('mouseenter', el._tipOn)
    el.addEventListener('mousemove', el._tipOn)
    el.addEventListener('mouseleave', el._tipOff)
  },
  updated(el, binding) {
    el._tip = binding.value
    el.setAttribute('data-tip', binding.value ?? '')
    if (owner === el && binding.value) render(binding.value)
  },
  unmounted(el) {
    if (el._tipOn) {
      el.removeEventListener('mouseenter', el._tipOn)
      el.removeEventListener('mousemove', el._tipOn)
    }
    if (el._tipOff) el.removeEventListener('mouseleave', el._tipOff)
    if (owner === el) hide()
  },
}
