// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { afterEach, describe, expect, it } from 'vitest'
import { turnstileAction, turnstileHost } from './turnstile'

describe('turnstileAction', () => {
  it('covers account and permission changes', () => {
    for (const [m, p, action] of [
      ['POST', '/auth/github/start', 'login'],
      ['POST', '/auth/google/link', 'link'],
      ['POST', '/oauth/authorize', 'authorize'],
      ['PUT', '/me/account', 'account'],
      ['DELETE', '/me', 'account'],
      ['DELETE', '/me/identities/github', 'account'],
      ['POST', '/me/api-clients', 'account'],
      ['POST', '/me/api-clients/3/secret', 'account'],
      ['PATCH', '/me/api-clients/3', 'account'],
      ['DELETE', '/me/api-clients/3', 'account'],
      ['DELETE', '/me/oauth-apps/7', 'account'],
      ['DELETE', '/me/devices', 'account'],
      ['DELETE', '/me/devices/12', 'account'],
    ] as const) {
      expect(turnstileAction(m, p), `${m} ${p}`).toBe(action)
    }
  })

  it('leaves reads and other actions alone', () => {
    for (const [m, p] of [
      ['GET', '/me/account'],
      ['GET', '/me/devices'],
      ['POST', '/auth/logout'],
      ['PUT', '/me/api-survey'],
      ['POST', '/me/apps'],
    ] as const) {
      expect(turnstileAction(m, p), `${m} ${p}`).toBe('')
    }
  })
})

describe('turnstileHost', () => {
  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('skips a dialog that is closing', () => {
    document.body.innerHTML = `
      <div class="dialog-leave-active"><div class="dialog-panel" id="closing"></div></div>
      <div class="dialog-panel" id="open"></div>`
    expect(turnstileHost()?.id).toBe('open')
  })

  it('floats when the only dialog is closing', () => {
    document.body.innerHTML = `<div class="dialog-leave-active"><div class="dialog-panel"></div></div>`
    expect(turnstileHost()).toBeNull()
  })
})
