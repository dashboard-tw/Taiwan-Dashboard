// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

const ORDER = ['google', 'apple', 'github']

export function providerRank(id: string): number {
  const i = ORDER.indexOf(id)
  return i < 0 ? ORDER.length : i
}

export function byProviderOrder<T>(list: T[], id: (item: T) => string): T[] {
  return [...list].sort((a, b) => providerRank(id(a)) - providerRank(id(b)))
}
