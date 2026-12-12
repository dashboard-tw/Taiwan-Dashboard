// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { nextTick, reactive } from 'vue'

export type FieldRule = [key: string, ok: boolean, message: string]

export function useFieldErrors() {
  const errors = reactive<Record<string, string>>({})

  function clear(key?: string) {
    if (key === undefined) {
      for (const k of Object.keys(errors)) delete errors[k]
    } else {
      delete errors[key]
    }
  }

  function check(rules: FieldRule[]) {
    clear()
    let first = ''
    for (const [key, ok, message] of rules) {
      if (ok || errors[key]) continue
      errors[key] = message
      first ||= key
    }
    if (first) {
      void nextTick(() => {
        const el = document.querySelector<HTMLElement>(`[data-field="${first}"]`)
        el?.focus()
        el?.scrollIntoView({ block: 'center', behavior: 'smooth' })
      })
    }
    return !first
  }

  return { errors, check, clear }
}
