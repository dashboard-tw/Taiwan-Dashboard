// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { resolvedTheme } from '../theme'
import logoNavy from '../assets/brand/logo-navy.webm'
import logoWhite from '../assets/brand/logo-white.webm'

const CHANNEL = 'dashboardtw-auth'
const MARK = 'dashboardtw:auth-popup'
export const POPUP_PATH = '/auth/popup'

export type PopupStart =
  { mode: 'login'; provider: string; redirect: string } | { mode: 'link'; provider: string }

export type PopupResult = { url: string } | { error: string }

export function openAuthPopup(start: PopupStart): Window | null {
  const q = new URLSearchParams({ mode: start.mode, provider: start.provider })
  if (start.mode === 'login') q.set('redirect', start.redirect)
  const w = 480
  const h = 680
  const left = Math.max(0, Math.round(window.screenX + (window.outerWidth - w) / 2))
  const top = Math.max(0, Math.round(window.screenY + (window.outerHeight - h) / 2))
  return window.open(
    `${POPUP_PATH}?${q}`,
    'dashboardtw-auth',
    `popup=yes,width=${w},height=${h},left=${left},top=${top}`,
  )
}

export function waitForAuthPopup(signal: AbortSignal): Promise<PopupResult> {
  return new Promise((resolve, reject) => {
    const ch = new BroadcastChannel(CHANNEL)
    const done = () => ch.close()
    ch.onmessage = (e: MessageEvent<PopupResult>) => {
      done()
      resolve(e.data)
    }
    signal.addEventListener('abort', () => {
      done()
      reject(new DOMException('cancelled', 'AbortError'))
    })
  })
}

function report(result: PopupResult) {
  const ch = new BroadcastChannel(CHANNEL)
  ch.postMessage(result)
  ch.close()
}

const MARK_SVG = `<svg viewBox="0 0 512 512" width="96" height="96" aria-hidden="true" focusable="false">
<path d="M272.9 41.7A215 215 0 0 1 395.6 419.5" fill="none" stroke="#2f7ce0" stroke-width="52"/>
<path d="M368.3 439.3A215 215 0 0 1 92.5 395.6" fill="none" stroke="#22b8a6" stroke-width="52"/>
<path d="M72.7 368.3A215 215 0 0 1 72.7 143.7" fill="none" stroke="#f5b638" stroke-width="52"/>
<path d="M92.5 116.4A215 215 0 0 1 239.1 41.7" fill="none" stroke="#f06a5a" stroke-width="52"/>
<polygon transform="translate(160.12 83.20) scale(1.36)" fill="currentColor" points="138.849,24.063 133.389,14.317 124.214,12 119.199,9.905 112.913,2 101.611,4.19 91.103,13.111 75.103,18.508 68.881,25.968 61.706,41.524 49.58,52.127 43.706,63.619 16.246,110.508 7.326,134.794 6.468,150.286 2.151,163.016 9.484,179.968 14.214,201.016 26.246,214.762 37.389,223.302 46.151,243.429 46.532,253.556 56.278,258 59.96,224.254 69.865,202.762 78.5,195.682 97.262,164.921 112.914,102.373 112.659,93.651 129.294,62.762 128.373,34.095"/>
</svg>`

function staticMark(): HTMLElement {
  const box = document.createElement('div')
  box.style.cssText =
    'width:128px;height:128px;display:flex;align-items:center;justify-content:center'
  box.innerHTML = MARK_SVG
  return box
}

function logo(animate: boolean): HTMLElement {
  const still = !animate || window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  if (still) return staticMark()
  const v = document.createElement('video')
  v.src = resolvedTheme.value === 'dark' ? logoWhite : logoNavy
  v.muted = true
  v.autoplay = true
  v.loop = true
  v.playsInline = true
  v.width = 128
  v.height = 128
  v.setAttribute('aria-hidden', 'true')
  v.addEventListener('error', () => v.replaceWith(staticMark()))
  return v
}

