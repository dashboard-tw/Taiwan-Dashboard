// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { ref } from 'vue'
import { getMyPartners, type Partner } from '../api/partners'

const hasBadges = ref(false)
let checked: number | null = null

export function setMyPartners(list: Partner[], userId: number) {
  hasBadges.value = list.some((p) => p.badges.length > 0)
  checked = userId
}

export function useMyBadges() {
  async function ensure(userId: number) {
    if (checked === userId) return
    checked = userId
    try {
      setMyPartners(await getMyPartners(), userId)
    } catch {
      checked = null
    }
  }
  return { hasBadges, ensure }
}
