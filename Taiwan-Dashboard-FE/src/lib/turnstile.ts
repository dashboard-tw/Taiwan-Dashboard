// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { API_BASE } from '../api/client'

const SCRIPT = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit'
const TIMEOUT_MS = 60_000

interface TurnstileApi {
  render(el: HTMLElement, options: Record<string, unknown>): string
  remove(id: string): void
}

declare global {
  interface Window {
    turnstile?: TurnstileApi
  }
}

// 帳號與權限相關的操作要先通過人機驗證。路由與 action 要和後端 a.turnstile(action) 一致
const PROTECTED: [string, RegExp, string][] = [
  ['POST', /^\/auth\/[^/]+\/start$/, 'login'],
  ['POST', /^\/auth\/[^/]+\/link$/, 'link'],
  ['POST', /^\/oauth\/authorize$/, 'authorize'],
  ['PUT', /^\/me\/account$/, 'account'],
  ['DELETE', /^\/me$/, 'account'],
  ['DELETE', /^\/me\/identities\/[^/]+$/, 'account'],
  ['POST', /^\/me\/api-clients$/, 'account'],
  ['POST', /^\/me\/api-clients\/\d+\/secret$/, 'account'],
  ['PATCH', /^\/me\/api-clients\/\d+$/, 'account'],
  ['DELETE', /^\/me\/api-clients\/\d+$/, 'account'],
  ['DELETE', /^\/me\/oauth-apps\/\d+$/, 'account'],
  ['DELETE', /^\/me\/devices(\/\d+)?$/, 'account'],
  ['POST', /^\/me\/partner-applications$/, 'account'],
]

export function turnstileAction(method: string, path: string): string {
  const p = path.split('?')[0] ?? ''
  return PROTECTED.find(([m, re]) => m === method.toUpperCase() && re.test(p))?.[2] ?? ''
}

let siteKey: Promise<string> | null = null

function getSiteKey(): Promise<string> {
  siteKey ??= fetch(`${API_BASE}/auth/config`, { credentials: 'same-origin' })
    .then((r) => (r.ok ? r.json() : null))
    .then(
      (j: { data?: { turnstile_site_key?: string } } | null) => j?.data?.turnstile_site_key ?? '',
    )
    .catch(() => {
      siteKey = null
      return ''
    })
  return siteKey
}

let script: Promise<void> | null = null

function loadScript(): Promise<void> {
  script ??= new Promise<void>((resolve, reject) => {
    const s = document.createElement('script')
    s.src = SCRIPT
    s.async = true
    s.onload = () => resolve()
    s.onerror = () => {
      script = null
      s.remove()
      reject(new Error('人機驗證載入失敗，請重新整理後再試一次'))
    }
    document.head.append(s)
  })
  return script
}

export function turnstileHost(): HTMLElement | null {
  const open = [
    ...document.querySelectorAll<HTMLElement>('.dialog-panel, [data-turnstile-slot]'),
  ].filter((el) => !el.closest('.dialog-leave-active, .dialog-leave-to'))
  return open.at(-1) ?? null
}

export async function turnstileToken(action: string): Promise<string> {
  const key = await getSiteKey()
  if (!key) return ''
  await loadScript()
  const api = window.turnstile
  if (!api) throw new Error('人機驗證載入失敗，請重新整理後再試一次')

  await new Promise((r) => setTimeout(r, 0))
  const host = turnstileHost()
  const box = document.createElement('div')
  box.className = host ? 'turnstile-box' : 'turnstile-box turnstile-float'
  ;(host ?? document.body).append(box)
  let id = ''
  try {
    return await new Promise<string>((resolve, reject) => {
      const done = () => {
        clearTimeout(timer)
        clearInterval(watch)
      }
      const fail = () => {
        done()
        reject(new Error('人機驗證沒有通過，請再試一次'))
      }
      const timer = setTimeout(fail, TIMEOUT_MS)
      const watch = setInterval(() => {
        if (!box.isConnected) fail()
      }, 500)
      id = api.render(box, {
        sitekey: key,
        action,
        appearance: 'interaction-only',
        language: 'zh-tw',
        callback: (token: string) => {
          done()
          resolve(token)
        },
        'error-callback': fail,
        'timeout-callback': fail,
      })
    })
  } finally {
    if (id) api.remove(id)
    box.remove()
  }
}