function showMessage(text: string, opts: { busy?: boolean; error?: boolean } = {}) {
  const el = document.getElementById('app')
  if (!el) return
  el.textContent = ''
  const wrap = document.createElement('div')
  wrap.style.cssText =
    'display:flex;flex-direction:column;align-items:center;gap:0.75rem;max-width:20rem;margin:3rem auto;padding:0 1rem;text-align:center'
  const name = document.createElement('div')
  name.innerHTML =
    '<div style="font-size:1.25rem;font-weight:700;line-height:1.3">臺灣儀表板</div><div style="font-size:0.8rem;color:var(--text-secondary)">Taiwan Dashboard</div>'
  const p = document.createElement('p')
  p.textContent = text
  p.style.cssText = 'margin:0.5rem 0 0;font-size:0.95rem;line-height:1.7'
  if (opts.error) p.style.color = 'var(--danger-text)'
  wrap.append(logo(!!opts.busy), name, p)
  if (opts.busy) {
    const slot = document.createElement('div')
    slot.dataset.turnstileSlot = ''
    slot.style.cssText = 'display:flex;justify-content:center'
    wrap.append(slot)
  } else {
    const btn = document.createElement('button')
    btn.type = 'button'
    btn.textContent = '關閉視窗'
    btn.style.cssText =
      'margin-top:0.5rem;padding:0.4rem 1.25rem;border:1px solid currentColor;border-radius:999px;background:none;color:inherit;font:inherit;cursor:pointer'
    btn.addEventListener('click', () => window.close())
    wrap.append(btn)
  }
  el.append(wrap)
}

const WORDS = {
  login: {
    waiting: '正在前往登入頁面…',
    done: '登入完成，可以關閉這個視窗。',
    failed: '登入失敗，請再試一次。',
  },
  link: {
    waiting: '正在前往綁定頁面…',
    done: '綁定完成，可以關閉這個視窗。',
    failed: '綁定失敗，請再試一次。',
  },
}

function popupMode(v: string | null): 'login' | 'link' {
  return v === 'link' ? 'link' : 'login'
}

export function handleAuthPopup(): boolean {
  if (typeof window === 'undefined' || typeof BroadcastChannel === 'undefined') return false
  const path = window.location.pathname
  let marked: string | null = null
  try {
    marked = sessionStorage.getItem(MARK)
  } catch {
    marked = null
  }

  if (path === POPUP_PATH) {
    const mode = popupMode(new URLSearchParams(window.location.search).get('mode'))
    try {
      sessionStorage.setItem(MARK, mode)
    } catch {}
    showMessage(WORDS[mode].waiting, { busy: true })
    void startFromPopup(mode)
    return true
  }
  if (marked === null) return false

  try {
    sessionStorage.removeItem(MARK)
  } catch {}
  report({ url: window.location.pathname + window.location.search + window.location.hash })
  showMessage(WORDS[popupMode(marked)].done)
  window.close()
  return true
}

async function startFromPopup(mode: 'login' | 'link') {
  const q = new URLSearchParams(window.location.search)
  const provider = q.get('provider') ?? ''
  try {
    let url: string | null = null
    if (mode === 'link') {
      const { startLinkProvider } = await import('../api/me')
      url = await startLinkProvider(provider)
    } else {
      const { signIn } = await import('../api/auth')
      const r = await signIn(provider, q.get('redirect') ?? '/')
      url = r && 'redirect_url' in r ? r.redirect_url : null
    }
    if (!url) throw new Error('no redirect')
    window.location.assign(url)
  } catch (e) {
    try {
      sessionStorage.removeItem(MARK)
    } catch {}
    const message =
      e instanceof Error && e.message !== 'no redirect' ? e.message : WORDS[mode].failed
    report({ error: message })
    showMessage(message, { error: true })
    window.close()
  }
}
