// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { shallowRef } from 'vue'

export interface AskOptions {
  title: string
  message?: string
  confirm?: string
  cancel?: string
  danger?: boolean
  typeText?: string
  typeLabel?: string
  input?: { label: string; maxlength?: number; required?: boolean }
  copy?: string
}

export interface AskRequest extends AskOptions {
  resolve: (value: string | null) => void
}

export const current = shallowRef<AskRequest | null>(null)

function open(o: AskOptions): Promise<string | null> {
  current.value?.resolve(null)
  return new Promise((resolve) => {
    current.value = {
      ...o,
      resolve: (v) => {
        current.value = null
        resolve(v)
      },
    }
  })
}

export async function ask(o: AskOptions): Promise<boolean> {
  return (await open(o)) !== null
}

export function askText(o: AskOptions & { input: NonNullable<AskOptions['input']> }) {
  return open(o)
}

export async function showCopy(text: string, title = '請複製') {
  await open({
    title,
    message: '複製失敗，請自己選取下面的文字。',
    copy: text,
    confirm: '關閉',
    cancel: '',
  })
}
